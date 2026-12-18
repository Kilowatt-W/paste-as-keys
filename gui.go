//go:build windows

package main

import (
	"fmt"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

const (
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmClose         = 0x0010
	wmGetMinMaxInfo = 0x0024
	wmEraseBkgnd    = 0x0014
	wmPrintClient   = 0x0318
	wmCtlColorBtn   = 0x0135
	wmCtlColorStat  = 0x0138
	wmSetFont       = 0x0030
	wmCommand       = 0x0111
	wmShowEditor    = 0x8001 // WM_APP+1: Editor-Fenster zeigen

	wsOverlappedWindow = 0x00CF0000
	wsClipChildren     = 0x02000000 // NICHT verwenden: Gruppenboxen malen ihr Inneres nicht selbst (sonst weiss)
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x00010000
	wsGroup            = 0x00020000
	wsVScroll          = 0x00200000
	wsExClientEdge     = 0x200

	esMultiline  = 0x0004
	esAutoVScrol = 0x0040
	esWantReturn = 0x1000

	bsDefPushButton = 1
	bsAutoCheckBox  = 3
	bsGroupBox      = 7
	bsAutoRadio     = 9
	ssEndEllipsis   = 0x4000

	bmGetCheck = 0x00F0
	bmSetCheck = 0x00F1
	emSetSel   = 0x00B1
	emLimit    = 0x00C5

	idCancel = 2
	idEdit   = 100
	idReload = 101
	idSend   = 102
	idQuit   = 103
	idStrip  = 104
)

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   uintptr
	className  uintptr
	iconSm     uintptr
}

type rect struct{ left, top, right, bottom int32 }

type msgT struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
}

var (
	hInst, hMain, hEdit, hStatus, hLabel    uintptr
	hGrpLay, hGrpEnc, hDE, hUS, hUTF8, hISO uintptr
	hTrim, hReload, hSend, hStrip, hQuit    uintptr
	fontUI, fontMono                        uintptr
	dpi                                     = 96
	lastSeq                                 uintptr
)

func sc(n int) int { return n * dpi / 96 }

var wndProcCb = syscall.NewCallback(wndProc)

func mk(class, text string, style, ex uint32, id int, font uintptr) uintptr {
	h, _, _ := pCreateWindowEx.Call(uintptr(ex), u16(class), u16(text), uintptr(style|wsChild|wsVisible),
		0, 0, 10, 10, hMain, uintptr(id), hInst, 0)
	pSendMessage.Call(h, wmSetFont, font, 1)
	return h
}

func createMainWindow() bool {
	pSetProcessDPIAware.Call()
	dc, _, _ := pGetDC.Call(0)
	d, _, _ := pGetDeviceCaps.Call(dc, 88) // LOGPIXELSX
	pReleaseDC.Call(0, dc)
	if int(d) > dpi {
		dpi = int(d)
	}
	hInst, _, _ = pGetModuleHandle.Call(0)

	mkFont := func(pt int, face string) uintptr {
		height := -(pt * dpi / 72)
		h, _, _ := pCreateFont.Call(uintptr(height), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, u16(face))
		return h
	}
	fontUI = mkFont(9, "Segoe UI")
	fontMono = mkFont(10, "Consolas")

	cur, _, _ := pLoadCursor.Call(0, 32512) // IDC_ARROW
	// Icon "APP" aus den Ressourcen (winres/icon.ico), je passende Groesse fuer Taskleiste und Titelleiste
	loadIcon := func(metricX, metricY uintptr) uintptr {
		cx, _, _ := pGetSystemMetrics.Call(metricX)
		cy, _, _ := pGetSystemMetrics.Call(metricY)
		h, _, _ := pLoadImage.Call(hInst, u16("APP"), 1 /*IMAGE_ICON*/, cx, cy, 0)
		return h
	}
	hIconSmall = loadIcon(49, 50) // SM_CXSMICON, SM_CYSMICON - auch fuers Tray
	wc := wndClassEx{
		style: 3, wndProc: wndProcCb, instance: hInst, cursor: cur,
		icon:       loadIcon(11, 12), // SM_CXICON, SM_CYICON
		iconSm:     hIconSmall,
		background: 16, // COLOR_BTNFACE+1
		className:  u16("PasteAsKeysWnd"),
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, _ := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return false
	}

	w, h := sc(780), sc(540)
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x, y := (int(sw)-w)/2, (int(sh)-h)/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	hMain, _, _ = pCreateWindowEx.Call(0, u16("PasteAsKeysWnd"), u16(captionBase),
		uintptr(wsOverlappedWindow), uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		0, 0, hInst, 0)
	if hMain == 0 {
		return false
	}

	hLabel = mk("STATIC", "Zwischenablage als Klartext - vor dem Tippen editierbar:", 0, 0, 0, fontUI)
	hEdit = mk("EDIT", "", esMultiline|esAutoVScrol|esWantReturn|wsVScroll|wsTabStop, wsExClientEdge, idEdit, fontMono)
	pSendMessage.Call(hEdit, emLimit, 0, 0)

	hGrpLay = mk("BUTTON", "Tastaturlayout im Gast", bsGroupBox, 0, 0, fontUI)
	hGrpEnc = mk("BUTTON", "Zeichensatz", bsGroupBox, 0, 0, fontUI)
	hDE = mk("BUTTON", "Deutsch (QWERTZ)", bsAutoRadio|wsGroup|wsTabStop, 0, 201, fontUI)
	hUS = mk("BUTTON", "Englisch (US, QWERTY)", bsAutoRadio, 0, 202, fontUI)
	hUTF8 = mk("BUTTON", "UTF-8 (Text unveraendert)", bsAutoRadio|wsGroup|wsTabStop, 0, 211, fontUI)
	hISO = mk("BUTTON", "ISO-8859-1 (Sonderzeichen ersetzen)", bsAutoRadio, 0, 212, fontUI)
	hTrim = mk("BUTTON", "Abschliessende Zeilenumbrueche entfernen (kein Enter am Ende)", bsAutoCheckBox|wsTabStop, 0, 301, fontUI)
	hReload = mk("BUTTON", "Zwischenablage neu laden", wsTabStop, 0, idReload, fontUI)
	hSend = mk("BUTTON", "Tippen  (Strg+Enter)", bsDefPushButton|wsTabStop, 0, idSend, fontUI)
	hStrip = mk("BUTTON", "Markdown/HTML entfernen", wsTabStop, 0, idStrip, fontUI)
	hQuit = mk("BUTTON", "Beenden", wsTabStop, 0, idQuit, fontUI)
	hStatus = mk("STATIC", "", ssEndEllipsis, 0, 0, fontUI)

	applyOptions(cfg.opts)
	layoutControls()
	return true
}

