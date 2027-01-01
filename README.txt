Paste-as-Keys
=============
Copyright (c) 2026 kw-world.net – version: tray menu (right-click) or the exe's file properties. MIT License (LICENSE).
Deutsche Version: LIESMICH.txt

Types the clipboard text as real keystrokes into VMware and VNC consoles –
for consoles without clipboard sharing (no VMware Tools, VNC without clipboard, BIOS, boot loader,
installer, vSphere web console in the browser). It only types while the target window has focus.

Installation
------------
Unzip the folder anywhere and start paste-as-keys.exe. No installation, no admin rights.
paste-as-keys.ini must be next to the exe (optional, contains the startup defaults).
Autostart: put a shortcut to the exe into  shell:startup.

Usage
-----
1. Copy some text.
2. In the console (VMware, VNC viewer or browser console) press Alt+F12.
   The Paste-as-Keys window opens with the text, and exactly this console is now the target.
3. Edit the text if needed. Below, choose:
   - Keyboard layout in the guest: German or English (US) – what matters is the layout INSIDE the VM.
   - Character set: UTF-8 (unchanged) or ISO-8859-1 (typographic quotes, dashes, € etc.
     are replaced by plain characters).
   - "Strip Markdown/HTML": turns text from AI chats, wikis or HTML source into plain text.
     Code blocks stay unchanged. "Reload clipboard" restores the original.
4. "Type" (or Ctrl+Enter). The window disappears, the console gets the focus, typing starts.
   If not right away: click into the console (it waits up to 60 seconds).
5. Cancel: ANY key while typing cancels (that key does not reach the console).

The selection (layout, character set, line breaks) is remembered
in %APPDATA%\Paste-as-Keys\state.ini.

Tray icon (next to the clock, possibly under ^)
-----------------------------------------------
- Tooltip: current status (waiting / typing 42 % / done / cancelled).
- Left-click: show window.
- Right-click: menu with version and copyright, type clipboard, cancel typing, exit.
- X and Esc in the window only hide it to the tray. Exit via the button or the tray menu.

Settings (paste-as-keys.ini)
----------------------------
language=auto       User interface language: auto (like Windows), de, en
hotkey=alt+f12      Key combination (e.g. pause, ctrl+shift+f12, scrolllock)
layout=de           Default keyboard layout in the guest (de/us)
delay=12            Pause between keys in ms – increase if characters go missing (e.g. 30)
abortonkey=1        Any key cancels typing (0 = Esc only)
notify=1            Windows notification at the end
remember=1          Remember the window selection
updatecheck=1       Daily check on GitHub for a new version (0 = off)
match=...           Permanently allow more target windows (process name or part of the title)
Details are in the comments of the ini file.

Troubleshooting
---------------
- Nothing arrives: press the hotkey INSIDE the console so it becomes the target.
- Single characters missing or wrong: increase delay; check the layout in the window
  (must match the layout inside the VM, not your own PC).
- y and z swapped, special characters wrong: switch the layout to German or English.
- Antivirus complains: the tool is not signed and uses a global keyboard hook (for the hotkey).
  That is normal for such tools; request an exception if needed.
- Window cannot be found: click the tray icon or start the exe once more.
