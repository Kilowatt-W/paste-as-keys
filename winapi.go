//go:build windows

package main

import (
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pSetWindowsHookEx           = user32.NewProc("SetWindowsHookExW")
	pCallNextHookEx             = user32.NewProc("CallNextHookEx")
	pGetMessage                 = user32.NewProc("GetMessageW")
	pTranslateMessage           = user32.NewProc("TranslateMessage")
	pDispatchMessage            = user32.NewProc("DispatchMessageW")
	pIsDialogMessage            = user32.NewProc("IsDialogMessageW")
	pPostMessage                = user32.NewProc("PostMessageW")
	pSendMessage                = user32.NewProc("SendMessageW")
	pPostQuitMessage            = user32.NewProc("PostQuitMessage")
	pRegisterClassEx            = user32.NewProc("RegisterClassExW")
	pCreateWindowEx             = user32.NewProc("CreateWindowExW")
	pDefWindowProc              = user32.NewProc("DefWindowProcW")
	pShowWindow                 = user32.NewProc("ShowWindow")
	pIsIconic                   = user32.NewProc("IsIconic")
	pIsWindow                   = user32.NewProc("IsWindow")
	pSetForegroundWindow        = user32.NewProc("SetForegroundWindow")
	pSetFocus                   = user32.NewProc("SetFocus")
	pGetClientRect              = user32.NewProc("GetClientRect")
	pFillRect                   = user32.NewProc("FillRect")
	pGetSysColorBrush           = user32.NewProc("GetSysColorBrush")
	pMoveWindow                 = user32.NewProc("MoveWindow")
	pGetForegroundWindow        = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")
	pGetWindowText              = user32.NewProc("GetWindowTextW")
	pGetWindowTextLength        = user32.NewProc("GetWindowTextLengthW")
	pSetWindowText              = user32.NewProc("SetWindowTextW")
	pSendInput                  = user32.NewProc("SendInput")
	pGetAsyncKeyState           = user32.NewProc("GetAsyncKeyState")
	pOpenClipboard              = user32.NewProc("OpenClipboard")
	pCloseClipboard             = user32.NewProc("CloseClipboard")
	pGetClipboardData           = user32.NewProc("GetClipboardData")
	pGetClipboardSequenceNumber = user32.NewProc("GetClipboardSequenceNumber")
	pMessageBox                 = user32.NewProc("MessageBoxW")
	pLoadCursor                 = user32.NewProc("LoadCursorW")
	pLoadImage                  = user32.NewProc("LoadImageW")
	pCreatePopupMenu            = user32.NewProc("CreatePopupMenu")
	pAppendMenu                 = user32.NewProc("AppendMenuW")
	pTrackPopupMenu             = user32.NewProc("TrackPopupMenu")
	pDestroyMenu                = user32.NewProc("DestroyMenu")
	pSetMenuDefaultItem         = user32.NewProc("SetMenuDefaultItem")
	pGetCursorPos               = user32.NewProc("GetCursorPos")
	pRegisterWindowMessage      = user32.NewProc("RegisterWindowMessageW")

	pShellNotifyIcon          = shell32.NewProc("Shell_NotifyIconW")
	pGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	pSetProcessDPIAware       = user32.NewProc("SetProcessDPIAware")
	pAttachThreadInput        = user32.NewProc("AttachThreadInput")
	pAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
	pGetDC                    = user32.NewProc("GetDC")
	pReleaseDC                = user32.NewProc("ReleaseDC")

	pCreateFont    = gdi32.NewProc("CreateFontW")
	pGetDeviceCaps = gdi32.NewProc("GetDeviceCaps")
	pSetBkMode     = gdi32.NewProc("SetBkMode")

	pGetModuleHandle           = kernel32.NewProc("GetModuleHandleW")
	pOpenProcess               = kernel32.NewProc("OpenProcess")
	pQueryFullProcessImageName = kernel32.NewProc("QueryFullProcessImageNameW")
	pCloseHandle               = kernel32.NewProc("CloseHandle")
	pGlobalLock                = kernel32.NewProc("GlobalLock")
	pGlobalUnlock              = kernel32.NewProc("GlobalUnlock")
	pCreateMutex               = kernel32.NewProc("CreateMutexW")
	pCreateEvent               = kernel32.NewProc("CreateEventW")
	pOpenEvent                 = kernel32.NewProc("OpenEventW")
	pSetEvent                  = kernel32.NewProc("SetEvent")
	pWaitForSingleObject       = kernel32.NewProc("WaitForSingleObject")
	pGetCurrentThreadId        = kernel32.NewProc("GetCurrentThreadId")
	pGetUserDefaultUILanguage  = kernel32.NewProc("GetUserDefaultUILanguage")
)

const (
	vkShift   = 0x10
	vkControl = 0x11
	vkAlt     = 0x12
	vkLWin    = 0x5B
	vkRWin    = 0x5C
	vkEscape  = 0x1B
	vkReturn  = 0x0D
)

var keepAlive [][]uint16 // statische Strings fuer Win32-Aufrufe (wenige, bewusst nie freigegeben)

