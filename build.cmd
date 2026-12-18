@echo off
REM Build von Paste-as-Keys unter Windows (Go >= 1.22 erforderlich)
cd /d "%~dp0"
where go-winres >nul 2>nul || go install github.com/tc-hib/go-winres@latest
go-winres make || exit /b 1
go vet ./... 
go test ./... || exit /b 1
go build -trimpath -ldflags "-H=windowsgui -s -w" -o paste-as-keys.exe . || exit /b 1
echo OK: paste-as-keys.exe
