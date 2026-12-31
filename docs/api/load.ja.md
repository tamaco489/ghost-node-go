# API

[English](./load.md) | [日本語](./load.ja.md)

エンドポイントの振る舞いと、呼び出しの例です。

## エンドポイント

パス、項目、ステータスコードは、OpenAPI の定義の [load.openapi.yaml](./load.openapi.yaml) にあります。

定義はブラウザーの Swagger UI で読めます。Docker と [just](https://just.systems/) だけで動き、サーバーの起動は要りません。

```sh
just api-docs-up    # Swagger UI を起動する
just api-docs-down  # 止める
```

起動したら <http://127.0.0.1:28081> を開きます。定義を直したら、画面を再読み込みします。画面にリクエストを送るボタンは出しません。サーバーが CORS のヘッダーを返さず、送ってもブラウザーが応答を読めないためです。

## 生存の確認

`GET /v1/health` は、サーバーが応答できることを返します。ほかの部品の状態は見ません。

```sh
curl -i http://127.0.0.1:28080/v1/health
```

## エラー

ルーターが返すエラーは、`Content-Type: application/json` で次の形です。

```json
{ "error": { "code": "route_not_found", "message": "route not found" } }
```

次の順番で確かめ、先に当たったものを返します。

| 場面                                                                                         | ステータス | `code`                   |
| -------------------------------------------------------------------------------------------- | ---------- | ------------------------ |
| メソッドが GET、HEAD、POST、PUT、PATCH、DELETE、CONNECT、OPTIONS、TRACE のどれでもない       | 501        | `method_not_implemented` |
| 合うパスがない                                                                               | 404        | `route_not_found`        |
| パスは合うが、メソッドが違う (`Allow` に使えるメソッドを返す。`/v1/health` では `GET, HEAD`) | 405        | `method_not_allowed`     |

パスに登録した処理が自分で返す 404 と 405 は、この形に書き換えません。
