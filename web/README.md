# whichway web

Next.js のフロントエンド。OpenNext で Cloudflare Workers にデプロイする

## ローカル開発

`.env.example` を参考に `.env.local` で `API_BASE_URL` を指定し、API サーバー (`api/` で `make dev`) を起動した状態で実行する

```bash
npm ci
npm run dev
```

http://localhost:3000 で確認できる

## デプロイ

main への反映は Cloudflare Workers Builds (ルートディレクトリ `web/`) がビルドとデプロイを行う

本番の設定は `wrangler.jsonc` にある。公開 URL は https://whichway.kikudesuyo.dev
