#!/bin/bash
# Start headless X server (for Wine GUI stuff, even if not visible)
Xvfb :1 -screen 0 1024x768x16 &
sleep 4
wine "C:\\Program Files\\MetaTrader 5\\terminal64.exe" &
sleep 10
wine /wineprefix/drive_c/WinPython/python-3.11.8.amd64/Scripts/uvicorn.exe main:app --host 0.0.0.0 --port 8000 --reload
