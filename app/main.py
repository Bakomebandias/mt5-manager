from fastapi import FastAPI, HTTPException, Depends
from contextlib import asynccontextmanager
from sqlalchemy.orm import Session
from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker
from .models import AccountMt5, TokenMt5, TradeMt5 
from .database import Base
from pydantic import BaseModel
from typing import Optional, List
import uuid
import os

POSTGRES_USER = os.getenv("POSTGRES_USER", "postgres")
POSTGRES_PASSWORD = os.getenv("POSTGRES_PASSWORD", "yourpassword")
POSTGRES_DB = os.getenv("POSTGRES_DB", "mt5db")
POSTGRES_HOST = os.getenv("POSTGRES_HOST", "localhost")
POSTGRES_PORT = os.getenv("POSTGRES_PORT", "5432")
DATABASE_URL = f"postgresql://{POSTGRES_USER}:{POSTGRES_PASSWORD}@{POSTGRES_HOST}:{POSTGRES_PORT}/{POSTGRES_DB}"

engine = create_engine(DATABASE_URL)
SessionLocal = sessionmaker(autocommit=False, autoflush=False, bind=engine)

@asynccontextmanager
async def lifespan(app: FastAPI):
    Base.metadata.create_all(bind=engine)
    yield

app = FastAPI(lifespan=lifespan)

def get_db():
    db = SessionLocal()
    try:
        yield db
    finally:
        db.close()

class AccountCreate(BaseModel):
    login: int
    password: str
    server: str
    account_type: str
    strategy_id: Optional[str] = None

class AccountSchema(AccountCreate):
    id: int
    class Config:
        orm_mode = True

class LoginResponse(BaseModel):
    token: str
    account_id: int
    account_type: str
    status: str

class TradeCreate(BaseModel):
    strategy_id: str
    symbol: str
    type: str
    volume: float
    price: float

class TradeSchema(TradeCreate):
    trade_id: str
    provider_login: int
    class Config:
        orm_mode = True


@app.post("/accounts/login", response_model=LoginResponse)
def login_account(acc: AccountCreate, db: Session = Depends(get_db)):
    db_acc = db.query(AccountMt5).filter(AccountMt5.login == acc.login).first()
    if not db_acc:
        db_acc = AccountMt5(**acc.dict())
        db.add(db_acc)
        db.commit()
        db.refresh(db_acc)
    token = str(uuid.uuid4())
    db_token = TokenMt5(token=token, account_id=db_acc.id)
    db.add(db_token)
    db.commit()
    return LoginResponse(
        token=token,
        account_id=db_acc.id,
        account_type=db_acc.account_type,
        status="connected"
    )

@app.get("/accounts/{account_id}", response_model=AccountSchema)
def get_account(account_id: int, db: Session = Depends(get_db)):
    account = db.query(AccountMt5).filter(AccountMt5.id == account_id).first()
    if not account:
        raise HTTPException(status_code=404, detail="Account not found")
    return account

@app.post("/accounts/logout")
def logout(token: str, db: Session = Depends(get_db)):
    db_token = db.query(TokenMt5).filter(TokenMt5.token == token).first()
    if db_token:
        db.delete(db_token)
        db.commit()
        return {"detail": "Logged out successfully"}
    raise HTTPException(status_code=401, detail="Invalid token")

@app.post("/trades/", response_model=TradeSchema)
def create_trade(trade: TradeCreate, token: str, db: Session = Depends(get_db)):
    db_token = db.query(TokenMt5).filter(TokenMt5.token == token).first()
    if not db_token:
        raise HTTPException(status_code=401, detail="Invalid token")
    provider_account = db.query(AccountMt5).filter(AccountMt5.id == db_token.account_id).first()
    if not provider_account or provider_account.account_type != "provider":
        raise HTTPException(status_code=403, detail="Only providers can initiate trades")
    db_trade = TradeMt5(
        trade_id=str(uuid.uuid4()),
        strategy_id=trade.strategy_id,
        symbol=trade.symbol,
        type=trade.type,
        volume=trade.volume,
        price=trade.price,
        provider_login=provider_account.login
    )
    db.add(db_trade)
    db.commit()
    db.refresh(db_trade)
    copied_clients = [
        acc.login for acc in db.query(AccountMt5)
        .filter(AccountMt5.account_type == "client", AccountMt5.strategy_id == trade.strategy_id)
        .all()
    ]
    return db_trade

@app.get("/trades", response_model=List[TradeSchema])
def get_trades(db: Session = Depends(get_db)):
    trades = db.query(TradeMt5).all()
    return trades


