from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import MetaTrader5 as mt5
from typing import Dict
import uuid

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

connected_accounts: Dict[str, MT5Account] = {}
account_tokens: Dict[str, str] = {}

@app.get("/ping")
def ping():
    return {"status": "ok"}

@app.post("/mt5/login", response_model=LoginResponse)
def mt5_login(account: MT5Account):
    if not mt5.initialize():
        raise HTTPException(status_code=500, detail="MT5 initialization failed")
    authorized = mt5.login(account.login, account.password, account.server)
    if not authorized:
        mt5.shutdown()
        raise HTTPException(status_code=401, detail="Login failed")
    token = str(uuid.uuid4())
    account_tokens[token] = str(account.login)
    connected_accounts[str(account.login)] = account

    # --- Printing MetaTrader5 login info in required format ---
    print("\nMetaTrader5 package author:  MetaQuotes Software Corp.")
    print(f"MetaTrader5 package version:  {mt5.version()}")
    print(mt5.version())
    print()
    print(f"connected to account #{account.login}\n")
    account_info = mt5.account_info()
    if account_info:
        print(f"AccountInfo(login={account_info.login}, trade_mode={account_info.trade_mode}, leverage={account_info.leverage}, limit_orders={account_info.limit_orders}, margin_so_mode={account_info.margin_so_mode}, ...)")
        print("account properties:")
        for field in account_info._asdict():
            print(f"   {field}={getattr(account_info, field)}")
        print()
    else:
        print("Could not retrieve account info.")

    return LoginResponse(
        token=token,
        account_id=account.login,
        account_type=account.account_type,
        status="connected"
    )

@app.post("/mt5/logout/{token}")
def mt5_logout(token: str):
    if token not in account_tokens:
        raise HTTPException(status_code=404, detail="Token not found")
    account_id = account_tokens[token]
    mt5.shutdown()
    del account_tokens[token]
    if account_id in connected_accounts:
        del connected_accounts[account_id]
    return {"detail": "Logged out successfully"}

@app.get("/mt5/account_info/{token}")
def get_account_info(token: str):
    if token not in account_tokens:
        raise HTTPException(status_code=401, detail="Invalid token")
    account_info = mt5.account_info()
    if account_info is None:
        raise HTTPException(status_code=500, detail="Failed to get account info")
    account_id = account_tokens[token]
    account_type = connected_accounts[account_id].account_type if account_id in connected_accounts else None
    return {
        "login": account_info.login,
        "balance": account_info.balance,
        "equity": account_info.equity,
        "margin": account_info.margin,
        "free_margin": account_info.margin_free,
        "account_type": account_type
    }

@app.get("/mt5/positions/{token}")
def get_positions(token: str):
    if token not in account_tokens:
        raise HTTPException(status_code=401, detail="Invalid token")
    positions = mt5.positions_get()
    if positions is None:
        return {"positions": []}
    return {"positions": [dict(pos._asdict()) for pos in positions]}

@app.get("/mt5/orders/{token}")
def get_orders(token: str):
    if token not in account_tokens:
        raise HTTPException(status_code=401, detail="Invalid token")
    orders = mt5.orders_get()
    if orders is None:
        return {"orders": []}
    return {"orders": [dict(order._asdict()) for order in orders]}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
