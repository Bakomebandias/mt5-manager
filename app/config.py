"""Configuration management for MT5 Manager."""
import os
from pathlib import Path
from dotenv import load_dotenv

load_dotenv()

class Config:
    MT5_PATH = os.getenv("MT5_PATH", "/usr/bin/mt5")
    VNC_HOST = os.getenv("VNC_HOST", "localhost")
    VNC_PORT = int(os.getenv("VNC_PORT", "5900"))
    API_HOST = os.getenv("API_HOST", "0.0.0.0")
    API_PORT = int(os.getenv("API_PORT", "8000"))
    LOG_LEVEL = os.getenv("LOG_LEVEL", "INFO")
    SESSION_DB = os.getenv("SESSION_DB", "sessions.db")
