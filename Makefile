.PHONY: run build restart test test-unit test-integration migrate-up migrate-down migrate-status migrate-test migrate-create lint tidy setup-hooks

GOOSE := $(shell go env GOPATH)/bin/goose

# 线上库 DSN（对应 config/app.yaml）
DB_DSN ?= "host=localhost port=5432 user=meowmove password=meowmove dbname=meowmove sslmode=disable"

# 测试库 DSN（对应 config/app.test.yaml）
TEST_DB_DSN ?= "host=localhost port=5432 user=meowmove password=meowmove dbname=meowmove_test sslmode=disable"

# ── 运行 ────────────────────────────────────────────────────────────

run: test-unit
	go run ./cmd/server

build: test-unit
	go build -o bin/server ./cmd/server

# 从配置文件读取监听端口，kill 占用该端口的进程，再启动新服务
SERVER_PORT := $(shell grep -A2 '^server:' config/app.yaml | grep 'port:' | awk '{print $$2}')

restart: test-unit
	@mkdir -p bin
	go build -o bin/server ./cmd/server
	@lsof -ti tcp:$(SERVER_PORT) | xargs kill -TERM 2>/dev/null || true
	@sleep 0.3
	@nohup ./bin/server > /dev/null 2>&1 &
	@echo "server restarted on :$(SERVER_PORT) (PID $$(lsof -ti tcp:$(SERVER_PORT)))"

# ── 测试 ────────────────────────────────────────────────────────────

# 纯单测（无 DB 依赖，-short 跳过集成测试，pre-commit / make run 使用）
test-unit:
	go test -vet=off -short ./internal/... -v

# 集成测试（连测试库，需先执行 make migrate-test）
# 命名约定：集成测试函数名以 TestIntegration_ 开头
test-integration:
	go test -vet=off ./internal/... ./pkg/... -v -run TestIntegration_

# 全量测试 = 单测 + 集成测试
test: test-unit test-integration

# ── 数据库迁移 ────────────────────────────────────────────────────

# 线上库迁移
migrate-up:
	$(GOOSE) -dir migrations postgres $(DB_DSN) up

migrate-down:
	$(GOOSE) -dir migrations postgres $(DB_DSN) down

migrate-status:
	$(GOOSE) -dir migrations postgres $(DB_DSN) status

# 测试库建库 + 全量迁移（含 seed 数据）
# 首次执行会自动创建 meowmove_test 库
migrate-test:
	@psql "host=localhost port=5432 user=meowmove password=meowmove sslmode=disable" \
	  -c "CREATE DATABASE meowmove_test;" 2>/dev/null || true
	$(GOOSE) -dir migrations postgres $(TEST_DB_DSN) up

migrate-create:
	@read -p "Migration name: " name; \
	$(GOOSE) -dir migrations create $$name sql

# ── 工具 ────────────────────────────────────────────────────────────

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

# 安装 pre-commit hook：提交前跑单测（快速，不阻断日常开发）
setup-hooks:
	@HOOK=$$(git rev-parse --git-dir 2>/dev/null)/hooks/pre-commit; \
	printf '#!/bin/sh\nset -e\necho "[pre-commit] running unit tests..."\ncd "$(shell git rev-parse --show-toplevel)/backend" && make test-unit\n' > $$HOOK; \
	chmod +x $$HOOK; \
	echo "pre-commit hook installed at $$HOOK"
