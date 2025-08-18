import uuid
import logging
from sqlalchemy.future import select
from sqlalchemy.ext.asyncio import AsyncSession
from . import models, schemas

logger = logging.getLogger("enigma")

async def create_account(db: AsyncSession, account: schemas.MT5Account):
    result = await db.execute(select(models.Account).where(models.Account.login == account.login))
    existing = result.scalar_one_or_none()
    if existing:
        logger.info(f"Account {account.login} already exists in DB")
        return existing

    new_acc = models.Account(
        login=account.login,
        password=account.password,
        server=account.server,
        account_type=account.account_type,
        strategy_id=account.strategy_id
    )
    db.add(new_acc)
    await db.commit()
    await db.refresh(new_acc)
    logger.info(f"New account created in DB: {new_acc.login} ({new_acc.account_type})")
    return new_acc

async def create_token(db: AsyncSession, account_id: int):
    token = str(uuid.uuid4())
    db_token = models.Token(token=token, account_id=account_id)
    db.add(db_token)
    await db.commit()
    await db.refresh(db_token)
    logger.info(f"Token generated for account_id {account_id}")
    return db_token

async def get_account_by_token(db: AsyncSession, token: str):
    result = await db.execute(select(models.Token).where(models.Token.token == token))
    token_obj = result.scalar_one_or_none()
    if not token_obj:
        logger.warning(f"Token not found: {token}")
        return None
    result = await db.execute(select(models.Account).where(models.Account.id == token_obj.account_id))
    acc = result.scalar_one_or_none()
    logger.info(f"Token {token[:8]}... mapped to account {acc.login if acc else 'N/A'}")
    return acc

async def create_trade(db: AsyncSession, trade: schemas.TradeSchema, provider_login: int):
    new_trade = models.Trade(
        trade_id=str(uuid.uuid4()),
        strategy_id=trade.strategy_id,
        symbol=trade.symbol,
        type=trade.type,
        volume=trade.volume,
        price=trade.price,
        provider_login=provider_login
    )
    db.add(new_trade)
    await db.commit()
    await db.refresh(new_trade)
    logger.info(f"Trade saved to DB: {new_trade.trade_id} ({new_trade.symbol}) by {provider_login}")
    return new_trade

async def get_trades(db: AsyncSession):
    result = await db.execute(select(models.Trade))
    trades = result.scalars().all()
    logger.info(f"Retrieved {len(trades)} trades from DB")
    return trades
