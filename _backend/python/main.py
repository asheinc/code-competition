from fastapi import FastAPI
from sqlalchemy import create_engine, text
import os

app = FastAPI()

DB_USER = os.getenv("MYSQL_USER", "user")
DB_PASSWORD = os.getenv("MYSQL_PASSWORD", "password")
DB_HOST = "db" 
DB_NAME = os.getenv("MYSQL_DATABASE", "mydatabase")
DB_URL = f"mysql+mysqldb://{DB_USER}:{DB_PASSWORD}@{DB_HOST}/{DB_NAME}"

try:
    engine = create_engine(DB_URL, pool_pre_ping=True)
    DB_STATUS = "Connected"
except Exception as e:
    DB_STATUS = f"Connection Failed: {e}"
    engine = None

@app.get("/")
def read_root():
    return {"message": "Python (FastAPI)", "port": 8080}

@app.get("/db-test")
def db_test():
    if not engine:
        return {"error": "Database not initialized", "status": DB_STATUS}

    try:
        with engine.connect() as connection:
            result = connection.execute(text("SELECT VERSION()"))
            db_version = result.scalar()
            return {"status": "success", "db_version": db_version}
    except Exception as e:
        return {"status": "error", "message": f"Query failed: {e}"}
