# go-apigateway-lambda

Go Lambda を API Gateway HTTP API 経由でデプロイするためのサンプルです。

## File Structure

```text
.
├── .gitignore
├── README.md
├── build.sh
├── go.mod
├── go.sum
├── api
│   ├── book
│   │   └── main.go
│   └── user
│       └── main.go
├── internal
│   ├── handler
│   │   ├── book_create_handler.go
│   │   ├── book_get_handler.go
│   │   ├── book_handler.go
│   │   ├── book_handler_test.go
│   │   ├── book_list_handler.go
│   │   ├── http_response.go
│   │   ├── user_create_handler.go
│   │   ├── user_get_handler.go
│   │   ├── user_handler.go
│   │   ├── user_handler_test.go
│   │   └── user_list_handler.go
│   ├── repository
│   │   └── catalog_repository.go
│   ├── router
│   │   ├── book_router.go
│   │   └── user_router.go
│   └── service
│       ├── book_service.go
│       └── user_service.go
└── terraform
    ├── apigateway.tf
    ├── artifacts
    │   ├── book.zip
    │   └── user.zip
    ├── iam.tf
    ├── lambda.tf
    ├── main.tf
    ├── outputs.tf
    └── variables.tf
```

## Commands

ローカルでテストを実行します。

```bash
go test ./...
```

個別にビルド確認

```bash
go build ./api/book
go build ./api/user
```

Lambda 配布用 ZIP を作成

```bash
./build.sh
```

作成された ZIP を確認

```bash
ls terraform/artifacts
```

Terraform の初期化と確認を

```bash
cd terraform
terraform init
terraform validate
terraform plan
```


デプロイします。

```bash
cd terraform
terraform apply
```

デプロイ済み API を確認

```bash
cd terraform
API_URL="$(terraform output -raw api_url)"

curl "$API_URL/user"
curl "$API_URL/user/1"
curl -X POST "$API_URL/user"

curl "$API_URL/book"
curl "$API_URL/book/1"
curl -X POST "$API_URL/book"
```

API の URL を確認

```bash
cd terraform
terraform output -raw api_url
```
