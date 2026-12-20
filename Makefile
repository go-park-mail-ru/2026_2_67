APP_DIR         ?= ./backend
ONLINECONF_CMD  ?= ./backend/services/onlineconf/cmd
AUTH_CMD        ?= ./backend/services/auth/cmd
CATALOG_CMD     ?= ./backend/services/catalog/cmd
ORDER_CMD       ?= ./backend/services/order/cmd
BIN_DIR         ?= $(APP_DIR)/bin
ONLINECONF_BIN  ?= onlineconf
AUTH_BIN        ?= auth
CATALOG_BIN     ?= catalog
ORDER_BIN       ?= order
ONLINECONF_PATH ?= $(BIN_DIR)/$(ONLINECONF_BIN)
AUTH_PATH       ?= $(BIN_DIR)/$(AUTH_BIN)
CATALOG_PATH    ?= $(BIN_DIR)/$(CATALOG_BIN)
ORDER_PATH      ?= $(BIN_DIR)/$(ORDER_BIN)

GO              ?= go

.PHONY: all
all: build

## build: Сборка Go-сервисов
.PHONY: build
build: build-onlineconf build-auth build-catalog build-order

## build-onlineconf: Компиляция бинарного файла сервиса onlineconf
.PHONY: build-onlineconf
build-onlineconf:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(ONLINECONF_PATH) $(ONLINECONF_CMD)

## run: Запуск сервисов и nginx через Docker Compose
.PHONY: run
run:
	docker compose up --build

## run-onlineconf: Сборка и запуск сервиса onlineconf
.PHONY: run-onlineconf
run-onlineconf: build-onlineconf
	$(ONLINECONF_PATH)

## build-auth: Компиляция бинарного файла сервиса auth
.PHONY: build-auth
build-auth:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(AUTH_PATH) $(AUTH_CMD)

## run-auth: Сборка и запуск сервиса auth
.PHONY: run-auth
run-auth: build-auth
	$(AUTH_PATH)

## build-catalog: Компиляция бинарного файла сервиса catalog
.PHONY: build-catalog
build-catalog:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(CATALOG_PATH) $(CATALOG_CMD)

## run-catalog: Сборка и запуск сервиса catalog
.PHONY: run-catalog
run-catalog: build-catalog
	$(CATALOG_PATH)

## build-order: Компиляция бинарного файла сервиса order
.PHONY: build-order
build-order:
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(ORDER_PATH) $(ORDER_CMD)

## run-order: Сборка и запуск сервиса order
.PHONY: run-order
run-order: build-order
	$(ORDER_PATH)

## clean: Удаление собранных бинарников
.PHONY: clean
clean:
	rm -rf $(BIN_DIR)

## help: Вывод списка доступных команд
.PHONY: help
help:
	@echo "Доступные команды:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':'

.PHONY: test
test:
	go test -coverprofile=$(BIN_DIR)/coverage.out ./... >/dev/null 2>&1
	go tool cover -func=$(BIN_DIR)/coverage.out | grep "total"

.PHONY: generate lint coverage
generate:
	sh scripts/generate-json.sh

lint:
	$(GO) vet ./...

coverage:
	@mkdir -p $(BIN_DIR)
	$(GO) test -coverprofile=$(BIN_DIR)/coverage.raw ./...
	sh scripts/filter-coverage.sh $(BIN_DIR)/coverage.raw $(BIN_DIR)/coverage.out
	$(GO) tool cover -func=$(BIN_DIR)/coverage.out
	@$(GO) tool cover -func=$(BIN_DIR)/coverage.out | awk '/^total:/ { sub(/%/, "", $$3); if ($$3 < 60) exit 1 }'
