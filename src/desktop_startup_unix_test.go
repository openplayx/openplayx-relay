//go:build !windows

package relay

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDesktopStartupRoundTripInIsolatedHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if runtime.GOOS == "darwin" {
		content, err := desktopStartupContent("/Applications/OpenPlayX Relay.app/Contents/MacOS/openplayx-relay")
		if err != nil {
			t.Fatal(err)
		}
		path, err := desktopStartupPath()
		if err != nil {
			t.Fatal(err)
		}
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	} else if err := setDesktopStartup(true); err != nil {
		t.Fatal(err)
	}
	on, err := desktopStartupEnabled()
	if err != nil || !on {
		t.Fatalf("startup not enabled: %v", err)
	}
	path, err := desktopStartupPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "--no-browser") {
		t.Fatal("login would open an unwanted browser")
	}
	if runtime.GOOS == "darwin" && !strings.HasSuffix(path, filepath.Join("LaunchAgents", "com.openplayx.relay.plist")) {
		t.Fatal(path)
	}
	if err = setDesktopStartup(false); err != nil {
		t.Fatal(err)
	}
	on, err = desktopStartupEnabled()
	if err != nil || on {
		t.Fatalf("startup still enabled: %v", err)
	}
}
func TestDesktopExecQuoteDoesNotExpandShellAndDesktopFields(t *testing.T) {
	value := desktopExecQuote(`/a path/"$HOME` + "`" + `/%file\bin`)
	for _, literal := range []string{`\"`, `\$HOME`, "\\`", `%%file`, `\\bin`} {
		if !strings.Contains(value, literal) {
			t.Fatalf("missing escape %q in %s", literal, value)
		}
	}
}
