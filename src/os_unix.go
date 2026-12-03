//go:build !windows

package relay

import (
	"os"
	"os/exec"
	"syscall"
)

func privateUmask()                { syscall.Umask(0o077) }
func protectStateDir(string) error { return nil }
func detachCommand(cmd *exec.Cmd)  { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
func lockFile(path string, nonblock bool) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	flags := syscall.LOCK_EX
	if nonblock {
		flags |= syscall.LOCK_NB
	}
	if err = syscall.Flock(int(file.Fd()), flags); err != nil {
		file.Close()
		return nil, err
	}
	return func() { _ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN); file.Close() }, nil
}

// restoreOwnership keeps a service-owned directory readable by the service
// after a root CLI command wrote files into it.
func restoreOwnership(directory string) {
	if os.Geteuid() != 0 {
		return
	}
	info, err := os.Stat(directory)
	if err != nil {
		return
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid == 0 {
		return
	}
	_ = chownTree(directory, int(stat.Uid), int(stat.Gid))
}

func syncDir(directory string) error {
	descriptor, err := os.Open(directory)
	if err != nil {
		return err
	}
	defer descriptor.Close()
	return descriptor.Sync()
}

func desktopInstallMarker() (func(), error) { return func() {}, nil }