func move(h uintptr, x, y, w, hgt int) {
	pMoveWindow.Call(h, uintptr(x), uintptr(y), uintptr(w), uintptr(hgt), 1)
}

func layoutControls() {
	if hStatus == 0 {
		return
	}
	var rc rect
	pGetClientRect.Call(hMain, uintptr(unsafe.Pointer(&rc)))
	w, h := int(rc.right), int(rc.bottom)

	m, gap := sc(10), sc(6)
	statusH, btnH, chkH, grpH, labelH := sc(20), sc(30), sc(22), sc(68), sc(18)

	statusY := h - m - statusH
	btnY := statusY - gap - btnH
	chkY := btnY - gap - chkH
	grpY := chkY - gap - grpH
	editY := m + labelH + sc(2)
	editH := grpY - gap - editY
	if editH < sc(40) {
		editH = sc(40)
	}

	move(hLabel, m, m, w-2*m, labelH)
	move(hEdit, m, editY, w-2*m, editH)

	half := (w - 2*m - gap) / 2
	x2 := m + half + gap
	rw := half - sc(24)
	move(hGrpLay, m, grpY, half, grpH)
	move(hGrpEnc, x2, grpY, half, grpH)
	move(hDE, m+sc(12), grpY+sc(20), rw, sc(20))
	move(hUS, m+sc(12), grpY+sc(42), rw, sc(20))
	move(hUTF8, x2+sc(12), grpY+sc(20), rw, sc(20))
	move(hISO, x2+sc(12), grpY+sc(42), rw, sc(20))

	move(hTrim, m, chkY, w-2*m, chkH)
	move(hReload, m, btnY, sc(170), btnH)
	move(hSend, m+sc(170)+gap, btnY, sc(190), btnH)
	move(hStrip, m+sc(360)+2*gap, btnY, sc(200), btnH)
	move(hQuit, w-m-sc(100), btnY, sc(100), btnH)
	move(hStatus, m, statusY, w-2*m, statusH)
}

// ---------------------------------------------------------------- Optionen / Text

func checked(h uintptr) bool {
	r, _, _ := pSendMessage.Call(h, bmGetCheck, 0, 0)
	return r == 1
}

func setChecked(h uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	pSendMessage.Call(h, bmSetCheck, v, 0)
}

func readOptions() options {
	o := options{layout: "de"}
	if checked(hUS) {
		o.layout = "us"
	}
	o.iso = checked(hISO)
	o.trimNL = checked(hTrim)
	return o
}

func applyOptions(o options) {
	setChecked(hDE, o.layout != "us")
	setChecked(hUS, o.layout == "us")
	setChecked(hUTF8, !o.iso)
	setChecked(hISO, o.iso)
	setChecked(hTrim, o.trimNL)
}

func setStatus(s string) {
	if hStatus != 0 {
		setText(hStatus, s)
	}
}

// setCaption setzt Fenstertitel und Tray-Tooltip (Status).
func setCaption(s string) {
	if hMain != 0 {
		setText(hMain, s)
	}
	traySetTip(s)
}

func getEditText() string {
	return strings.ReplaceAll(getText(hEdit), "\r\n", "\n")
}

