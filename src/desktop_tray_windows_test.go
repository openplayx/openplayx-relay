package relay

import (
	"testing"
	"unsafe"
)

func TestDesktopNativeTrayIconAndWin32Layouts(t *testing.T) {
	if unsafe.Sizeof(trayNotifyData{}) != 976 || unsafe.Sizeof(trayMessage{}) != 48 || unsafe.Sizeof(trayWindowClass{}) != 80 {
		t.Fatal("Win32 ABI layout mismatch")
	}
	icon := loadDesktopTrayIcon()
	if icon == 0 {
		t.Fatal("Windows could not decode the embedded blue Link icon")
	}
	defer trayProc("DestroyIcon").Call(icon)
}
