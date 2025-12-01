FROM python:3.11-slim AS builder
WORKDIR /app

RUN apt-get update && \
    apt-get install -y \
        build-essential \
        default-libmysqlclient-dev \
        pkg-config \
        libssl-dev \
        libffi-dev && \
    rm -rf /var/lib/apt/lists/*

COPY backend/requirements.txt ./

RUN pip install --no-cache-dir -r requirements.txt

COPY backend/ .


FROM python:3.11-slim
WORKDIR /app

COPY --from=builder /usr/local/lib/python3.11/site-packages /usr/local/lib/python3.11/site-packages
COPY --from=builder /usr/local/bin/ /usr/local/bin/

COPY backend/ .

RUN apt-get update -qq && \
    apt-get install -y libmariadb3 libssl3 && \
    rm -rf /var/lib/apt/lists/*

EXPOSE 8080

CMD ["gunicorn", "main:app", "--workers", "4", "--bind", "0.0.0.0:8080", "--worker-class", "uvicorn.workers.UvicornWorker"]
