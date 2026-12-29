---
paths:
  - "cmd/**"
  - "internal/**"
  - ".golangci.{yml,yaml}"
---

# 層と依存の向き

## 対象

- `cmd/` と `internal/` の構成 (クリーンアーキテクチャ)

## 層

| 場所                           | 置くもの                               | 参照してよい内部の層 |
| ------------------------------ | -------------------------------------- | -------------------- |
| `internal/domain/`             | 業務ルール、値、業務のエラー           | なし                 |
| `internal/usecase/`            | 処理の流れと、repository の interface  | `domain`             |
| `internal/adapter/handler/`    | HTTP の要求の解析、入力の検査、応答    | `usecase`、`domain`  |
| `internal/adapter/repository/` | SQL。`usecase` の interface を実装する | `usecase`、`domain`  |
| `internal/infrastructure/`     | DB の接続、HTTP サーバー、設定、ログ   | `domain`             |
| `cmd/server/`                  | 組み立て                               | すべて               |

- `domain` と `usecase` は、`net/http`、`database/sql`、外部のライブラリも参照しない

## 守ること

- interface は、使う側 (`usecase`) に置く
- `usecase` の型に、HTTP と DB の型を出さない
- 業務の判断を、`handler` と `repository` に書かない
- 向きは `.golangci.yaml` の `depguard` が確かめる。違反を `nolint` や除外で通さない
- `internal/` の下に層を足すときは、この表と `depguard` の両方に足す。`depguard` にない場所は検査されない

## 検証

| 確認すること | コマンド       | ファイルの変更 |
| ------------ | -------------- | -------------- |
| 依存の向き   | `just go-lint` | なし           |

## 公式ドキュメント

- [depguard](https://github.com/OpenPeeDeeP/depguard): 依存の検査を変えるとき。`$gostd` で許したパッケージを禁止するには、`net/http$` のように `$` を付ける
- [Organizing a Go module](https://go.dev/doc/modules/layout): 構成を変えるとき
