---
paths:
  - "db/**/*"
  - "scripts/db-*.sh"
---

# DB へのデータ投入の規約

## 対象

- psql でのテーブルの作り直しと、データの投入
- テーブルの定義は `.claude/rules/db/schema.md` も読む
- 投入の手順はまだない。作るときに、レシピと順番をここに書く

## 守ること

- 投入の手順は 1 つだけにし、テストからも同じものを使う
- `--no-psqlrc --single-transaction -v ON_ERROR_STOP=1 -f <ファイル>` を付ける。`ON_ERROR_STOP` がないと、SQL が失敗して 1 行も入らなくても、終了コードは 0 になる
- SQL のファイルに `BEGIN` と `COMMIT` を書かない。`--single-transaction` とぶつかる
- SQL をパイプで渡さない。文の切れ目で途切れると、そこまでが確定し、終了コードも 0 になる
- 接続先は Compose のサービスに固定する。`DROP` を含む処理では、`lock_timeout` も付ける
- コンテナの中の `psql` にも `-h 127.0.0.1` を付ける。付けないと、初期化中の一時的なサーバーにつながることがある
- データを消すだけのレシピは作らない

## 公式ドキュメント

- [psql](https://www.postgresql.org/docs/18/app-psql.html): 投入のコマンドを変えるとき
- [データの投入](https://www.postgresql.org/docs/18/populate.html): 投入を速くしたいとき
