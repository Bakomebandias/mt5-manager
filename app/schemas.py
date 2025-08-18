from pydantic import BaseModel
from typing import Optional, List

class MT5Account(BaseModel):
    login: int
    password: str
    server: str
    account_type: str
    strategy_id: Optional[str] = None

    model_config = {
        "from_attributes": True
    }

class MT5AccountOut(MT5Account):
    id: int

    model_config = {
        "from_attributes": True
    }

class LoginResponse(BaseModel):
    token: str
    account_id: int
    account_type: str
    status: str

    model_config = {
        "from_attributes": True
    }

class TradeSchema(BaseModel):
    trade_id: Optional[str]
    strategy_id: str
    symbol: str
    type: str
    volume: float
    price: float
    provider_login: Optional[int]

    model_config = {
        "from_attributes": True
    }

class TradeCreate(BaseModel):
    strategy_id: str
    symbol: str
    type: str
    volume: float
    price: float

class TradeListOut(BaseModel):
    trades: List[TradeSchema]