func loadClipboard(force bool) {
	seq, _, _ := pGetClipboardSequenceNumber.Call()
	if !force && seq == lastSeq && lastSeq != 0 {
		return // Zwischenablage unveraendert: eigene Bearbeitung im Fenster behalten
	}
	lastSeq = seq
	t := cleanText(clipboardText())
	setText(hEdit, strings.ReplaceAll(t, "\n", "\r\n"))
	if t == "" {
		setStatus("Die Zwischenablage enthaelt keinen Text.")
		return
	}
	setStatus(fmt.Sprintf("Geladen: %d Zeichen, %d Zeilen - als Klartext, Formatierung entfernt.",
		utf8.RuneCountInString(t), strings.Count(t, "\n")+1))
}

// stripEditor entfernt Markdown/HTML aus dem Editor-Text (nur auf Knopfdruck).
// "Zwischenablage neu laden" stellt das Original wieder her.
func stripEditor() {
	t, kind := stripMarkup(getEditText())
	if kind == "" {
		setStatus("Kein Markdown/HTML gefunden - Text unveraendert.")
		return
	}
	t = cleanText(t)
	setText(hEdit, strings.ReplaceAll(t, "\n", "\r\n"))
	setStatus(fmt.Sprintf("%s entfernt: %d Zeichen, %d Zeilen. Original: \"Zwischenablage neu laden\".",
		kind, utf8.RuneCountInString(t), strings.Count(t, "\n")+1))
	pSetFocus.Call(hEdit)
}

// ---------------------------------------------------------------- Aktionen

func showEditor() {
	loadClipboard(false)
	if r, _, _ := pIsIconic.Call(hMain); r != 0 {
		pShowWindow.Call(hMain, 9) // SW_RESTORE
	} else {
		pShowWindow.Call(hMain, 5) // SW_SHOW
	}
	forceForeground(hMain)
	pSetFocus.Call(hEdit)
	setCaption(captionBase + targetHint())
}

func minimizeEditor() { pShowWindow.Call(hMain, 6) } // SW_MINIMIZE

// hideEditor blendet das Fenster aus (nur noch im Tray). Ohne Tray-Icon nur minimieren,
// sonst waere das Programm unsichtbar.
func hideEditor() {
	if trayOn {
		pShowWindow.Call(hMain, 0) // SW_HIDE
	} else {
		minimizeEditor()
	}
}

func startSend() {
	text := getEditText()
	o := readOptions()
	minimizeEditor() // Fokus geht zurueck zum vorherigen Fenster (z. B. VMware-Konsole)
	go typeFlow(text, o)
}

// directPaste: Hotkey ohne Editor (editor=0 in der ini).
func directPaste() {
	typeFlow(clipboardText(), readOptions())
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmSize:
		layoutControls()
		return 0
	// Hintergrund einheitlich in Fensterfarbe (COLOR_BTNFACE): Die Gruppenboxen (Common Controls v6)
	// holen ihr Inneres per WM_PRINTCLIENT/WM_CTLCOLORSTATIC vom Elternfenster - DefWindowProc malt
	// bei WM_PRINTCLIENT nichts, das Innere blieb weiss.
	case wmEraseBkgnd, wmPrintClient:
		var rc rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		br, _, _ := pGetSysColorBrush.Call(15) // COLOR_BTNFACE
		pFillRect.Call(wp, uintptr(unsafe.Pointer(&rc)), br)
		return 1
	case wmCtlColorStat, wmCtlColorBtn:
		pSetBkMode.Call(wp, 1) // TRANSPARENT: Text ohne eigenen Hintergrundbalken
		br, _, _ := pGetSysColorBrush.Call(15)
		return br
	case wmGetMinMaxInfo:
		*(*[2]int32)(unsafe.Pointer(lp + 24)) = [2]int32{int32(sc(720)), int32(sc(480))} // ptMinTrackSize
		return 0
	case wmCommand:
		switch wp & 0xFFFF {
		case 201, 202, 211, 212, 301: // Layout, Zeichensatz, Zeilenumbrueche: Auswahl merken
			if wp>>16 == 0 { // BN_CLICKED
				if err := saveState(readOptions()); err != nil {
					setStatus("Auswahl konnte nicht gespeichert werden: " + err.Error())
				}
			}
		case idStrip:
			stripEditor()
		case idReload:
			loadClipboard(true)
		case idSend:
			startSend()
		case idQuit:
			quit()
		case idCancel: // Esc im Fenster
			hideEditor()
		}
		return 0
	case wmShowEditor:
		showEditor()
		return 0
	case wmClose:
		hideEditor() // X blendet nur aus (ins Tray); beenden per Button oder Tray-Menue
		return 0
	case wmTray:
		switch lp & 0xFFFF {
		case wmLButtonUp:
			showEditor()
		case wmRButtonUp:
			trayMenu()
		}
		return 0
	case wmDestroy:
		quit()
		return 0
	}
	if wmTaskbarMade != 0 && msg == wmTaskbarMade {
		trayAdd() // Explorer neu gestartet
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}
