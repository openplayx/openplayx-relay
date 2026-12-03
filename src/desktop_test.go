package relay

import (
	"crypto/tls"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDesktopLaunchLoginIsLocalSingleUseAndRequiresCSRF(t *testing.T) {
	f := newFixture(t, roleRelay)
	server := startServer(t, f.store, f.saved["management"].(obj), "127.0.0.1:0")
	if err := server.prepareDesktop(); err != nil {
		t.Fatal(err)
	}
	record, err := readObj(f.store.file("desktop.json"))
	if err != nil {
		t.Fatal(err)
	}
	target := stringValue(record["url"])
	token := strings.SplitN(target, "#launch=", 2)[1]
	c := &client{t: t, base: strings.Split(target, "/desktop")[0], host: server.listener.Addr().String()}
	c.origin = c.base
	if status, _, _ := c.request("POST", "/api/desktop/login", obj{"token": "wrong"}, nil); status != 401 {
		t.Fatalf("invalid token: %d", status)
	}
	status, data, response := c.request("POST", "/api/desktop/login", obj{"token": token}, nil)
	if status != 200 {
		t.Fatalf("desktop login: %d %v", status, data)
	}
	c.cookie = strings.Split(response.Header.Get("Set-Cookie"), ";")[0]
	if status, _, _ := c.request("POST", "/api/desktop/login", obj{"token": token}, nil); status != 401 {
		t.Fatalf("replayed token: %d", status)
	}
	if status, _, _ := c.request("GET", "/api/desktop", nil, nil); status != 200 {
		t.Fatalf("session not established: %d", status)
	}
	if status, _, _ := c.request("POST", "/api/desktop/stop", obj{}, nil); status != 403 {
		t.Fatalf("stop without CSRF: %d", status)
	}
	raw, _ := os.ReadFile(f.store.file("desktop.json"))
	if strings.Contains(string(raw), token) {
		t.Fatal("consumed launch token remained on disk")
	}
	// A valid but expired credential cannot mint a session.
	server.desktop.token, server.desktop.expires = token, time.Now().Add(-time.Second)
	if status, _, _ := c.request("POST", "/api/desktop/login", obj{"token": token}, nil); status != 401 {
		t.Fatalf("expired token: %d", status)
	}
}

func TestDesktopFileLockExcludesSecondInstance(t *testing.T) {
	path := t.TempDir() + "/instance.lock"
	unlock, err := lockFile(path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	second, err := lockFile(path, true)
	if err == nil {
		second()
		t.Fatal("second instance acquired live lock")
	}
}

// Desktop can keep a public proxy SNI without handing other TLS traffic to its
// loopback-only manager. An unknown SNI must close cleanly, never panic or login.
func TestDesktopFrontendRejectsManagementSNI(t *testing.T) {
	frontend, err := NewFrontend("127.0.0.1:0", nil, func() (string, string, bool) {
		return "127.0.0.1:1", "proxy.example.test", false
	})
	if err != nil {
		t.Fatal(err)
	}
	defer frontend.Close()
	go frontend.Serve()
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: time.Second}, "tcp", frontend.Addr().String(), &tls.Config{ServerName: "manager.example.test", MinVersion: tls.VersionTLS12})
	if err == nil {
		conn.Close()
		t.Fatal("public entry accepted desktop management TLS")
	}
}
