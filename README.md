# gRPC Lambda Boilerplate

AWS Lambda上でgRPC-Gatewayを使用してREST APIを提供する最小限のBoilerplateです。

## セットアップ

```bash
# 依存関係のインストール
go mod download

# Protocol Buffersコードの生成
make protoc

# Lambda用バイナリのビルド
GOOS=linux GOARCH=amd64 go build -o bootstrap go/cmd/lambda/api/default/main.go
```

## プロジェクト構造

```
grpc-lambda-boilerplate/
├── proto/example.proto          # API定義
├── go/
│   ├── cmd/lambda/api/default/main.go  # Lambda関数
│   ├── service/example/service.go      # 実装
│   └── utility/interceptor/interceptor.go  # ミドルウェア
└── Makefile                    # protoc生成用
```

## 使用方法

1. `proto/example.proto`を編集してAPIを定義
2. `make protoc`でコードを生成
3. `go/service/example/service.go`に実装を追加
4. ビルドしてデプロイ

## APIエンドポイント

- `GET /example/{id}` - データ取得
- `POST /example` - データ作成