// u16 liefert einen dauerhaft gueltigen UTF-16-Zeiger fuer feste Texte.
func u16(s string) uintptr {
	w := utf16.Encode([]rune(s + "\x00"))
	keepAlive = append(keepAlive, w)
	return uintptr(unsafe.Pointer(&w[0]))
}

// setText setzt einen Fenstertext (auch grosse Texte, ohne Dauerreferenz).
func setText(h uintptr, s string) {
	w := utf16.Encode([]rune(s + "\x00"))
	pSetWindowText.Call(h, uintptr(unsafe.Pointer(&w[0])))
	runtime.KeepAlive(w)
}

func getText(h uintptr) string {
	n, _, _ := pGetWindowTextLength.Call(h)
	buf := make([]uint16, n+2)
	r, _, _ := pGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return string(utf16.Decode(buf[:r]))
}

func down(vk int) bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func waitUntil(cond func() bool, max time.Duration) bool {
	deadline := time.Now().Add(max)
	for !cond() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

func msgBox(title, text string) {
	pMessageBox.Call(0, u16(text), u16(title), 0x40)
}

// ---------------------------------------------------------------- Vordergrundfenster

type fgInfo struct {
	hwnd  uintptr
	exe   string
	title string
}

func foreground() fgInfo {
	var fi fgInfo
	h, _, _ := pGetForegroundWindow.Call()
	fi.hwnd = h
	if h == 0 {
		return fi
	}
	var pid uint32
	pGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
	fi.title = strings.ToLower(getText(h))

	// PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
	ph, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid))
	if ph != 0 {
		pb := make([]uint16, 1024)
		sz := uint32(len(pb))
		r, _, _ := pQueryFullProcessImageName.Call(ph, 0, uintptr(unsafe.Pointer(&pb[0])), uintptr(unsafe.Pointer(&sz)))
		if r != 0 {
			full := syscall.UTF16ToString(pb[:sz])
			fi.exe = strings.ToLower(filepath.Base(strings.ReplaceAll(full, "\\", "/")))
		}
		pCloseHandle.Call(ph)
	}
	return fi
}

// forceForeground holt ein eigenes Fenster zuverlaessig nach vorn (Foreground-Lock umgehen).
func forceForeground(hwnd uintptr) {
	fg, _, _ := pGetForegroundWindow.Call()
	var fgTid, me uintptr
	if fg != 0 {
		fgTid, _, _ = pGetWindowThreadProcessId.Call(fg, 0)
	}
	me, _, _ = pGetCurrentThreadId.Call()
	if fgTid != 0 && fgTid != me {
		pAttachThreadInput.Call(me, fgTid, 1)
		pSetForegroundWindow.Call(hwnd)
		pAttachThreadInput.Call(me, fgTid, 0)
		return
	}
	pSetForegroundWindow.Call(hwnd)
}

// ---------------------------------------------------------------- Zwischenablage

func clipboardText() string {
	opened := false
	for i := 0; i < 10; i++ {
		if r, _, _ := pOpenClipboard.Call(0); r != 0 {
			opened = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !opened {
		return ""
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(13) // CF_UNICODETEXT: reiner Text, nie Formatierung
	if h == 0 {
		return ""
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer pGlobalUnlock.Call(h)
	var u []uint16
	for off := uintptr(0); ; off += 2 {
		c := *(*uint16)(unsafe.Pointer(p + off))
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

// ---------------------------------------------------------------- SendInput

type input struct {
	typ   uint32
	_     uint32
	vk    uint16
	scan  uint16
	flags uint32
	time  uint32
	extra uintptr
	_     [8]byte
}

var _ [40 - unsafe.Sizeof(input{})]byte // Compile-Zeit-Check: INPUT = 40 Bytes (x64)
var _ [unsafe.Sizeof(input{}) - 40]byte

const (
	keyeventfExtended = 0x1
	keyeventfKeyUp    = 0x2
	keyeventfUnicode  = 0x4
	keyeventfScancode = 0x8
)

func sendRaw(vk, scan uint16, flags uint32) {
	in := input{typ: 1, vk: vk, scan: scan, flags: flags}
	pSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
}

func sendScan(sc uint16, ext, up bool) {
	fl := uint32(keyeventfScancode)
	if ext {
		fl |= keyeventfExtended
	}
	if up {
		fl |= keyeventfKeyUp
	}
	sendRaw(0, sc, fl)
}

// vkMenuMask ist eine von Windows nicht belegte virtuelle Taste (wie bei AutoHotkey).
const vkMenuMask = 0xE8

// sendMenuMask drueckt kurz die unbelegte Taste, waehrend Alt/Win noch gehalten wird.
// Dadurch gilt Alt/Win beim Loslassen nicht als "allein gedrueckt": kein Menue (Alt), kein Startmenue (Win).
// Ohne Scancode, damit VMware/VNC (die mit Scancodes arbeiten) nichts an den Gast weitergeben.
func sendMenuMask() {
	sendRaw(vkMenuMask, 0, 0)
	sendRaw(vkMenuMask, 0, keyeventfKeyUp)
}

func sendUnicode(u uint16) {
	sendRaw(0, u, keyeventfUnicode)
	sendRaw(0, u, keyeventfUnicode|keyeventfKeyUp)
}
