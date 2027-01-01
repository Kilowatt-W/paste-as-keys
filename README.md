# Paste-as-Keys

*Deutsche Fassung: [README.de.md](README.de.md)*

Small Windows tool that **types the clipboard as real keystrokes (scan codes)** into VMware and VNC
consoles – for consoles without clipboard sharing: missing VMware Tools, VNC without a clipboard channel,
BIOS, boot loaders, installers, or the vSphere web console in a browser. It only types while the
target window has the focus.

**Download:** [latest release](https://github.com/Kilowatt-W/paste-as-keys/releases/latest) – unzip, start `paste-as-keys.exe`.

- Single `.exe`, pure Go, no dependencies, no installation, no admin rights
- User interface in German and English (follows the Windows display language, or `language=de|en`)

## Usage
1. Start `paste-as-keys.exe` – it runs in the background with a tray icon.
2. Copy text, then press the **hotkey** inside the console (no ini: Scroll Lock; shipped ini: **Alt+F12**).
   The window opens with the clipboard as plain text, and exactly that console window becomes the target –
   this also works for browser consoles (vSphere Web Console, noVNC).
3. Edit the text if needed and choose the **keyboard layout of the guest** (German/US) and the
   **character set** (UTF-8 / ISO-8859-1). **Strip Markdown/HTML** turns Markdown (e.g. from AI chats)
   or HTML source into plain text; code blocks stay untouched. **Reload clipboard** restores the original.
4. **Type** (or Ctrl+Enter) – the window is minimized, the console gets the focus, typing starts.
   **Any key** (including Esc) cancels and is swallowed so nothing gets mixed in (`abortonkey=0`: Esc only).
5. **Tray icon:** the tooltip shows the status (waiting / typing xx % / done), left-click opens the window,
   right-click opens the menu (version, type clipboard, cancel typing, exit). X and Esc hide the window to the tray.

Configuration: `paste-as-keys.ini` next to the exe (commented template included, German/English).
The window selection (layout, character set, line breaks) is remembered in
`%APPDATA%\Paste-as-Keys\state.ini` (disable with `remember=0`).

Update check: once a day (and shortly after start) the tool asks GitHub (`api.github.com`, releases of
`Kilowatt-W/kw-releases`) for a newer version and shows a tray notice plus a menu item "open download".
It is the only network access; nothing is sent besides the request. Disable with `updatecheck=0`
(the menu item "Check for updates" still works on demand).

End-user guides shipped in the release ZIP: `README.txt` (English), `LIESMICH.txt` (German).

## Build
Requires Go (≥ 1.22) on Windows.

- `build.cmd` – generates the Windows resources (`go-winres`), runs `go vet` and the tests, builds `paste-as-keys.exe`
- `release.cmd` – runs `build.cmd` and creates `dist\paste-as-keys-<version>.zip` (exe, ini, README.txt, LICENSE,
  LIESMICH.txt) plus a SHA256 checksum

The version lives in `version.go` and `winres/winres.json`; a test fails if they differ.
Design notes and background (German): `CLAUDE.md`.

---
Copyright (c) 2026 kw-world.net – licensed under the [MIT License](LICENSE).
