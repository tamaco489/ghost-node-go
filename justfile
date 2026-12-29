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

# Swagger UI を起動する (http://127.0.0.1:28081)
[group('api')]
api-docs-up:
    docker compose --file docs/api/compose.yaml up --wait

# Swagger UI を止めて、コンテナを消す
[group('api')]
api-docs-down:
    docker compose --file docs/api/compose.yaml down

# フックの試験を動かす
[group('lint')]
hooks-test:
    python3 .claude/hooks/reviewer_readonly_test.py
