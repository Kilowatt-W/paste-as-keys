package main

// Zweisprachige Oberflaeche (Deutsch/Englisch). Alle sichtbaren Texte stehen hier;
// der UI-Code holt sie ueber tr(id). Sprache: language=auto|de|en in der ini,
// auto = Windows-Anzeigesprache (Deutsch -> de, alles andere -> en).
// Plattformunabhaengig; TestTexts prueft Vollstaendigkeit und gleiche Platzhalter.

import "strings"

type msgID int

const (
	langDE = 0
	langEN = 1
)

var uiLang = langDE

func tr(id msgID) string { return texts[id][uiLang] }

// pickLang waehlt die Sprache aus der ini-Einstellung und der primaeren Windows-Sprach-ID
// (LANGID & 0x3FF; 0x07 = Deutsch).
func pickLang(setting string, sysPrimary uint16) int {
	switch strings.ToLower(strings.TrimSpace(setting)) {
	case "de", "deutsch", "german":
		return langDE
	case "en", "englisch", "english":
		return langEN
	}
	if sysPrimary == 0x07 {
		return langDE
	}
	return langEN
}

const (
	// Fenster
	mLabel msgID = iota
	mGrpLayout
	mGrpCharset
	mLayDE
	mLayUS
	mUTF8
	mISO
	mTrim
	mReload
	mSend
	mStrip
	mQuit
	// Statuszeile
	mClipEmpty
	mLoaded
	mNoMarkup
	mStripped
	mSaveFail
	mTarget
	mBusy
	mNothingStatus
	// Titel/Tooltip/Benachrichtigung waehrend des Tippens
	mNothing
	mWaiting
	mAborted
	mTimeout
	mFocusLost
	mTyping
	mTypingPct
	mWhyTray
	mWhyEsc
	mWhyKey
	mAbortedAt
	mDoneFallback
	mDone
	mHintAny
	mHintEsc
	mTipIdle
	// Tray-Menue
	mMenuShow
	mMenuType
	mMenuAbort
	mMenuUpdCheck
	mMenuUpdNew
	// Update-Pruefung
	mUpdNew
	mUpdCurrent
	mUpdFail
	// Fehler
	mErrWindow
	mErrHook

	msgCount
)

var texts = [msgCount][2]string{
	mLabel:      {"Zwischenablage als Klartext – vor dem Tippen editierbar:", "Clipboard as plain text – editable before typing:"},
	mGrpLayout:  {"Tastaturlayout im Gast", "Keyboard layout in the guest"},
	mGrpCharset: {"Zeichensatz", "Character set"},
	mLayDE:      {"Deutsch (QWERTZ)", "German (QWERTZ)"},
	mLayUS:      {"Englisch (US, QWERTY)", "English (US, QWERTY)"},
	mUTF8:       {"UTF-8 (Text unverändert)", "UTF-8 (text unchanged)"},
	mISO:        {"ISO-8859-1 (Sonderzeichen ersetzen)", "ISO-8859-1 (replace special characters)"},
	mTrim:       {"Abschließende Zeilenumbrüche entfernen (kein Enter am Ende)", "Remove trailing line breaks (no Enter at the end)"},
	mReload:     {"Zwischenablage neu laden", "Reload clipboard"},
	mSend:       {"Tippen  (Strg+Enter)", "Type  (Ctrl+Enter)"},
	mStrip:      {"Markdown/HTML entfernen", "Strip Markdown/HTML"},
	mQuit:       {"Beenden", "Exit"},

	mClipEmpty:     {"Die Zwischenablage enthält keinen Text.", "The clipboard contains no text."},
	mLoaded:        {"Geladen: %d Zeichen, %d Zeilen – als Klartext, Formatierung entfernt.", "Loaded: %d characters, %d lines – as plain text, formatting removed."},
	mNoMarkup:      {"Kein Markdown/HTML gefunden – Text unverändert.", "No Markdown/HTML found – text unchanged."},
	mStripped:      {"%s entfernt: %d Zeichen, %d Zeilen. Original: „Zwischenablage neu laden“.", "%s removed: %d characters, %d lines. Original: \"Reload clipboard\"."},
	mSaveFail:      {"Auswahl konnte nicht gespeichert werden: %s", "Could not save selection: %s"},
	mTarget:        {" – Ziel: %s", " – target: %s"},
	mBusy:          {"Es wird gerade getippt – bitte warten.", "Typing in progress – please wait."},
	mNothingStatus: {"Nichts zu tippen (Text leer).", "Nothing to type (text is empty)."},

	mNothing:      {"nichts zu tippen", "nothing to type"},
	mWaiting:      {"wartet auf Ziel-Fenster (Esc = Abbruch)", "waiting for target window (Esc = cancel)"},
	mAborted:      {"abgebrochen", "cancelled"},
	mTimeout:      {"Zeitüberschreitung: kein Ziel-Fenster", "Timeout: no target window"},
	mFocusLost:    {"Fokus verloren, nichts getippt", "Focus lost, nothing typed"},
	mTyping:       {"tippt … %s", "typing … %s"},
	mTypingPct:    {"tippt %d %% %s", "typing %d %% %s"},
	mWhyTray:      {"Tray-Menü", "tray menu"},
	mWhyEsc:       {"Esc", "Esc"},
	mWhyKey:       {"Tastendruck erkannt", "key press detected"},
	mAbortedAt:    {"abgebrochen bei %d %% (%s)", "cancelled at %d %% (%s)"},
	mDoneFallback: {"fertig (%d Zeichen nicht im Layout, Unicode-Fallback)", "done (%d characters not in layout, Unicode fallback)"},
	mDone:         {"fertig (%d Zeichen)", "done (%d characters)"},
	mHintAny:      {"(jede Taste = Abbruch)", "(any key = cancel)"},
	mHintEsc:      {"(Esc = Abbruch)", "(Esc = cancel)"},
	mTipIdle:      {"%s %s – Hotkey: %s", "%s %s – hotkey: %s"},

	mMenuShow:  {"Fenster zeigen", "Show window"},
	mMenuType:  {"Zwischenablage tippen (Ziel-Fenster anklicken)", "Type clipboard (then click target window)"},
	mMenuAbort: {"Tippen abbrechen", "Cancel typing"},

	mMenuUpdCheck: {"Nach Updates suchen", "Check for updates"},
	mMenuUpdNew:   {"Update %s verfügbar – Download öffnen", "Update %s available – open download"},
	mUpdNew:       {"Neue Version %s verfügbar. Tray-Menü: „Download öffnen“.", "New version %s available. Tray menu: \"open download\"."},
	mUpdCurrent:   {"Version %s ist aktuell.", "Version %s is up to date."},
	mUpdFail:      {"Update-Prüfung fehlgeschlagen (kein Internet oder GitHub nicht erreichbar).", "Update check failed (no internet or GitHub unreachable)."},

	mErrWindow: {"Fenster konnte nicht erstellt werden.", "Could not create the window."},
	mErrHook:   {"Tastatur-Hook konnte nicht installiert werden – der Hotkey funktioniert nicht.", "Could not install the keyboard hook – the hotkey will not work."},
}
