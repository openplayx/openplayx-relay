package relay

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"syscall"
)

func privateUmask()           {}
func restoreOwnership(string) {}

// Windows does not support fsync on a directory handle opened by os.Open.
// The temporary file itself is synced before replacement.
func syncDir(string) error { return nil }
func protectStateDir(path string) error {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}
func detachCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP, HideWindow: true}
}
func lockFile(path string, nonblock bool) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	flags := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK)
	if nonblock {
		flags |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	ov := &windows.Overlapped{}
	if err = windows.LockFileEx(windows.Handle(file.Fd()), flags, 0, 1, 0, ov); err != nil {
		file.Close()
		return nil, err
	}
	return func() { _ = windows.UnlockFileEx(windows.Handle(file.Fd()), 0, 1, 0, ov); file.Close() }, nil
}

// The installer detects this marker and asks the user to quit before an update
// or uninstall; it never force-kills a transport during a configuration write.
func desktopInstallMarker() (func(), error) {
	name, err := windows.UTF16PtrFromString(`Local\OpenPlayXRelay`)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if err != nil && err != windows.ERROR_ALREADY_EXISTS {
		return nil, err
	}
	return func() { _ = windows.CloseHandle(handle) }, nil
}
