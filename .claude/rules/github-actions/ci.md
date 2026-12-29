---
paths:
  - ".github/workflows/ci-*.{yml,yaml}"
  - "scripts/ci-*.sh"
---

# CI の規約

## 対象

- `.github/workflows/ci-*.yaml` と、CI が使うスクリプト
- `.claude/rules/github-actions/common.md` も読む

## 守ること

- `pull_request` と、`main` への push で動かす。古い実行を取り消すのは PR だけにする
- 必須のチェックにする workflow には `paths` を付けない。飛ばされると、待ちのまま残ってマージできない
- 必須のチェックの名前になるので、ジョブの `name` を安易に変えない。変えるときは、ルールセットの変更をユーザーに頼む
- 処理は `just` のレシピを呼び、手元と同じ確認にする
- Go のバージョンは `go.mod` から、golangci-lint のバージョンは `.tool-versions` から読む
- 依存がないうちは `go.sum` がないので、`actions/setup-go` の `cache-dependency-path` には `go.mod` を書く
- 外から取る道具は、バージョンを指定し、ハッシュを確かめる
- 失敗したテストを自動で再試行しない

## 公式ドキュメント

- [必須のチェックの問題の調べ方](https://docs.github.com/en/pull-requests/how-tos/merge-and-close-pull-requests/troubleshooting-required-status-checks): `paths` や条件を足すとき
- [setup-go](https://github.com/actions/setup-go): Go のジョブを変えるとき
