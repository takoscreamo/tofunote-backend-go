# Google OIDC連携 セットアップガイド

## 概要
TOFU NOTEバックエンドにGoogle OIDC認証を実装しました。PostgreSQL（Neon）を使用してstate tokenを保存します。

## 実装済み機能

### ✅ OAuthログインフロー
- Authorization Code Flow（標準的なサーバーサイドOAuth）
- IDトークン検証（署名、Issuer、Audience、有効期限）
- HttpOnly Cookie（XSS対策、Secure flag対応）
- CSRF保護（State token: 32バイト暗号乱数、10分有効期限）

### ✅ ゲストアカウント移行
- 既存ゲストユーザーをGoogle アカウントにリンク可能
- 日記データを保持したまま移行

### ✅ 拡張可能な設計
- プロバイダーファクトリーパターン
- Apple/LINE/GitHubなど追加が容易

## 新規エンドポイント

### 認証不要
- `GET /api/auth/google` - Google OAuthフロー開始
- `GET /api/auth/google/callback` - Google OAuthコールバック

### 認証必須
- `POST /api/auth/link/google` - ゲストアカウントのGoogleリンク開始
- `GET /api/auth/link/google/callback` - Googleリンクコールバック

## セットアップ手順

### 1. 環境変数設定（.env）

```bash
# Google OAuth
GOOGLE_CLIENT_ID=your-client-id.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=your-client-secret
GOOGLE_REDIRECT_URI=http://localhost:8080/api/auth/google/callback

# Frontend
FRONTEND_URL=http://localhost:3000
FRONTEND_DOMAIN=localhost
```

### 2. データベースマイグレーション

```bash
migrate -path ./infra/migrations -database "postgres://ginuser:ginpassword@localhost:5432/tofunote?sslmode=disable" up
```

作成されるテーブル:
- `oauth_states` - OAuth state token保存用
- インデックス: `idx_users_provider_providerid` - Provider検索用
- インデックス: `idx_oauth_states_expires_at` - 期限切れトークンクリーンアップ用

### 3. Google OAuth Console設定

1. [Google Cloud Console](https://console.cloud.google.com/) でプロジェクト作成
2. 「APIとサービス」→「認証情報」→「認証情報を作成」→「OAuth 2.0 クライアントID」
3. アプリケーションの種類: **ウェブアプリケーション**
4. 承認済みリダイレクトURIに以下を追加:
   - 開発: `http://localhost:8080/api/auth/google/callback`
   - 本番: `https://your-api-domain.com/api/auth/google/callback`
5. Client IDとClient Secretを`.env`に設定

## 運用

### 期限切れState Tokenのクリーンアップ

定期的に実行（例: 1日1回）:

```sql
DELETE FROM oauth_states WHERE expires_at < NOW();
```

または、cronジョブ/Lambda関数で自動実行を推奨。

## セキュリティ

- **CSRF保護**: State token（32バイト暗号乱数、10分有効期限、ワンタイム使用）
- **IDトークン検証**: 署名、Issuer、Audience、有効期限を検証
- **HttpOnly Cookie**: JavaScriptからアクセス不可（XSS対策）
- **Secure Cookie**: 本番環境ではHTTPSのみで送信
- **リダイレクトURI検証**: OAuth2ライブラリが自動検証
