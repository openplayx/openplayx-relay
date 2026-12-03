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
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

type desktopLaunch struct {
	mu         sync.Mutex
	token      string
	ownerToken string
	expires    time.Time
}

func desktopConfigDir() string {
	directory, err := os.UserConfigDir()
	if err != nil {
		directory, _ = os.UserHomeDir()
	}
	return filepath.Join(directory, "openplayx-relay")
}

func cmdDesktop(args []string) error {
	flags, directory := newFlags("desktop")
	*directory = desktopConfigDir()
	action := flags.String("action", "", "desktop control: status, open, stop, startup-status, startup-enable, startup-disable")
	noTray := flags.Bool("no-tray", false, "start only the background service (native macOS launcher owns its menu bar)")
	noBrowser := flags.Bool("no-browser", false, "start in background without opening the browser")
	if err := flags.Parse(args); err != nil {
		return err
	}
	store, err := NewStore(*directory, role)
	if err != nil {
		return err
	}
	if *action != "" {
		return desktopAction(store, *action)
	}
	if err := launchDesktop(store, *noBrowser); err != nil {
		return err
	}
	if *noTray {
		return nil
	}
	unlock, err := lockFile(store.file(".tray-lock"), true)
	if err != nil {
		return nil
	} // Reopening keeps the existing tray and transport.
	defer unlock()
	return runDesktopTray(store)
}

