package relay

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"path/filepath"
	"syscall"
)

const desktopRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func desktopStartupEnabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, desktopRunKey, registry.QUERY_VALUE)
	if err == registry.ErrNotExist {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer key.Close()
	_, _, err = key.GetStringValue("OpenPlayXRelay")
	if err == registry.ErrNotExist {
		return false, nil
	}
	return err == nil, err
}
func setDesktopStartup(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, desktopRunKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		err = key.DeleteValue("OpenPlayXRelay")
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	launcher := filepath.Join(filepath.Dir(exe), "OpenPlayX Relay.exe")
	args := " --no-browser"
	if _, err = os.Stat(launcher); err != nil {
		launcher = exe
		args = " desktop --no-browser"
	}
	return key.SetStringValue("OpenPlayXRelay", syscall.EscapeArg(launcher)+args)
}

func desktopSystemChinese() bool {
	lang, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	return lang&0x3ff == 4
}
