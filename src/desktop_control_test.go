package relay

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestDesktopOwnerControlIsLocalAuthenticatedAndMinimal(t *testing.T) {
	f := newFixture(t, roleRelay)
	server := startServer(t, f.store, f.saved["management"].(obj), "127.0.0.1:0")
	if err := server.prepareDesktop(); err != nil {
		t.Fatal(err)
	}
	c := &client{t: t, base: "http://" + server.listener.Addr().String(), host: server.listener.Addr().String()}
	c.origin = c.base
	if status, _, _ := c.request("POST", "/api/desktop/control", obj{"token": "wrong", "action": "status"}, nil); status != 401 {
		t.Fatalf("untrusted native control: %d", status)
	}
	if status, _, _ := c.request("POST", "/api/desktop/control", obj{"token": server.desktop.ownerToken, "action": "stop"}, map[string]string{"Origin": "https://foreign.example"}); status != 403 {
		t.Fatalf("cross-origin stop: %d", status)
	}
	if status, _, _ := c.request("POST", "/api/desktop/control", obj{"token": server.desktop.ownerToken, "action": "status"}, nil); status != 200 {
		t.Fatalf("owner status: %d", status)
	}
	for _, token := range []string{"", "wrong"} {
		if status, _, _ := c.request("POST", "/api/desktop/control", obj{"token": token, "action": "status"}, nil); status != http.StatusUnauthorized {
			t.Fatalf("untrusted control accepted: %d", status)
		}
	}
	owner := server.desktop.ownerToken
	status, body, _ := c.request("POST", "/api/desktop/control", obj{"token": owner, "action": "status"}, nil)
	if status != 200 || body["state"] != "unconfigured" || len(body) != 2 {
		t.Fatalf("unexpected native status: %d %v", status, body)
	}
	if strings.Contains(canonical(body), owner) {
		t.Fatal("owner token leaked in native status")
	}
	if status, _, _ := c.request("POST", "/api/desktop/control", obj{"token": owner, "action": "invalid"}, nil); status != 400 {
		t.Fatalf("invalid action accepted: %d", status)
	}
	remote := &http.Request{RemoteAddr: "192.168.1.2:1234"}
	if err := server.desktopControl(nil, remote, obj{"token": owner, "action": "status"}); err == nil {
		t.Fatal("LAN peer accepted by native controls")
	}
	// Browser sessions never substitute for the separate native owner credential.
	if status, _, _ := c.request("POST", "/api/desktop/control", obj{"token": owner, "action": "status"}, map[string]string{"Origin": "https://untrusted.example"}); status != 403 {
		t.Fatalf("cross-origin native request accepted: %d", status)
	}
	result, err := desktopOwnerCall(f.store, "status")
	if err != nil || result["state"] != "unconfigured" {
		t.Fatalf("owner client failed: %v %v", result, err)
	}
	if _, err = desktopOwnerCall(f.store, "stop"); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		if _, err = desktopOwnerCall(f.store, "status"); err != nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("native Stop did not close the manager")
}