func launchDesktop(store *Store, noBrowser bool) error {
	unlock, lockErr := lockFile(store.file(".desktop-lock"), true)
	if lockErr != nil {
		// A running instance owns the lock. Never start a second transport.
		if noBrowser {
			return nil
		}
		return openDesktopRecord(store)
	}
	_ = os.Remove(store.file("desktop.json"))
	unlock()
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	childArgs := []string{"serve", "--desktop-child", "--config-dir", store.dir}
	logFile, err := os.OpenFile(store.file("desktop.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	command := exec.Command(executable, childArgs...)
	command.Stdout, command.Stderr = logFile, logFile
	detachCommand(command)
	if err := command.Start(); err != nil {
		return err
	}
	_ = command.Process.Release()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
		if exists(store.file("desktop.json")) {
			if noBrowser {
				return nil
			}
			return openDesktopRecord(store)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("Relay did not start; see %s", store.file("desktop.log"))
}

func openDesktopRecord(store *Store) error {
	record, err := readObj(store.file("desktop.json"))
	if err != nil {
		return fmt.Errorf("Relay is starting; try again shortly (log: %s)", store.file("desktop.log"))
	}
	target := stringValue(record["url"])
	parsed, err := url.Parse(target)
	if err != nil || parsed.Hostname() != "127.0.0.1" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Path != "/desktop" || parsed.User != nil || parsed.RawQuery != "" {
		return errors.New("invalid desktop launch address")
	}

	// Only this OS user's private state can authorize a fresh one-use browser
	// credential. Reopening after an idle session never requires a stale link.
	raw, _ := json.Marshal(obj{"token": stringValue(record["ownerToken"])})
	endpoint := parsed.Scheme + "://" + parsed.Host
	request, err := http.NewRequest("POST", endpoint+"/api/desktop/open", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	request.Header.Set("Origin", endpoint)
	request.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	response, err := client.Do(request)
	if err != nil {
		return errors.New("the running Relay page is unavailable; check desktop.log")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 4096))
	var credential struct {
		Token string `json:"token"`
	}
	if err != nil || response.StatusCode != http.StatusOK || json.Unmarshal(body, &credential) != nil || len(credential.Token) != 43 {
		return errors.New("could not reopen the Relay page; check desktop.log")
	}
	parsed.Fragment = "launch=" + credential.Token
	target = parsed.String()
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", target)
	case "darwin":
		command = exec.Command("open", target)
	default:
		command = exec.Command("xdg-open", target)
	}
	if err := command.Run(); err != nil {
		return fmt.Errorf("browser could not open; visit %s://%s/desktop", parsed.Scheme, parsed.Host)
	}
	return nil
}

func (m *ManagerServer) prepareDesktop() error {
	m.desktop = &desktopLaunch{token: tokenURLSafe(32), ownerToken: tokenURLSafe(32), expires: time.Now().Add(time.Minute)}
	return m.writeDesktopRecord(m.desktop.token)
}
func (m *ManagerServer) writeDesktopRecord(token string) error {
	target := m.scheme + "://127.0.0.1:" + strconv.Itoa(m.port) + "/desktop"
	if token != "" {
		target += "#launch=" + token
	}
	return atomicWrite(m.store.file("desktop.json"), obj{"url": target, "ownerToken": m.desktop.ownerToken})
}

// The launch credential is private to the OS user, expires in one minute, and
// works once over loopback. It never appears in an HTTP URL or in logs.
func (m *ManagerServer) desktopOpen(w http.ResponseWriter, r *http.Request, data obj) error {
	if m.desktop == nil {
		return cfgErr("notFound", "Desktop mode is not running.", 404)
	}
	peer, err := netip.ParseAddr(remoteHost(r.RemoteAddr))
	if err != nil || !peer.Unmap().IsLoopback() {
		return cfgErr("originDenied", "Local access required.", 403)
	}
	launch := m.desktop
	launch.mu.Lock()
	defer launch.mu.Unlock()
	if subtle.ConstantTimeCompare([]byte(stringValue(data["token"])), []byte(launch.ownerToken)) != 1 {
		return cfgErr("authenticationRequired", "Local launch authorization required.", 401)
	}
	launch.token, launch.expires = tokenURLSafe(32), time.Now().Add(time.Minute)
	m.reply(w, 200, obj{"token": launch.token}, nil)
	return nil
}

func (m *ManagerServer) desktopLogin(w http.ResponseWriter, r *http.Request, data obj) error {
	if m.desktop == nil {
		return cfgErr("notFound", "Desktop mode is not running.", 404)
	}
	peer, err := netip.ParseAddr(remoteHost(r.RemoteAddr))
	if err != nil || !peer.Unmap().IsLoopback() {
		return cfgErr("originDenied", "Local access required.", 403)
	}
	launch := m.desktop
	launch.mu.Lock()
	defer launch.mu.Unlock()
	token := stringValue(data["token"])
	if launch.token == "" || time.Now().After(launch.expires) || subtle.ConstantTimeCompare([]byte(token), []byte(launch.token)) != 1 {
		return cfgErr("authenticationRequired", "Sign in with your local administrator password.", 401)
	}
	launch.token = ""
	_ = m.writeDesktopRecord("")
	sessionToken, csrf := tokenURLSafe(32), tokenURLSafe(32)
	m.admin.mu.Lock()
	m.admin.sessions[sessionToken] = session{csrf: csrf, expiresAt: m.admin.now() + 1800}
	m.admin.mu.Unlock()
	m.reply(w, 200, obj{"csrfToken": csrf, "role": role, "needsPassword": m.needsPassword()}, map[string]string{"Set-Cookie": m.desktopCookie(sessionToken)})
	return nil
}
func (m *ManagerServer) desktopRequest(w http.ResponseWriter, r *http.Request, data obj) error {
	if m.desktop == nil {
		return cfgErr("notFound", "Desktop mode is not running.", 404)
	}
	if r.Method == "GET" && r.RequestURI == "/api/desktop" {
		m.reply(w, 200, obj{"version": version}, nil)
		return nil
	}

	if r.Method == "POST" && r.RequestURI == "/api/desktop/stop" {
		peer, err := netip.ParseAddr(remoteHost(r.RemoteAddr))
		if err != nil || !peer.Unmap().IsLoopback() {
			return cfgErr("originDenied", "Local access required.", 403)
		}
		m.reply(w, 200, obj{}, nil)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = m.Shutdown(ctx)
		}()
		return nil
	}
	return cfgErr("notFound", "Unknown desktop operation.", 404)
}

func (m *ManagerServer) desktopCookie(token string) string {
	cookie := "opx_admin=" + token + "; HttpOnly; SameSite=Strict; Path=/; Max-Age=1800"
	if m.scheme == "https" {
		cookie += "; Secure"
	}
	return cookie
}
