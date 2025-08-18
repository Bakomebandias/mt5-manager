from sqlalchemy.orm import Mapped, mapped_column
from sqlalchemy import Integer, String, Float
from .database import Base

class AccountMt5(Base):
    __tablename__ = "accounts_mt5"
    id: Mapped[int] = mapped_column(Integer, primary_key=True, index=True)
    login: Mapped[int] = mapped_column(Integer, unique=True, index=True)
    password: Mapped[str] = mapped_column(String(128))
    server: Mapped[str] = mapped_column(String(128))
    account_type: Mapped[str] = mapped_column(String(50))
    strategy_id: Mapped[str] = mapped_column(String(128), nullable=True)

class TokenMt5(Base):
    __tablename__ = "tokens_mt5"
    id: Mapped[int] = mapped_column(Integer, primary_key=True, index=True)
    token: Mapped[str] = mapped_column(String(128), unique=True, index=True)
    account_id: Mapped[int] = mapped_column(Integer)

class TradeMt5(Base):
    __tablename__ = "trades_mt5"
    id: Mapped[int] = mapped_column(Integer, primary_key=True, index=True)
    trade_id: Mapped[str] = mapped_column(String(128), unique=True, index=True)
    strategy_id: Mapped[str] = mapped_column(String(128))
    symbol: Mapped[str] = mapped_column(String(20))
    type: Mapped[str] = mapped_column(String(10))
    volume: Mapped[float] = mapped_column(Float)
    price: Mapped[float] = mapped_column(Float)
    provider_login: Mapped[int] = mapped_column(Integer)
