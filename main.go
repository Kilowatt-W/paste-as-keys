//go:build windows

// paste-as-keys: tippt den Text der Zwischenablage als Tastenanschlaege (Scancodes) in
// VMware-/VNC-Konsolen, wenn dort der Fokus liegt. Fuer Konsolen ohne Clipboard-Sync.
//
// Ablauf: Fenster zeigt die Zwischenablage als Klartext -> bearbeiten -> "Tippen" -> das Tool
// wartet, bis ein Ziel-Fenster (VMware/VNC) den Fokus hat, und tippt dann los.
// Hotkey (Standard Scroll Lock) in einem beliebigen Fenster oeffnet das Editor-Fenster erneut und
// merkt sich dieses Fenster als Ziel (z. B. Browser mit vSphere-Webkonsole, dessen Titel nur der VM-Name ist).
// Zweiter Programmstart holt das Fenster der laufenden Instanz nach vorn.
package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmKeyDown    = 0x0100
	wmKeyUp      = 0x0101
	wmSysKeyDown = 0x0104
	wmSysKeyUp   = 0x0105
)

type kbdLL struct {
	vk, scan, flags, time uint32
	extra                 uintptr
}

var swallowed bool // nur vom Hook-Thread benutzt

func modsMatch() bool {
	return down(vkControl) == cfg.ctrl && down(vkShift) == cfg.shift &&
		down(vkAlt) == cfg.alt && (down(vkLWin) || down(vkRWin)) == cfg.win
}

func hookProc(nCode, wParam, lParam uintptr) uintptr {
	if int32(nCode) >= 0 {
		k := (*kbdLL)(unsafe.Pointer(lParam))
		// Echter Tastendruck (nicht injiziert) waehrend des Tippens: sofort abbrechen und die Taste
		// verschlucken, damit sie sich nicht zwischen die getippten Zeichen mischt.
		// Modifikatoren zaehlen nicht (AltGr erzeugt u. U. ein unechtes LCtrl).
		if typingNow.Load() && cfg.abortOnKey && k.flags&0x10 == 0 &&
			(wParam == wmKeyDown || wParam == wmSysKeyDown) && !isModifierVK(k.vk) {
			abortVK.Store(k.vk)
			abortReq.Store(true)
			return 1
		}
		if k.flags&0x10 == 0 && k.vk == cfg.vk { // 0x10 = injiziert (also von uns selbst)
			isDown := wParam == wmKeyDown || wParam == wmSysKeyDown
			isUp := wParam == wmKeyUp || wParam == wmSysKeyUp
			if isDown {
				if swallowed {
					return 1 // Auto-Repeat schlucken
				}
				// Hotkey wirkt in jedem fremden Fenster; dieses Fenster wird zum Ziel.
				// Nur GetForegroundWindow - der Hook muss schnell bleiben (LL-Hook-Timeout).
				fg, _, _ := pGetForegroundWindow.Call()
				if modsMatch() && fg != 0 && fg != hMain {
					swallowed = true
					target.Store(fg)
					if cfg.menuMask && (cfg.alt || cfg.win) {
						sendMenuMask() // injiziert -> laeuft nicht erneut durch diese Pruefung
					}
					if cfg.editor {
						pPostMessage.Call(hMain, wmShowEditor, 0, 0)
					} else {
						go directPaste()
					}
					return 1
				}
			} else if isUp && swallowed {
				swallowed = false
				return 1
			}
		}
	}
	r, _, _ := pCallNextHookEx.Call(0, nCode, wParam, lParam)
	return r
}

var hookCb = syscall.NewCallback(hookProc)

func main() {
	runtime.LockOSThread()
	loadConfig()
	loadState() // zuletzt im Fenster gewaehlte Optionen (ueberschreiben die ini-Startwerte)
	sysLang, _, _ := pGetUserDefaultUILanguage.Call()
	uiLang = pickLang(cfg.language, uint16(sysLang)&0x3FF)

	mtx, _ := syscall.UTF16PtrFromString("Local\\PasteAsKeysMutex")
	evn, _ := syscall.UTF16PtrFromString("Local\\PasteAsKeysShow")

	_, _, e := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(mtx)))
	if e == syscall.ERROR_ALREADY_EXISTS {
		// Zweiter Start: Fenster der laufenden Instanz nach vorn holen
		pAllowSetForegroundWindow.Call(0xFFFFFFFF)
		if h, _, _ := pOpenEvent.Call(0x0002, 0, uintptr(unsafe.Pointer(evn))); h != 0 {
			pSetEvent.Call(h)
		}
		return
	}

	if !createMainWindow() {
		msgBox(captionBase, tr(mErrWindow))
		return
	}

	trayTip = fmt.Sprintf(tr(mTipIdle), captionBase, appVersion, cfg.hotkeyText)
	trayInit()
	defer trayRemove()

	go updateLoop()

	ev, _, _ := pCreateEvent.Call(0, 0, 0, uintptr(unsafe.Pointer(evn)))
	go func() {
		for {
			pWaitForSingleObject.Call(ev, 0xFFFFFFFF)
			pPostMessage.Call(hMain, wmShowEditor, 0, 0)
		}
	}()

	mod, _, _ := pGetModuleHandle.Call(0)
	hook, _, _ := pSetWindowsHookEx.Call(13 /*WH_KEYBOARD_LL*/, hookCb, mod, 0)
	if hook == 0 {
		msgBox(captionBase, tr(mErrHook))
	}

	if cfg.showOnStart {
		showEditor()
	}

	var m msgT
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if m.message == wmKeyDown && m.hwnd == hEdit && down(vkControl) {
			if m.wParam == vkReturn { // Strg+Enter im Textfeld = Tippen
				pPostMessage.Call(hMain, wmCommand, idSend, 0)
				continue
			}
			if m.wParam == 'A' { // Strg+A = alles markieren
				pSendMessage.Call(hEdit, emSetSel, 0, ^uintptr(0))
				continue
			}
		}
		if r, _, _ := pIsDialogMessage.Call(hMain, uintptr(unsafe.Pointer(&m))); r != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}
