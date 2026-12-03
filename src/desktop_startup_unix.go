//go:build !windows

package relay

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func desktopStartupPath() (string, error) {
	if runtime.GOOS == "darwin" {
		home, err := os.UserHomeDir()
		return filepath.Join(home, "Library", "LaunchAgents", "com.openplayx.relay.plist"), err
	}
	config, err := os.UserConfigDir()
	return filepath.Join(config, "autostart", "openplayx-relay.desktop"), err
}
func desktopStartupEnabled() (bool, error) {
	path, err := desktopStartupPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}
func desktopExecQuote(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`", `%`, `%%`).Replace(value) + `"`
}
func setDesktopStartup(enabled bool) error {
	path, err := desktopStartupPath()
	if err != nil {
		return err
	}
	if !enabled {
		err = os.Remove(path)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	content, err := desktopStartupContent(executable)
	if err != nil {
		return err
	}

	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0600)
}

func desktopStartupContent(executable string) (string, error) {
	var content string
	if runtime.GOOS == "darwin" {
		if !strings.Contains(executable, ".app/Contents/MacOS/") {
			return "", errors.New("install the macOS app in Applications before enabling login startup")
		}
		launcher := filepath.Join(filepath.Dir(executable), "Relay")
		var escaped bytes.Buffer
		_ = xml.EscapeText(&escaped, []byte(launcher))
		content = fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>Label</key><string>com.openplayx.relay</string><key>ProgramArguments</key><array><string>%s</string><string>--no-browser</string></array><key>RunAtLoad</key><true/></dict></plist>
`, escaped.String())
	} else {
		content = "[Desktop Entry]\nType=Application\nName=OpenPlayX Relay\nComment=Connect your home services\nExec=" + desktopExecQuote(executable) + " desktop --no-browser\nIcon=openplayx-relay\nTerminal=false\nCategories=Network;\nX-GNOME-Autostart-enabled=true\n"
	}
	return content, nil
}

func desktopSystemChinese() bool { return false }
