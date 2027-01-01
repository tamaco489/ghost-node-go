# サーバーの実行

[English](./running.md) | [日本語](./running.ja.md)

サーバーと DB の起動と停止、検査とテストの動かし方です。

## 起動と停止

```sh
just run
```

起動すると、待ち受けるアドレスをログに出します。`SIGINT` (Ctrl-C) か `SIGTERM` を受けると、新しい接続を断り、処理中のリクエストを最大 10 秒待ってから終わります。

| 環境変数      | 内容                     | 既定値            |
| ------------- | ------------------------ | ----------------- |
| `SERVER_ADDR` | 負荷用のポートのアドレス | `127.0.0.1:28080` |
| `ADMIN_ADDR`  | 管理用のポートのアドレス | `127.0.0.1:29090` |

`just health` は、負荷用のポートの既定のアドレスを呼びます。

## ポートと接続の上限

| ポート | 環境変数      | 既定のアドレス    | 接続の上限 |
| ------ | ------------- | ----------------- | ---------- |
| 負荷用 | `SERVER_ADDR` | `127.0.0.1:28080` | 4096       |
| 管理用 | `ADMIN_ADDR`  | `127.0.0.1:29090` | 64         |

開いている接続の数が上限に達すると、新しい接続は応答を返さずにすぐ閉じます。メトリクスで数えるのは、負荷用の接続だけです。詳しくは [管理用の API](../api/admin.ja.md) を見てください。

どちらかのポートを開けないときは、もう片方も閉じて、0 以外の終了コードで終わります。止めるときは、両方のポートを止めます。

## 期限

| 対象                           | 期限  |
| ------------------------------ | ----- |
| リクエストのヘッダーの受信     | 5 秒  |
| リクエスト全体の受信           | 10 秒 |
| 応答の書き込み                 | 10 秒 |
| 次のリクエストを待つ接続の保持 | 60 秒 |

## DB の起動と停止

DB は PostgreSQL で、[compose.yaml](../../compose.yaml) のコンテナで動かします。今のサーバーは DB を使わないので、起動しなくてもサーバーは動きます。

最初に、[.env.example](../../.env.example) を `.env` にコピーし、`POSTGRES_PASSWORD` に値を書きます。空のままだと、`just db-up` はエラーで止まります。

```sh
cp .env.example .env
```

| コマンド       | 内容                                 |
| -------------- | ------------------------------------ |
| `just db-up`   | 起動し、接続できるまで待つ           |
| `just db-down` | 止めて、コンテナを消す。データは残る |
| `just db-logs` | ログを表示する                       |
| `just db-psql` | 起動している DB に `psql` で接続する |

`127.0.0.1:25432` で待ち受けます。DB とユーザーの名前は、どちらも `ghost_node_go` です。

パスワードは、データのボリュームを最初に作るときに設定されます。あとで `.env` の値を変えても、DB のパスワードは変わりません。

## SQL の生成

[db/master](../../db/master) の CSV を検査し、DB に入れる SQL を `db/generated/` に生成します。ツールは [tools/sqlgen](../../tools/sqlgen) にあり、手元の Go で動きます。DB は要りません。

```sh
just db-gen
```

`master.sql`、`shared.sql`、`users.sql` の 3 つができます。`users.sql` は 300 MB を超えるので、生成した SQL はコミットしません。

## 検査とテスト

| コマンド                  | 内容                                                           |
| ------------------------- | -------------------------------------------------------------- |
| `just go-fmt`             | `cmd/`、`internal/` の Go のファイルの書式を直す               |
| `just go-lint`            | 書式、lint、層の依存の向き                                     |
| `just go-test`            | テスト (データ競合の検出つき)                                  |
| `just go-mod-check`       | `go.mod` の依存の過不足                                        |
| `just sqlgen-lint`        | SQL を生成するツールの書式と lint                              |
| `just sqlgen-test`        | SQL を生成するツールのテスト                                   |
| `just sqlgen-mod-check`   | SQL を生成するツールの依存の過不足                             |
| `just db-gen-check`       | SQL を 2 回生成し、同じになるか (`db/generated/` を書き換える) |
| `just hooks-test`         | Claude Code のフック                                           |
| `just shell-lint`         | シェルのファイル                                               |
| `just workflow-lint`      | workflow の構文                                                |
| `just workflow-audit`     | workflow の安全性                                              |
| `just actions-lock-check` | action の固定                                                  |

## 層と依存の向き

| 場所                           | 置くもの                                                                                               | 参照してよい内部の層 |
| ------------------------------ | ------------------------------------------------------------------------------------------------------ | -------------------- |
| `internal/domain/`             | 業務ルール                                                                                             | なし                 |
| `internal/usecase/`            | 処理の流れと repository の interface                                                                   | `domain`             |
| `internal/adapter/handler/`    | HTTP の要求の解析と応答                                                                                | `usecase`、`domain`  |
| `internal/adapter/repository/` | `usecase` の interface の実装                                                                          | `usecase`、`domain`  |
| `internal/infrastructure/`     | HTTP サーバーの起動と停止、差し替えられる時計、シードで結果が決まる乱数、メトリクス、DB の接続先の設定 | `domain`             |
| `cmd/server/`                  | 組み立て                                                                                               | すべて               |

向きは [.golangci.yaml](../../.golangci.yaml) の `depguard` が確かめます。
