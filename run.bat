@echo off
REM Advanced TODO TUI - Windows Quick Start

echo Building TODO TUI Application...
go build -o todo-tui.exe

if %ERRORLEVEL% EQU 0 (
    echo Build successful! Launching...
    timeout /t 1
    todo-tui.exe
) else (
    echo Build failed! Make sure Go is installed.
    pause
)
