@echo off
REM Release-Paket: baut per build.cmd und erzeugt dist\paste-as-keys-<Version>.zip
REM (exe, ini, LIESMICH.txt, README.txt, LICENSE) plus SHA256-Pruefsumme. Version kommt aus winres\winres.json.
REM Benoetigt Windows 10/11 (tar.exe und certutil sind dort Bordmittel).
setlocal
cd /d "%~dp0"

REM voller Pfad: bei NoDefaultCurrentDirectoryInExePath=1 sucht cmd nicht im aktuellen Ordner
call "%~dp0build.cmd" || exit /b 1

set VER=
for /f "tokens=2 delims=:, " %%v in ('findstr /c:"\"ProductVersion\"" winres\winres.json') do set VER=%%~v
if "%VER%"=="" (
    echo FEHLER: Version nicht in winres\winres.json gefunden
    exit /b 1
)

set NAME=paste-as-keys-%VER%
set STAGE=dist\stage\%NAME%
if exist dist\stage rmdir /s /q dist\stage
mkdir "%STAGE%" || exit /b 1
copy /y paste-as-keys.exe "%STAGE%\" >nul || exit /b 1
copy /y paste-as-keys.ini "%STAGE%\" >nul || exit /b 1
copy /y LIESMICH.txt      "%STAGE%\" >nul || exit /b 1
copy /y README.txt        "%STAGE%\" >nul || exit /b 1
copy /y LICENSE           "%STAGE%\" >nul || exit /b 1

if exist "dist\%NAME%.zip" del /q "dist\%NAME%.zip"
tar -a -c -f "dist\%NAME%.zip" -C dist\stage "%NAME%" || exit /b 1
rmdir /s /q dist\stage

REM Pruefsumme im ueblichen Format "<hash> *<datei>" (zweite Zeile der certutil-Ausgabe)
for /f "skip=1 delims=" %%h in ('certutil -hashfile "dist\%NAME%.zip" SHA256 ^| findstr /v /c:"CertUtil"') do (
    > "dist\%NAME%.zip.sha256" echo %%h *%NAME%.zip
    goto :hashed
)
:hashed

echo OK: dist\%NAME%.zip
type "dist\%NAME%.zip.sha256"
