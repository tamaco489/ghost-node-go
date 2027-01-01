# 管理用の API

[English](./admin.md) | [日本語](./admin.ja.md)

管理用のポートは、サーバーが数えた値を返します。負荷用のポートとは別に待ち受け、別のルートを持つため、メトリクスを取る要求は負荷として数えません。

## エンドポイント

パス、項目、ステータスコードは [admin.openapi.yaml](./admin.openapi.yaml) にあります (説明は日本語です)。

Swagger UI で定義を読むときは、`just api-docs-up` を実行し、<http://127.0.0.1:28081> を開いて、画面の上の定義の一覧から `admin` を選びます。

## メトリクス

`GET /metrics` は、値を Prometheus のテキスト形式で返します。`Content-Type` は `text/plain; version=0.0.4` です。

```sh
curl -i http://127.0.0.1:29090/metrics
```

数えるのは、負荷用のポートのリクエストと接続だけです。管理用のポートは数えません。

## メトリクスの名前

| 名前                                         | 種類      | 内容                                                           |
| -------------------------------------------- | --------- | -------------------------------------------------------------- |
| `ghost_node_http_requests_total`             | counter   | リクエストの数。ラベルは `method`、`endpoint`、`status`        |
| `ghost_node_http_request_duration_seconds`   | histogram | ハンドラーに入ってから出るまでの時間。ラベルは同じ             |
| `ghost_node_http_connections`                | gauge     | 今開いている接続の数                                           |
| `ghost_node_http_connections_accepted_total` | counter   | 受け付けた接続の数                                             |
| `ghost_node_http_connections_rejected_total` | counter   | 上限のため、応答を返さずにすぐ閉じた接続の数                   |
| `ghost_node_fault_injections_total`          | counter   | 注入した失敗の数。今は `# HELP` と `# TYPE` の行だけを書きます |

ラベルの意味は次のとおりです。

- `method` は `GET`、`POST`、`PUT`、`DELETE` のいずれかです。ほかのメソッドは `other` にまとめます。
- `endpoint` は、メソッドを除いた登録したパスの形 (`/v1/health` など) です。合うルートがないリクエストは `unmatched` です。
- `status` は応答のステータスです。`499` は、応答を返し終える前に相手が接続を切ったことを表します。

## エラー

エラーの形は、負荷用のポートと同じです。[負荷用の API](./load.ja.md#エラー) を見てください。

値を書けなかったときは、`GET /metrics` は次の本文で `500` を返します。

```json
{ "error": { "code": "internal_error", "message": "internal server error" } }
```
