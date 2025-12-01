# プログラミングコンテスト

## 作品要項
Docker composeを用いて作成してください。  
言語やフレームワークは自由です。
```
docker compose up --build

# または

docker compose -f docker-compose.prod.yml up --build
```
で立ち上げ、 localhost:3000 でアクセスできるようにしてください。  

以下にデフォルトの Docker 環境をいくつか用意しています。  
もちろんご自身で1から作成いただいても構いません。  


## フォルダ構成（PHP以外）
```
project/
│
├── frontend/
│   ├── Dockerfile
│   └── Dockerfile.dev
│
├── backend/
│   ├── Dockerfile
│   └── Dockerfile.dev
│
├── .env
├── docker-compose.prod.yml
└── docker-compose.yml  
```

## フォルダ構成（PHP）
```
project/
│
├── public/
│
├── .env
├── docker-compose.prod.yml
└── docker-compose.yml  
```

## 仕様
コードをダウンロードし、_frontend と _backend から使う言語を選び project フォルダの frontend/, backend/ の中にソースコードをコピーしてください。  
Dockerfile などが frontend/, backend/ の直下にくる形です。  
使いたい言語やフレームワークがない場合などはご自身で Dockerfile を作成いただくかお問合せください。  

開発環境は
```
docker compose up --build
```
を、本番環境は
```
docker compose -f docker-compose.prod.yml up --build
```
を project/ ディレクトリで実行することでそれぞれ立ち上がります。  
フロントエンドは localhost:3000 で、バックエンドは localhost:8080 でアクセスできます。  
PHPの場合は localhost:3000 でアクセスできます。  

docker-compose.yml, docker-compose.prod.yml の db サービスの volume の部分のコメントアウトを外すと、データベースを永続させられるようになります。必要であればコメントアウトを外してください。
