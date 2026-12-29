---
paths:
  - "go.{mod,sum}"
  - "**/.tool-versions"
  - "**/Dockerfile*"
  - "**/compose*.{yml,yaml}"
  - ".github/workflows/actions.lock"
  - "scripts/install-*.sh"
---

# 依存の更新の規約

## 対象

- Go、ライブラリ、コンテナのイメージ、GitHub Actions の action、検査の道具のバージョンを上げること
- イメージの固定は `.claude/rules/container/docker.md`、action の固定は `.claude/rules/github-actions/common.md` も読む

## 守ること

### 上げる前

- 今のバージョンと新しいバージョンの間の、すべてのリリースノートを読む
- 公開から 3 日たっていないバージョンを使わない。脆弱性への対応は除く
- 脆弱性への対応では、直っている一番低いバージョンを確かめる

### そろえる場所

最初に `git grep -nF '<前のバージョン>'` で、全体を探す。

| 上げるもの         | そろえる場所                                                    |
| ------------------ | --------------------------------------------------------------- |
| Go                 | `go.mod`、`.tool-versions`                                      |
| golangci-lint      | `.tool-versions`、`scripts/install-golangci-lint.sh` のハッシュ |
| action             | workflow の `uses:`、`.github/workflows/actions.lock`           |
| `just`、検査の道具 | `scripts/install-*.sh` のバージョンとハッシュ                   |
| Swagger UI         | `docs/api/compose.yaml` のタグとダイジェスト                    |

### 上げ方

- `go.sum` と `actions.lock` を手で編集しない
- 1 つの PR では、1 つの目的の更新だけを扱う

## 検証

| 確認すること | コマンド                          | ファイルの変更 |
| ------------ | --------------------------------- | -------------- |
| 書き残し     | `git grep -nF '<前のバージョン>'` | なし           |
| 差分の範囲   | `git diff --stat origin/main`     | なし           |
