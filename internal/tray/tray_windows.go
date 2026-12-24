//go:build windows

package tray

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmDestroy           = 0x0002
	wmCommand           = 0x0111
	wmApp               = 0x8000
	wmTrayIcon          = wmApp + 1
	wmLButtonUp         = 0x0202
	wmLButtonDbl        = 0x0203
	wmRButtonUp         = 0x0205
	nimAdd              = 0x00000000
	nimDelete           = 0x00000002
	nimModify           = 0x00000001
	nifMessage          = 0x00000001
	nifIcon             = 0x00000002
	nifTip              = 0x00000004
	nifInfo             = 0x00000010
	ninBalloonUserClick = 0x0405
	mfString            = 0x00000000
	mfSeparator         = 0x00000800
	tpmBottomAlign      = 0x0020
	tpmLeftAlign        = 0x0000

	cmdShow   = 1001
	cmdLock   = 1002
	cmdQuit   = 1003
	cmdUpdate = 1004
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procLoadIconW        = user32.NewProc("LoadIconW")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenuW      = user32.NewProc("AppendMenuW")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procSetForegroundWin = user32.NewProc("SetForegroundWindow")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type point struct {
	X, Y int32
}

type msg struct {
	Hwnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type notifyIconDataW struct {
	CbSize           uint32
	Hwnd             windows.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            windows.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     windows.Handle
}

type Callbacks struct {
	OnShow   func()
	OnLock   func()
	OnQuit   func()
	OnUpdate func()
}

type Tray struct {
	mu       sync.Mutex
	hwnd     windows.Handle
	cb       Callbacks
	stopOnce sync.Once
}

var (
	globalMu   sync.RWMutex
	globalTray *Tray
)

func Start(tooltip string, cb Callbacks) *Tray {
	t := &Tray{cb: cb}
	globalMu.Lock()
	globalTray = t
	globalMu.Unlock()

	go t.run(tooltip)
	return t
}

func (t *Tray) Stop() {
	t.stopOnce.Do(func() {
		t.mu.Lock()
		hwnd := t.hwnd
		t.hwnd = 0
		t.mu.Unlock()
		if hwnd != 0 {
			_, _, _ = procPostMessageW.Call(uintptr(hwnd), wmDestroy, 0, 0)
		}
	})
}

func (t *Tray) Notify(title, message string) {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd == 0 {
		return
	}
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = hwnd
	nid.UID = 1
	nid.UFlags = nifInfo
	title16, _ := syscall.UTF16FromString(title)
	text16, _ := syscall.UTF16FromString(message)
	copy(nid.SzInfoTitle[:], title16)
	copy(nid.SzInfo[:], text16)
	_, _, _ = procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) run(tooltip string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("TermikTrayHiddenWindow")

	wc := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		WndProc:   syscall.NewCallback(trayWndProc),
		Instance:  windows.Handle(hInst),
		ClassName: className,
	}
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(className)),
		0, 0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return
	}

	t.mu.Lock()
	t.hwnd = windows.Handle(hwnd)
	t.mu.Unlock()

	// Load embedded Concept 3 app icon (ID 3 / fallback ID 1 / default application icon)
	hIcon, _, _ := procLoadIconW.Call(hInst, uintptr(3))
	if hIcon == 0 {
		hIcon, _, _ = procLoadIconW.Call(hInst, uintptr(1))
	}
	if hIcon == 0 {
		hIcon, _, _ = procLoadIconW.Call(0, uintptr(32512)) // IDI_APPLICATION
	}

	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.Hwnd = windows.Handle(hwnd)
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTrayIcon
	nid.HIcon = windows.Handle(hIcon)
	tipU16, _ := syscall.UTF16FromString(tooltip)
	copy(nid.SzTip[:], tipU16)

	_, _, _ = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	defer func() {
		_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	}()

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func trayWndProc(hwnd windows.Handle, uMsg uint32, wParam, lParam uintptr) uintptr {
	globalMu.RLock()
	t := globalTray
	globalMu.RUnlock()

	switch uMsg {
	case wmTrayIcon:
		switch lParam {
		case wmLButtonUp, wmLButtonDbl:
			if t != nil && t.cb.OnShow != nil {
				go t.cb.OnShow()
			}
		case ninBalloonUserClick:
			if t != nil && t.cb.OnUpdate != nil {
				go t.cb.OnUpdate()
			}
		case wmRButtonUp:
			showContextMenu(hwnd)
		}
		return 0

	case wmCommand:
		cmd := uint32(wParam & 0xFFFF)
		if t != nil {
			switch cmd {
			case cmdShow:
				if t.cb.OnShow != nil {
					go t.cb.OnShow()
				}
			case cmdLock:
				if t.cb.OnLock != nil {
					go t.cb.OnLock()
				}
			case cmdQuit:
				if t.cb.OnQuit != nil {
					go t.cb.OnQuit()
				}
			case cmdUpdate:
				if t.cb.OnUpdate != nil {
					go t.cb.OnUpdate()
				}
			}
		}
		return 0

	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(uMsg), wParam, lParam)
	return ret
}

func showContextMenu(hwnd windows.Handle) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer func() { _, _, _ = procDestroyMenu.Call(menu) }()

	lblShow, _ := syscall.UTF16PtrFromString("Открыть Termik")
	lblLock, _ := syscall.UTF16PtrFromString("Заблокировать сейф")
	lblQuit, _ := syscall.UTF16PtrFromString("Выход")
	lblUpdate, _ := syscall.UTF16PtrFromString("Проверить обновления")

	_, _, _ = procAppendMenuW.Call(menu, mfString, cmdShow, uintptr(unsafe.Pointer(lblShow)))
	_, _, _ = procAppendMenuW.Call(menu, mfString, cmdLock, uintptr(unsafe.Pointer(lblLock)))
	_, _, _ = procAppendMenuW.Call(menu, mfString, cmdUpdate, uintptr(unsafe.Pointer(lblUpdate)))
	_, _, _ = procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	_, _, _ = procAppendMenuW.Call(menu, mfString, cmdQuit, uintptr(unsafe.Pointer(lblQuit)))

	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWin.Call(uintptr(hwnd))
	_, _, _ = procTrackPopupMenu.Call(menu, tpmLeftAlign|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(hwnd), 0)
	_, _, _ = procPostMessageW.Call(uintptr(hwnd), 0, 0, 0)
}
