#!/bin/bash

# Start X virtual framebuffer (headless X server for Wine)
Xvfb :1 -screen 0 1024x768x16 &
sleep 2

# Start MetaTrader5 terminal in background using Wine (headless)
wine "C:\\Program Files\\ST Global Markets MetaTrader 5 Terminal - Copy\\terminal64.exe" &

sleep 10

# Run Uvicorn app (or replace with gunicorn for prod)
uvicorn main:app --host 0.0.0.0 --port 8000 --reload