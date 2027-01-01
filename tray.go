//go:build windows

package main

import (
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unsafe"
)

// Tray-Icon: Status im Tooltip, Benachrichtigung bei Ende des Tippens, Kontextmenue.
// Linksklick = Fenster zeigen, Rechtsklick = Menue.

const (
	wmTray = 0x8002 // WM_APP+2: Callback-Nachricht des Tray-Icons

	nimAdd    = 0
	nimModify = 1
	nimDelete = 2

	nifMessage = 0x01
	nifIcon    = 0x02
	nifTip     = 0x04
	nifInfo    = 0x10

	niifInfo    = 0x01
	niifNoSound = 0x10

	wmLButtonUp = 0x0202
	wmRButtonUp = 0x0205
	wmNull      = 0x0000

	mfString    = 0x0000
	mfGrayed    = 0x0001
	mfSeparator = 0x0800

	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	idTrayShow   = 401
	idTrayType   = 402
	idTrayAbort  = 403
	idTrayQuit   = 404
	idTrayUpdate = 406
	idTrayInfo   = 405 // Versions-/Copyright-Zeilen (deaktiviert)
)

// Menuetexte, die bei jedem Oeffnen gebraucht werden, einmalig erzeugen.
var (
	menuVersion   = u16(captionBase + " " + appVersion)
	menuCopyright = u16(appCopyright)
)

// notifyIconData entspricht NOTIFYICONDATAW (x64: 976 Bytes).
type notifyIconData struct {
	size        uint32
	hwnd        uintptr
	id          uint32
	flags       uint32
	callbackMsg uint32
	icon        uintptr
	tip         [128]uint16
	state       uint32
	stateMask   uint32
	info        [256]uint16
	version     uint32
	infoTitle   [64]uint16
	infoFlags   uint32
	guid        [16]byte
	balloonIcon uintptr
}

var _ [976 - unsafe.Sizeof(notifyIconData{})]byte // Compile-Zeit-Check (x64)
var _ [unsafe.Sizeof(notifyIconData{}) - 976]byte

var (
	trayMu        sync.Mutex // Tooltip wird auch aus der Tipp-Goroutine gesetzt
	trayOn        bool
	trayTip       = captionBase
	hIconSmall    uintptr
	wmTaskbarMade uintptr     // "TaskbarCreated": Explorer neu gestartet -> Icon neu anlegen
	abortReq      atomic.Bool // Abbruch per Tray-Menue (zusaetzlich zu Esc)
)

func copyUTF16(dst []uint16, s string) {
	w := utf16.Encode([]rune(s))
	if len(w) > len(dst)-1 {
		w = w[:len(dst)-1]
	}
	n := copy(dst, w)
	dst[n] = 0
}

func trayCall(op uintptr, flags uint32, fill func(*notifyIconData)) bool {
	nid := notifyIconData{hwnd: hMain, id: 1, flags: flags, callbackMsg: wmTray, icon: hIconSmall}
	nid.size = uint32(unsafe.Sizeof(nid))
	if fill != nil {
		fill(&nid)
	}
	r, _, _ := pShellNotifyIcon.Call(op, uintptr(unsafe.Pointer(&nid)))
	return r != 0
}

// trayAdd legt das Icon an (auch erneut nach Explorer-Neustart).
func trayAdd() {
	trayMu.Lock()
	defer trayMu.Unlock()
	trayOn = trayCall(nimAdd, nifMessage|nifIcon|nifTip, func(n *notifyIconData) { copyUTF16(n.tip[:], trayTip) })
}

func trayRemove() {
	trayMu.Lock()
	defer trayMu.Unlock()
	if trayOn {
		trayCall(nimDelete, 0, nil)
		trayOn = false
	}
}

// traySetTip setzt den Tooltip (Status). Aufruf aus beliebigem Thread.
func traySetTip(s string) {
	trayMu.Lock()
	defer trayMu.Unlock()
	trayTip = s
	if trayOn {
		trayCall(nimModify, nifTip, func(n *notifyIconData) { copyUTF16(n.tip[:], s) })
	}
}

// trayNotify zeigt eine Windows-Benachrichtigung (ohne Ton), wenn notify=1.
func trayNotify(msg string) {
	if !cfg.notify {
		return
	}
	trayInfo(msg)
}

// trayInfo zeigt die Benachrichtigung immer (auch bei notify=0) - fuer Update-Meldungen,
// die der Nutzer selbst angefordert hat bzw. einmal pro neuer Version erscheinen.
func trayInfo(msg string) {
	trayMu.Lock()
	defer trayMu.Unlock()
	if trayOn {
		trayCall(nimModify, nifInfo, func(n *notifyIconData) {
			copyUTF16(n.infoTitle[:], captionBase)
			copyUTF16(n.info[:], msg)
			n.infoFlags = niifInfo | niifNoSound
		})
	}
}

func trayInit() {
	wmTaskbarMade, _, _ = pRegisterWindowMessage.Call(u16("TaskbarCreated"))
	trayAdd()
}

// trayMenu zeigt das Kontextmenue an der Mausposition und fuehrt die Auswahl aus.
func trayMenu() {
	m, _, _ := pCreatePopupMenu.Call()
	if m == 0 {
		return
	}
	defer pDestroyMenu.Call(m)
	busyNow := atomic.LoadInt32(&busy) != 0
	typeFl, abortFl := uintptr(mfString), uintptr(mfString|mfGrayed)
	if busyNow {
		typeFl, abortFl = mfString|mfGrayed, mfString
	}
	// Kopf: Version und Copyright (nur Anzeige, nicht anklickbar)
	pAppendMenu.Call(m, mfString|mfGrayed, idTrayInfo, menuVersion)
	pAppendMenu.Call(m, mfString|mfGrayed, idTrayInfo, menuCopyright)
	pAppendMenu.Call(m, mfSeparator, 0, 0)
	pAppendMenu.Call(m, mfString, idTrayShow, u16(tr(mMenuShow)))
	pAppendMenu.Call(m, typeFl, idTrayType, u16(tr(mMenuType)))
	pAppendMenu.Call(m, abortFl, idTrayAbort, u16(tr(mMenuAbort)))
	pAppendMenu.Call(m, mfSeparator, 0, 0)
	updText, _ := updateMenuItem()
	pAppendMenu.Call(m, mfString, idTrayUpdate, u16(updText))
	pAppendMenu.Call(m, mfSeparator, 0, 0)
	pAppendMenu.Call(m, mfString, idTrayQuit, u16(tr(mQuit)))
	pSetMenuDefaultItem.Call(m, idTrayShow, 0)

	var pt [2]int32
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(hMain) // sonst schliesst sich das Menue nicht beim Klick daneben
	cmd, _, _ := pTrackPopupMenu.Call(m, tpmRightButton|tpmNoNotify|tpmReturnCmd,
		uintptr(pt[0]), uintptr(pt[1]), 0, hMain, 0)
	pPostMessage.Call(hMain, wmNull, 0, 0)

	switch cmd {
	case idTrayShow:
		showEditor()
	case idTrayType:
		go directPaste()
	case idTrayAbort:
		abortReq.Store(true)
	case idTrayUpdate:
		updateMenuAction()
	case idTrayQuit:
		quit()
	}
}

// quit beendet das Programm sauber (Tray-Icon entfernen, sonst bleibt ein Geister-Icon).
func quit() {
	trayRemove()
	pPostQuitMessage.Call(0)
}
