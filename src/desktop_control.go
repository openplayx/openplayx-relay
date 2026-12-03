package relay

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"
)

// Native shells use the OS user's private owner credential, never an anonymous
// browser endpoint or a token embedded in command arguments or URLs.
func (m *ManagerServer) desktopControl(w http.ResponseWriter, r *http.Request, data obj) error {
	if m.desktop == nil {
		return cfgErr("notFound", "Desktop mode is not running.", 404)
	}
	peer, err := netip.ParseAddr(remoteHost(r.RemoteAddr))
	if err != nil || !peer.Unmap().IsLoopback() {
		return cfgErr("originDenied", "Local access required.", 403)
	}
	m.desktop.mu.Lock()
	authorized := subtle.ConstantTimeCompare([]byte(stringValue(data["token"])), []byte(m.desktop.ownerToken)) == 1
	m.desktop.mu.Unlock()
	if !authorized {
		return cfgErr("authenticationRequired", "Local launch authorization required.", 401)
	}
	switch data["action"] {
	case "status":
		m.reply(w, 200, m.desktopSummary(), nil)
	case "stop":
		m.reply(w, 200, obj{}, nil)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = m.Shutdown(ctx)
		}()
	default:
		return cfgErr("invalidRequest", "Unknown desktop operation.", 400)
	}
	return nil
}

func (m *ManagerServer) desktopSummary() obj {
	state := "unconfigured"
	components := map[string]string{}
	if m.store.controller != nil {
		components = m.store.controller.Components()
	}
	fault := false
	for _, value := range components {
		if value == "failed" {
			fault = true
		}
	}
	switch {
	case fault:
		state = "error"
	case components["sing-box"] == "active" && components["frps"] == "active":
		state = "ready"
	}
	// Ready means local transport components are active, not an end-to-end probe.
	return obj{"state": state, "version": version}
}

func desktopOwnerCall(store *Store, action string) (obj, error) {
	record, err := readObj(store.file("desktop.json"))
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(stringValue(record["url"]))
	if err != nil || u.Hostname() != "127.0.0.1" || u.Port() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Path != "/desktop" || u.RawQuery != "" {
		return nil, errors.New("invalid desktop launch address")
	}
	endpoint := u.Scheme + "://" + u.Host
	raw, _ := json.Marshal(obj{"token": stringValue(record["ownerToken"]), "action": action})
	request, err := http.NewRequest("POST", endpoint+"/api/desktop/control", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Origin", endpoint)
	request.Header.Set("Content-Type", "application/json")
	transport := &http.Transport{Proxy: nil}
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 3 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return nil, errors.New("Relay is unavailable; open its log for details")
	}
	defer response.Body.Close()
	var result obj
	if response.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&result) != nil {
		return nil, errors.New("local desktop authorization failed")
	}
	return result, nil
}

func stopDesktop(store *Store) error {
	if _, err := desktopOwnerCall(store, "stop"); err != nil {
		if unlock, lockErr := lockFile(store.file(".desktop-lock"), true); lockErr == nil {
			unlock()
			return nil
		}
		return err
	}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		if unlock, err := lockFile(store.file(".desktop-lock"), true); err == nil {
			unlock()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("Relay is still stopping; try again shortly")
}

func desktopAction(store *Store, action string) error {
	switch action {
	case "open":
		return openDesktopRecord(store)
	case "stop":
		return stopDesktop(store)
	case "status":
		state, err := desktopOwnerCall(store, "status")
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(state)
	case "startup-status":
		enabled, err := desktopStartupEnabled()
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(obj{"enabled": enabled})
	case "startup-enable", "startup-disable":
		return setDesktopStartup(action == "startup-enable")
	default:
		return fmt.Errorf("unknown desktop action %q", action)
	}
}

func desktopText(english, chinese string) string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(key); value != "" {
			if strings.HasPrefix(strings.ToLower(value), "zh") {
				return chinese
			}
			return english
		}
	}
	if desktopSystemChinese() {
		return chinese
	}
	return english
}
func desktopStatusLabel(state string) string {
	switch state {
	case "ready":
		return desktopText("Transport ready", "传输服务已就绪")
	case "unconfigured":
		return desktopText("Configuration needed", "等待配置")
	case "connecting":
		return desktopText("Connecting…", "正在连接…")
	case "error":
		return desktopText("Connection needs attention", "连接异常，请检查")
	default:
		return desktopText("Service unavailable", "服务不可用")
	}
}
