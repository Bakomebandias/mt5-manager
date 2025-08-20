from fastapi import FastAPI, HTTPException, Response
from pydantic import BaseModel
from typing import Dict
import uuid
import subprocess
import time
import os
import requests

app = FastAPI()

class MT5Account(BaseModel):
    login: int
    password: str
    server: str
    account_type: str

class LoginResponse(BaseModel):
    token: str
    account_id: int
    account_type: str
    status: str
    vnc_url: str

connected_accounts: Dict[str, MT5Account] = {}
account_tokens: Dict[str, str] = {}

def start_mt5_gui():
    try:
        os.environ['DISPLAY'] = ':1'
        mt5_path = "/home/shubham/.var/app/com.usebottles.bottles/data/bottles/bottles/Mt5/drive_c/Program Files/ST Global Markets MetaTrader 5 Terminal/terminal64.exe"
        
        subprocess.Popen([
            'wine', mt5_path
        ], env=os.environ.copy())
        time.sleep(3)
        return True
    except Exception as e:
        print(f"Failed to start MT5 GUI: {e}")
        return False

@app.get("/ping")
def ping():
    return {"status": "ok", "message": "MT5 VNC Server is running"}

@app.get("/vnc")
def get_vnc_info():
    return {
        "vnc_host": "localhost",
        "vnc_port": 5900,
        "web_vnc": "http://localhost:2331",
        "status": "running"
    }

@app.post("/mt5/start-gui")
def start_mt5():
    success = start_mt5_gui()
    if success:
        return {"status": "success", "message": "MT5 GUI started", "vnc_url": "vnc://localhost:5900"}
    else:
        raise HTTPException(status_code=500, detail="Failed to start MT5 GUI")

@app.post("/mt5/login", response_model=LoginResponse)
def mt5_login(account: MT5Account):
    # Since we can't use MT5 Python library on Linux, we'll simulate the connection
    # In a real setup, you'd communicate with MT5 through other means (files, DLL, etc.)
    
    # Start MT5 GUI first
    gui_started = start_mt5_gui()
    if not gui_started:
        raise HTTPException(status_code=500, detail="Failed to start MT5 GUI")
    
    # Generate token for session management
    token = str(uuid.uuid4())
    account_tokens[token] = str(account.login)
    connected_accounts[str(account.login)] = account

    print(f"\nMT5 GUI Connection Request")
    print(f"Account: {account.login}")
    print(f"Server: {account.server}")
    print(f"Type: {account.account_type}")
    print(f"Token: {token}")
    print(f"VNC Access: vnc://localhost:5900")
    print()

    return LoginResponse(
        token=token,
        account_id=account.login,
        account_type=account.account_type,
        status="gui_started",
        vnc_url="vnc://localhost:5900"
    )

@app.post("/mt5/logout/{token}")
def mt5_logout(token: str):
    if token not in account_tokens:
        raise HTTPException(status_code=404, detail="Token not found")
    
    account_id = account_tokens[token]
    del account_tokens[token]
    if account_id in connected_accounts:
        del connected_accounts[account_id]
    
    return {"detail": "Session ended - use VNC to manually close MT5"}

@app.get("/mt5/status/{token}")
def get_status(token: str):
    if token not in account_tokens:
        raise HTTPException(status_code=401, detail="Invalid token")
    
    account_id = account_tokens[token]
    account = connected_accounts.get(account_id)
    
    return {
        "token": token,
        "account_id": account_id,
        "account_type": account.account_type if account else "unknown",
        "status": "gui_running",
        "vnc_url": "vnc://localhost:5900",
        "web_vnc": "http://localhost:2331",
        "message": "Use VNC to interact with MT5 directly"
    }

@app.get("/mt5/sessions")
def get_active_sessions():
    return {
        "active_sessions": len(account_tokens),
        "sessions": [
            {
                "token": token,
                "account_id": account_id,
                "account_type": connected_accounts.get(account_id, {}).account_type if account_id in connected_accounts else "unknown"
            }
            for token, account_id in account_tokens.items()
        ]
    }

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
