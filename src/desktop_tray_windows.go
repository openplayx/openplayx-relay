package relay

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed desktop-assets/icon.ico
var windowsTrayIcon []byte
var trayUser32 = windows.NewLazySystemDLL("user32.dll")
var trayShell32 = windows.NewLazySystemDLL("shell32.dll")
var trayKernel32 = windows.NewLazySystemDLL("kernel32.dll")

func trayProc(name string) *windows.LazyProc { return trayUser32.NewProc(name) }
func trayUTF16(s string) *uint16             { p, _ := windows.UTF16PtrFromString(s); return p }

type trayPoint struct{ X, Y int32 }
type trayMessage struct {
	Window         uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Point          trayPoint
	Private        uint32
}
type trayWindowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}
type trayNotifyData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                windows.GUID
	BalloonIcon         uintptr
}

const trayEvent = 0x8001
const trayUpdate = 0x8002
const trayQuitResult = 0x8003

type windowsTray struct {
	store                 *Store
	window, icon, taskbar uintptr
	notify                trayNotifyData
	mu                    sync.Mutex
	state                 string
	lastErr               error
	stopping              bool
}

func (t *windowsTray) showError(err error) {
	if err != nil {
		windows.MessageBox(0, trayUTF16(err.Error()), trayUTF16("OpenPlayX Relay"), windows.MB_OK|windows.MB_ICONERROR)
	}
}
func (t *windowsTray) addIcon() bool {
	t.notify = trayNotifyData{Window: t.window, ID: 1, Flags: 1 | 2 | 4 | 0x80, Callback: trayEvent, Icon: t.icon}
	t.notify.Size = uint32(unsafe.Sizeof(t.notify))
	copy(t.notify.Tip[:], syscall.StringToUTF16("OpenPlayX Relay"))
	ok, _, _ := trayShell32.NewProc("Shell_NotifyIconW").Call(0, uintptr(unsafe.Pointer(&t.notify)))
	t.notify.Version = 4
	trayShell32.NewProc("Shell_NotifyIconW").Call(4, uintptr(unsafe.Pointer(&t.notify)))
	return ok != 0
}
func (t *windowsTray) refresh() {
	state, err := desktopOwnerCall(t.store, "status")
	t.mu.Lock()
	t.state = stringValue(state["state"])
	if err != nil {
		t.state = "unavailable"
	}
	t.mu.Unlock()
	trayProc("PostMessageW").Call(t.window, trayUpdate, 0, 0)
}
func (t *windowsTray) stop() {
	if t.stopping {
		return
	}
	t.stopping = true
	go func() {
		err := stopDesktop(t.store)
		t.mu.Lock()
		t.lastErr = err
		t.mu.Unlock()
		trayProc("PostMessageW").Call(t.window, trayQuitResult, 0, 0)
	}()
}
func (t *windowsTray) menu() {
	menu, _, _ := trayProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer trayProc("DestroyMenu").Call(menu)
	appendItem := func(flags, id uintptr, label string) {
		trayProc("AppendMenuW").Call(menu, flags, id, uintptr(unsafe.Pointer(trayUTF16(label))))
	}
	t.mu.Lock()
	state := t.state
	t.mu.Unlock()
	appendItem(1, 0, "OpenPlayX Relay · "+desktopStatusLabel(state))
	appendItem(1, 0, "v"+version)
	appendItem(0x800, 0, "")
	appendItem(0, 1, desktopText("Open management page", "打开管理页面"))
	flags := uintptr(0)
	if on, err := desktopStartupEnabled(); err == nil && on {
		flags = 8
	}
	appendItem(flags, 2, desktopText("Start at login", "登录时启动"))
	appendItem(0, 3, desktopText("Show logs", "查看日志"))
	appendItem(0x800, 0, "")
	flags = 0
	if t.stopping {
		flags = 1
	}
	appendItem(flags, 4, desktopText("Quit Relay", "退出 Relay"))
	var point trayPoint
	trayProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&point)))
	trayProc("SetForegroundWindow").Call(t.window)
	selected, _, _ := trayProc("TrackPopupMenu").Call(menu, 0x100|2, uintptr(point.X), uintptr(point.Y), 0, t.window, 0)
	trayProc("PostMessageW").Call(t.window, 0, 0, 0)
	switch selected {
	case 1:
		go func() { t.showError(openDesktopRecord(t.store)) }()
	case 2:
		on, err := desktopStartupEnabled()
		if err == nil {
			err = setDesktopStartup(!on)
		}
		t.showError(err)
	case 3:
		t.showError(exec.Command("explorer.exe", t.store.dir).Start())
	case 4:
		t.stop()
	}
}
func (t *windowsTray) windowProc(window uintptr, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case trayEvent:
		event := lparam & 0xffff
		if event == 0x7b || event == 0x205 {
			t.menu()
		} else if event == 0x400 || event == 0x401 {
			go func() { t.showError(openDesktopRecord(t.store)) }()
		}
		return 0
	case trayUpdate:
		t.mu.Lock()
		state := t.state
		t.mu.Unlock()
		t.notify.Flags = 4 | 0x80
		for i := range t.notify.Tip {
			t.notify.Tip[i] = 0
		}
		copy(t.notify.Tip[:], syscall.StringToUTF16("OpenPlayX Relay · "+desktopStatusLabel(state)))
		trayShell32.NewProc("Shell_NotifyIconW").Call(1, uintptr(unsafe.Pointer(&t.notify)))
		if !exists(t.store.file("desktop.json")) {
			trayProc("DestroyWindow").Call(window)
		}
		return 0
	case trayQuitResult:
		t.mu.Lock()
		err := t.lastErr
		t.mu.Unlock()
		if err == nil {
			trayProc("DestroyWindow").Call(window)
		} else {
			t.stopping = false
			t.showError(err)
		}
		return 0
	case 0x11:
		return 1 // Let the user's session end normally.
	case 0x16:
		if wparam != 0 {
			go stopDesktop(t.store)
		}
		return 0
	case 2:
		trayProc("PostQuitMessage").Call(0)
		return 0
	}
	if t.taskbar != 0 && uintptr(message) == t.taskbar {
		t.addIcon()
		return 0
	}
	result, _, _ := trayProc("DefWindowProcW").Call(window, uintptr(message), wparam, lparam)
	return result
}
func runDesktopTray(store *Store) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t := &windowsTray{store: store, state: "connecting"}
	t.icon = loadDesktopTrayIcon()
	if t.icon == 0 {
		return errors.New("could not create Relay tray icon")
	}
	defer trayProc("DestroyIcon").Call(t.icon)
	instance, _, _ := trayKernel32.NewProc("GetModuleHandleW").Call(0)
	name := trayUTF16("OpenPlayXRelayTray")
	class := trayWindowClass{Instance: instance, ClassName: name, Proc: syscall.NewCallback(t.windowProc)}
	class.Size = uint32(unsafe.Sizeof(class))
	if result, _, _ := trayProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class))); result == 0 {
		return errors.New("could not register Relay tray window")
	}
	defer trayProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(name)), instance)
	t.window, _, _ = trayProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if t.window == 0 {
		return errors.New("could not create Relay tray window")
	}
	defer trayProc("DestroyWindow").Call(t.window)
	t.taskbar, _, _ = trayProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(trayUTF16("TaskbarCreated"))))
	if !t.addIcon() {
		return errors.New("Windows notification area is unavailable")
	}
	defer trayShell32.NewProc("Shell_NotifyIconW").Call(2, uintptr(unsafe.Pointer(&t.notify)))
	done := make(chan struct{})
	defer close(done)
	go func() {
		t.refresh()
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				t.refresh()
			}
		}
	}()
	var message trayMessage
	for {
		result, _, _ := trayProc("GetMessageW").Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(result) <= 0 {
			break
		}
		trayProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&message)))
		trayProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&message)))
	}
	return nil
}

func loadDesktopTrayIcon() uintptr {
	// The embedded 32px PNG ICO frame works independently of installation paths.
	entry := 6 + 2*16
	length := int(binary.LittleEndian.Uint32(windowsTrayIcon[entry+8:]))
	offset := int(binary.LittleEndian.Uint32(windowsTrayIcon[entry+12:]))
	icon, _, _ := trayProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&windowsTrayIcon[offset])), uintptr(length), 1, 0x30000, 32, 32, 0)
	return icon
}
