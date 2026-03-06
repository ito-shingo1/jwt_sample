# jwt_sample

Go + Echo + `github.com/golang-jwt/jwt/v5` を使った JWT 認証サンプルアプリケーション。
クリーンアーキテクチャおよび DDD の設計方針に基づいて実装しています。

## 技術スタック

| 用途 | パッケージ / ツール |
|---|---|
| Web フレームワーク | `github.com/labstack/echo/v4` |
| JWT | `github.com/golang-jwt/jwt/v5` |
| パスワードハッシュ | `golang.org/x/crypto/bcrypt` |
| データベースドライバ | `github.com/go-sql-driver/mysql` |
| データベース | MySQL 8.0（Docker Compose） |

## アーキテクチャ

クリーンアーキテクチャの 4 層構造で実装しています。依存方向は内側（entities）から外側（infrastructure）への一方向です。

```
infrastructure  →  interfaces  →  usecases  →  entities
```

### ディレクトリ構成

```
jwt_sample/
├── docker-compose.yml               # MySQL コンテナ定義
├── docker/
│   └── mysql/
│       └── init.sql                 # users テーブル DDL
└── application/
    ├── main.go                      # エントリーポイント
    ├── entities/
    │   ├── user.go                  # User エンティティ
    │   └── jwt_claims.go            # JWTClaims 値オブジェクト
    ├── usecases/
    │   ├── auth_repository.go       # UserRepository インターフェース
    │   └── auth_interactor.go       # Login / ValidateToken ビジネスロジック
    ├── interfaces/
    │   ├── auth_input.go            # LoginRequest
    │   ├── auth_output.go           # LoginResponse / MeResponse
    │   ├── auth_repository.go       # MySQL UserRepository 実装
    │   └── auth_controller.go       # AuthController（HTTP ハンドラー）
    └── infrastructure/
        ├── db.go                    # MySQL 接続初期化
        ├── db_seeder.go             # テストユーザー投入
        ├── jwt_middleware.go        # JWT 検証ミドルウェア
        └── router.go                # DI 組み立て + ルーティング設定
```

## エンドポイント

| メソッド | パス | 認証 | 説明 |
|---|---|---|---|
| `POST` | `/auth/register` | 不要 | ユーザー登録（`201 Created`） |
| `POST` | `/auth/login` | 不要 | ユーザー名・パスワードで認証し JWT を返す |
| `GET` | `/auth/me` | JWT 必須 | ログイン中のユーザー情報を返す |

## 起動方法

### 1. MySQL コンテナを起動

```bash
docker compose up -d
```

コンテナの起動確認:

```bash
docker compose ps
```

`STATUS` が `healthy` になってから次のステップへ進んでください。

### 2. アプリケーションを起動

```bash
go run ./application/
```

サーバーは `:8080` で起動します。初回起動時にテストユーザー（`alice`）が自動的に DB へ投入されます。

### 環境変数（オプション）

デフォルト値で動作しますが、以下の環境変数で接続先を変更できます。

| 変数名 | デフォルト値 | 説明 |
|---|---|---|
| `DB_HOST` | `localhost` | MySQL ホスト |
| `DB_PORT` | `3306` | MySQL ポート |
| `DB_USER` | `appuser` | MySQL ユーザー名 |
| `DB_PASSWORD` | `apppassword` | MySQL パスワード |
| `DB_NAME` | `jwt_sample` | データベース名 |

## 動作確認

### ユーザー登録

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"bob","password":"securepass"}'
```

レスポンス例（201 Created）:

```json
{
  "userId": 2,
  "username": "bob"
}
```

ユーザー名重複時は `409 Conflict` を返します。

### ログイン（JWT 取得）

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"password123"}'
```

レスポンス例:

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### ユーザー情報取得（JWT 必須）

```bash
curl http://localhost:8080/auth/me \
  -H "Authorization: Bearer <取得したトークン>"
```

レスポンス例:

```json
{
  "userId": 1,
  "username": "alice"
}
```

### エラーケース

JWT なしでアクセス:

```bash
curl http://localhost:8080/auth/me
# → 401 {"message":"missing or invalid Authorization header"}
```

不正なパスワードでログイン:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"wrong"}'
# → 401 {"message":"invalid credentials"}
```

## テストユーザー

このサンプルではインメモリのユーザーストアを使用しています。

| ユーザー名 | パスワード |
|---|---|
| `alice` | `password123` |

## API ドキュメント（Swagger UI）

OpenAPI 仕様は `doc/openapi.yaml` に定義しています。

### Docker Compose で起動（推奨）

```bash
docker compose up -d swagger-ui
```

ブラウザで http://localhost:8081 にアクセスしてください。

### docker run で起動

```bash
docker run -p 8081:8080 \
  -e SWAGGER_JSON=/doc/openapi.yaml \
  -v $(pwd)/doc:/doc \
  swaggerapi/swagger-ui
```

## セキュリティ注意事項

- JWT 署名秘密鍵は `router.go` にハードコードされています。本番環境では `os.Getenv("JWT_SECRET")` 等で環境変数から取得してください。
- JWT の有効期限は 24 時間に設定しています。本番環境ではより短い値を推奨します。
- パスワードは bcrypt（デフォルトコスト）でハッシュ化しています。本番環境ではコスト係数 12 以上を推奨します。
