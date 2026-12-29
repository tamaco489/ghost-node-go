---
paths:
  - "cmd/**/*.go"
  - "internal/adapter/handler/**"
  - "internal/infrastructure/**"
---

# HTTP の規約

## 対象

- 標準の `net/http` で作るサーバー、ルーティング、要求の解析と応答

## 守ること

### ルーティング

- `ServeMux` のメソッドとパスの形 (`POST /v1/raids/{raid_id}/attacks`) で登録し、値は `r.PathValue` で取る

### 上限と期限

- `http.Server` の `ReadHeaderTimeout`、`ReadTimeout`、`WriteTimeout`、`IdleTimeout` を設定する。既定では期限がない
- 本文は `http.MaxBytesReader` で上限を付ける

### 入力

- `json.Decoder` は、値を 1 つ読んだあとに残りがあっても気付かない。末尾まで読んだことを確かめる
- パスの数は `strconv.ParseInt` で読み、範囲を確かめる
- DB を使わずに決まる誤り (400) は、DB を使う前に返す

### 応答

- エラーの形と `code` を 1 か所で決める
- 401 には `WWW-Authenticate` を付ける
- 内部のエラーの文章を、応答に入れない

### 終了

- `SIGINT` と `SIGTERM` は `signal.NotifyContext` で受け、`Shutdown` で止める。`ListenAndServe` はすぐに戻るので、`Shutdown` が終わるまで `main` を抜けない

## 公式ドキュメント

- [net/http](https://pkg.go.dev/net/http): サーバーとルーティングを変えるとき
- [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html): ステータスとヘッダーの意味
