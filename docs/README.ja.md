# ghost-node-go

[English](./README.md) | [日本語](./README.ja.md)

## このリポジトリについて

負荷テストツールの標的にするための、HTTP サーバーです。Go で作ります。

今あるエンドポイントは、生存を確認する `GET /v1/health` だけです。

## 目的

- **測定の標的にする**: 振る舞いがあらかじめ分かっているサーバーを用意し、負荷テストツールが正しく測れているかを確かめられるようにします
- **サーバー側の構成を学ぶ**: クリーンアーキテクチャで作り、層の依存の向きを lint で確かめます

## 対象外

- 本番での運用
- 本物の認証と、外部サービスとの連携
- TLS
- WebSocket や UDP でのリアルタイム通信

## 使う技術

| 項目       | 内容                       |
| ---------- | -------------------------- |
| 言語       | Go                         |
| 構成       | クリーンアーキテクチャ     |
| 通信       | HTTP/1.1 の REST と JSON   |
| テスト     | 標準の `testing`           |
| 検査       | golangci-lint (`depguard`) |
| API の定義 | OpenAPI、Swagger UI        |
| DB         | PostgreSQL                 |
| コンテナ   | Docker Compose             |
| コマンド   | just                       |
| CI         | GitHub Actions             |

## 使い方

[just](https://just.systems/) と、[.tool-versions](../.tool-versions) に書いたバージョンの Go と golangci-lint が要ります。API の定義を画面で読むときと、DB を動かすときは、Docker も要ります。

```sh
just run      # サーバーを起動する (Ctrl-C で止める)
just health   # 別の端末で、healthcheck を呼ぶ
just go-lint  # 書式、lint、層の依存の向きを検査する
just go-test  # テストを動かす
```

負荷用のポートは `127.0.0.1:28080` で、管理用のポートは `127.0.0.1:29090` で待ち受けます。ほかのコマンドは `just` で一覧を見られます。

## ドキュメント

| 文書                                            | 内容                                                   |
| ----------------------------------------------- | ------------------------------------------------------ |
| [サーバーの実行](./usage/running.ja.md)         | 起動の詳細、環境変数、DB、検査とテスト                 |
| [API](./api/load.ja.md)                         | API の振る舞い、`curl` の例                            |
| [API の定義](./api/load.openapi.yaml)           | パス、項目、ステータスコード (OpenAPI)                 |
| [管理用の API](./api/admin.ja.md)               | 管理用のポートのメトリクス、名前、`curl` の例          |
| [管理用の API の定義](./api/admin.openapi.yaml) | 管理用のポートのパス、項目、ステータスコード (OpenAPI) |
