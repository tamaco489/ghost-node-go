# ghost-node-go

負荷テストの標的にする HTTP サーバー。Go で作る。

## 使い方

| 操作                                                        | コマンド             |
| ----------------------------------------------------------- | -------------------- |
| サーバーの起動 (ポート 28080)                               | `just run`           |
| healthcheck の確認 (別の端末で)                             | `just health`        |
| API の定義を Swagger UI で表示する (http://127.0.0.1:28081) | `just api-docs-up`   |
| Swagger UI を止める                                         | `just api-docs-down` |
| lint                                                        | `just go-lint`       |
| テスト                                                      | `just go-test`       |

API の定義は [docs/api/load.openapi.yaml](docs/api/load.openapi.yaml) にあります。
