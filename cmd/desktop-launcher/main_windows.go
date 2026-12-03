// The installed Windows entry point has the GUI subsystem, so launching it
// never flashes a console. The console binary remains available for CLI use.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

func main() {
	executable, err := os.Executable()
	if err == nil {
		args := append([]string{"desktop"}, os.Args[1:]...)
		command := exec.Command(filepath.Join(filepath.Dir(executable), "openplayx-relay.exe"), args...)
		command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
		var output []byte
		output, err = command.CombinedOutput()
		if err != nil && len(output) > 0 {
			showError(strings.TrimSpace(string(output)))
			return
		}
	}
	if err != nil {
		showError(err.Error())
	}
}
func showError(message string) {
	text, _ := windows.UTF16PtrFromString(message)
	title, _ := windows.UTF16PtrFromString("OpenPlayX Relay")
	_, _ = windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONERROR)
}
