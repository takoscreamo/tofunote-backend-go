# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

TOFU NOTE Backend - A Go/Gin REST API for a mental health tracking application. Users record daily diary entries with mental scores, which are analyzed by LLM and visualized as graphs.

## Common Commands

```bash
# Local development (hot reload with air)
make dev

# Run tests
make test

# Run a single test
go test -v ./path/to/package -run TestName

# Build
make build

# Format code
make fmt

# Lint
make lint

# DB migrations (PostgreSQL)
migrate -path ./infra/migrations -database "postgres://ginuser:ginpassword@localhost:5432/tofunote?sslmode=disable" up
migrate -path ./infra/migrations -database "postgres://ginuser:ginpassword@localhost:5432/tofunote?sslmode=disable" down
```

## Architecture

This project follows lightweight DDD/Onion Architecture with clear layer separation:

### Layer Dependencies
```
api/controllers → usecases → domain ← repositories
                                    ↑
                              infra (DB, JWT, OAuth)
```

### Key Layers

- **domain/**: Pure Go domain entities, value objects, and repository interfaces (no external dependencies)
  - `domain/diary/`: Diary entity, mental score value objects, repository interface
  - `domain/user/`: User entity, repository interface
  - `domain/auth/`: OAuth state management

- **usecases/**: Application services that orchestrate domain logic. Depend on domain interfaces, not implementations.

- **repositories/**: GORM implementations of domain repository interfaces.

- **infra/**: External system connections
  - `infra/db/`: GORM models and DB setup
  - `infra/jwt.go`: JWT token handling
  - `infra/oauth/`: OAuth provider implementations (Google)

- **api/controllers/**: Gin HTTP handlers that transform requests/responses

- **routes/**: API routing, CORS, Swagger setup, JWT middleware

### Entry Points
- `main.go`: AWS Lambda handler
- `cmd/local/main.go`: Local development server with DI setup

## Key Technical Decisions

- **UUIDv7**: Generated in Go code (not DB default), using `github.com/cmackenzie1/go-uuid`
- **JWT Auth**: Custom middleware in `routes/middleware/jwt_auth.go`
- **Testing**: Table-driven tests with `testify` and `go-sqlmock`
- **Deployment**: AWS Lambda via API Gateway

## Environment Variables

Copy `.env.example` to `.env`. Key variables:
- `ENV`: `dev` or `prod`
- `DB_*`: PostgreSQL connection
- `JWT_SECRET`: For token signing
- `GOOGLE_*`: OAuth credentials
- `DYNAMODB_STATE_TABLE`: OAuth state storage (Lambda)

## 出力ガイド
<!-- ユーザーは、写経して学習しながら開発を行うことを希望しています。
＊＊あなたはコードを教えるだけで実装しないでください。**
まず現在のファイルを一緒に確認してから、変更箇所を順番に教えていきます。各変更箇所ごとに：
- 変更後のコードを提示
- なぜこう変更するのかを説明という流れで進めてください。 -->