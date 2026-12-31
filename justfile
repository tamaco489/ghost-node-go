# レシピの一覧を表示する
default:
    @just --list

# サーバーを起動する (Ctrl-C で止める)
[group('server')]
run:
    go run ./cmd/server

# 起動しているサーバーの healthcheck を呼ぶ
[group('server')]
health:
    curl --fail --silent --show-error --include http://127.0.0.1:28080/v1/health

# cmd と internal の Go のコードの書式を整形する (ファイルを書き換える)
[group('go')]
go-fmt:
    golangci-lint fmt cmd internal

# Go のコードの書式、lint、層の依存の向きを検査する
[group('go')]
go-lint:
    golangci-lint run

# Go のテストを動かす
[group('go')]
go-test:
    go test -race -count=1 ./...

# go.mod と go.sum の依存に過不足がないかを確かめる
[group('go')]
go-mod-check:
    go mod tidy -diff

# SQL を生成するツールのコードの書式と lint を検査する
[group('sqlgen')]
[working-directory('tools/sqlgen')]
sqlgen-lint:
    golangci-lint run

# SQL を生成するツールのテストを動かす (db/schema/ だけの変更ではキャッシュが無効にならないので、毎回動かす)
[group('sqlgen')]
sqlgen-test:
    go -C tools/sqlgen test -count=1 ./...

# SQL を生成するツールの依存に過不足がないかを確かめる
[group('sqlgen')]
sqlgen-mod-check:
    go -C tools/sqlgen mod tidy -diff

# Swagger UI を起動する (http://127.0.0.1:28081)
[group('api')]
api-docs-up:
    docker compose --file docs/api/compose.yaml up --wait

# Swagger UI を止めて、コンテナを消す
[group('api')]
api-docs-down:
    docker compose --file docs/api/compose.yaml down

# PostgreSQL を起動し、接続できるまで待つ (127.0.0.1:25432)
[group('db')]
db-up:
    docker compose up --wait

# PostgreSQL を止めて、コンテナを消す (データは残る)
[group('db')]
db-down:
    docker compose down

# PostgreSQL のログを表示する
[group('db')]
db-logs:
    docker compose logs --no-color db

# 起動している PostgreSQL に psql で接続する
[group('db')]
db-psql:
    docker compose exec db psql --no-psqlrc -h 127.0.0.1 -U ghost_node_go -d ghost_node_go

# マスターの CSV を検査し、投入用の SQL を db/generated/ に生成する (ファイルを書き換える)
[group('db')]
db-gen:
    scripts/db-gen.sh

# マスター、共有の表、ユーザーの SQL を 2 回生成し、出力が同じになるかを確かめる (ファイルを書き換える)
[group('db')]
db-gen-check:
    scripts/db-gen-check.sh

# フックの試験を動かす
[group('lint')]
hooks-test:
    python3 .claude/hooks/reviewer_readonly_test.py

# シェルのファイルを shellcheck で検査する (まだコミットしていないファイルも含む)
[group('lint')]
shell-lint:
    shellcheck $(git ls-files --cached --others --exclude-standard '*.sh')

# workflow の構文を actionlint で検査する
[group('lint')]
workflow-lint:
    actionlint

# workflow の安全性を zizmor で検査する (--strict-collection: 読めないファイルを飛ばさずに失敗させる)
[group('lint')]
workflow-audit:
    zizmor --strict-collection .github/workflows

# action が lockfile で固定され、タグの中身が変わっていないかを確かめる
[group('lint')]
actions-lock-check:
    gh actions-lock --verify
