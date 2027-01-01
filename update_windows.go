//go:build windows

package main

// Update-Pruefung, Windows-Teil: HTTPS-GET ueber WinHTTP (nutzt die System-Proxy-Einstellungen
// und den Windows-Zertifikatsspeicher), Hintergrund-Pruefung, Tray-Menue-Anbindung.
// Einziger Netzwerkkontakt des Programms: GET https://api.github.com/... (kein Cookie, keine
// Nutzdaten, nur User-Agent "Paste-as-Keys/<Version>"). Abschaltbar mit updatecheck=0.
// Fehler sind still (ausser bei manueller Pruefung): Firmennetz ohne Internet ist kein Problem.

import (
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	winhttp = syscall.NewLazyDLL("winhttp.dll")

	pWinHttpOpen              = winhttp.NewProc("WinHttpOpen")
	pWinHttpConnect           = winhttp.NewProc("WinHttpConnect")
	pWinHttpOpenRequest       = winhttp.NewProc("WinHttpOpenRequest")
	pWinHttpSetTimeouts       = winhttp.NewProc("WinHttpSetTimeouts")
	pWinHttpAddRequestHeaders = winhttp.NewProc("WinHttpAddRequestHeaders")
	pWinHttpSendRequest       = winhttp.NewProc("WinHttpSendRequest")
	pWinHttpReceiveResponse   = winhttp.NewProc("WinHttpReceiveResponse")
	pWinHttpQueryHeaders      = winhttp.NewProc("WinHttpQueryHeaders")
	pWinHttpReadData          = winhttp.NewProc("WinHttpReadData")
	pWinHttpCloseHandle       = winhttp.NewProc("WinHttpCloseHandle")
	pShellExecute             = shell32.NewProc("ShellExecuteW")
	updateFirstDelay          = 30 * time.Second
	updateInterval            = 24 * time.Hour
)

const (
	winhttpAutoProxy    = 4 // WINHTTP_ACCESS_TYPE_AUTOMATIC_PROXY (ab Windows 8.1)
	winhttpDefaultProxy = 0
	winhttpFlagSecure   = 0x00800000
	whQueryStatus       = 19 | 0x20000000 // STATUS_CODE | FLAG_NUMBER
	whAddHeader         = 0x20000000
)

// httpGet holt eine https-URL (Host + Pfad) und liefert den Body, hoechstens updateMaxBody Bytes.
func httpGet(host, path string) ([]byte, error) {
	agent := u16("Paste-as-Keys/" + appVersion)
	s, _, _ := pWinHttpOpen.Call(agent, winhttpAutoProxy, 0, 0, 0)
	if s == 0 {
		s, _, _ = pWinHttpOpen.Call(agent, winhttpDefaultProxy, 0, 0, 0)
	}
	if s == 0 {
		return nil, fmt.Errorf("WinHttpOpen")
	}
	defer pWinHttpCloseHandle.Call(s)
	pWinHttpSetTimeouts.Call(s, 5000, 5000, 10000, 10000)

	c, _, _ := pWinHttpConnect.Call(s, u16(host), 443, 0)
	if c == 0 {
		return nil, fmt.Errorf("WinHttpConnect")
	}
	defer pWinHttpCloseHandle.Call(c)
	r, _, _ := pWinHttpOpenRequest.Call(c, u16("GET"), u16(path), 0, 0, 0, winhttpFlagSecure)
	if r == 0 {
		return nil, fmt.Errorf("WinHttpOpenRequest")
	}
	defer pWinHttpCloseHandle.Call(r)
	hdr := "Accept: application/vnd.github+json\r\n"
	pWinHttpAddRequestHeaders.Call(r, u16(hdr), uintptr(len(hdr)), whAddHeader)

	if ok, _, _ := pWinHttpSendRequest.Call(r, 0, 0, 0, 0, 0, 0); ok == 0 {
		return nil, fmt.Errorf("WinHttpSendRequest")
	}
	if ok, _, _ := pWinHttpReceiveResponse.Call(r, 0); ok == 0 {
		return nil, fmt.Errorf("WinHttpReceiveResponse")
	}
	var status, sz uint32 = 0, 4
	pWinHttpQueryHeaders.Call(r, whQueryStatus, 0, uintptr(unsafe.Pointer(&status)), uintptr(unsafe.Pointer(&sz)), 0)
	if status != 200 {
		return nil, fmt.Errorf("HTTP %d", status)
	}
	var body []byte
	buf := make([]byte, 16384)
	for {
		var n uint32
		ok, _, _ := pWinHttpReadData.Call(r, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n)))
		if ok == 0 {
			return nil, fmt.Errorf("WinHttpReadData")
		}
		if n == 0 {
			return body, nil
		}
		body = append(body, buf[:n]...)
		if len(body) > updateMaxBody {
			return nil, fmt.Errorf("Antwort zu gross")
		}
	}
}

var (
	updMu       sync.Mutex
	updLatest   releaseInfo // neuestes Release, wenn neuer als appVersion
	updFound    bool
	updNotified string // Version, ueber die schon per Tray informiert wurde
	updChecking bool
)

// updateCheck fragt die Releases ab. manual = vom Menue ausgeloest: meldet immer das Ergebnis.
func updateCheck(manual bool) {
	updMu.Lock()
	if updChecking {
		updMu.Unlock()
		return
	}
	updChecking = true
	updMu.Unlock()
	defer func() {
		recover() // nie wegen einer Update-Pruefung abstuerzen
		updMu.Lock()
		updChecking = false
		updMu.Unlock()
	}()

	say := func(msg string) { // automatische Pruefung respektiert notify=0, manuelle meldet immer
		if manual || cfg.notify {
			trayInfo(msg)
		}
	}
	data, err := httpGet(updateHost, updatePath)
	var rel releaseInfo
	ok := false
	if err == nil {
		rel, ok = newestRelease(data)
	}
	switch {
	case err != nil || !ok:
		if manual {
			say(tr(mUpdFail))
		}
	case isNewer(rel.version, appVersion):
		updMu.Lock()
		updLatest, updFound = rel, true
		again := updNotified == rel.version
		updNotified = rel.version
		updMu.Unlock()
		if manual || !again {
			say(fmt.Sprintf(tr(mUpdNew), rel.version))
		}
	default:
		if manual {
			say(fmt.Sprintf(tr(mUpdCurrent), appVersion))
		}
	}
}

// updateLoop: erste Pruefung kurz nach dem Start, danach einmal pro Tag. Nur bei updatecheck=1.
func updateLoop() {
	if !cfg.updateCheck {
		return
	}
	time.Sleep(updateFirstDelay)
	for {
		updateCheck(false)
		time.Sleep(updateInterval)
	}
}

// updateMenuItem liefert Text und Id des Menuepunkts; bei gefundenem Update Download-Text.
func updateMenuItem() (string, bool) {
	updMu.Lock()
	defer updMu.Unlock()
	if updFound {
		return fmt.Sprintf(tr(mMenuUpdNew), updLatest.version), true
	}
	return tr(mMenuUpdCheck), false
}

// updateMenuAction: Klick auf den Menuepunkt - Download-Seite oeffnen oder jetzt pruefen.
func updateMenuAction() {
	updMu.Lock()
	found, url := updFound, updLatest.url
	updMu.Unlock()
	if found && url != "" {
		pShellExecute.Call(0, u16("open"), u16(url), 0, 0, 1)
		return
	}
	go updateCheck(true)
}
