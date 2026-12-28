# Meu Mangá — orquestração de dev.
# Um binário só: o backend Go serve a API e a UI (SPA embutida) em 127.0.0.1:8080.
# Em dev (make localhost), o Vite roda em :3000 com HMR e faz proxy de /api.

BACKEND_DIR := app/backend
FRONTEND_DIR := app/frontend
WEBUI_DIST := $(BACKEND_DIR)/internal/infra/webui/dist
RUN_DIR := .run
BIN_DIR := $(BACKEND_DIR)/bin
COVER_MIN := 90

GO ?= go
BUN ?= bun
VERSION ?= $(shell cat VERSION 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

# Deixa go/bun recém-instalados (tarball oficial em /usr/local/go, bun em ~/.bun)
# no PATH já nesta execução do make, sem precisar reabrir o terminal.
export PATH := /usr/local/go/bin:$(HOME)/.bun/bin:$(PATH)

ifeq ($(OS),Windows_NT)
	EXE := .exe
else
	EXE :=
endif
BIN := $(BIN_DIR)/meumanga$(EXE)
URL := http://localhost:8080

.DEFAULT_GOAL := start

.PHONY: help
help: ## Lista os comandos disponíveis
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: tools
tools: ## Garante go (versão do go.mod), node, bun e libs do Chromium (Linux)
	@bash scripts/install-tools.sh

.PHONY: deps
deps: tools ## Garante o toolchain e baixa as dependências só se ainda não estiverem baixadas
	@if [ ! -d $(FRONTEND_DIR)/node_modules ]; then \
		echo "→ node_modules ausente — baixando dependências do frontend…"; \
		cd $(FRONTEND_DIR) && $(BUN) install; \
	fi
	@echo "→ garantindo dependências do backend…"
	@cd $(BACKEND_DIR) && $(GO) mod download

.PHONY: ui
ui: ## Compila o frontend (SPA) e copia para dentro do backend (embed)
	@echo "→ compilando frontend…"
	@mkdir -p $(RUN_DIR)
	@cd $(FRONTEND_DIR) && $(BUN) run build > ../../$(RUN_DIR)/build.log 2>&1 || { echo "✗ build do frontend falhou — veja $(RUN_DIR)/build.log"; exit 1; }
	@find $(WEBUI_DIST) -mindepth 1 ! -name .gitkeep -exec rm -rf {} + 2>/dev/null || true
	@cp -R $(FRONTEND_DIR)/dist/client/. $(WEBUI_DIST)/
	@mv $(WEBUI_DIST)/_shell.html $(WEBUI_DIST)/index.html

.PHONY: build
build: ui ## Compila o app (binário único com a UI embutida) em app/backend/bin
	@echo "→ compilando backend…"
	@cd $(BACKEND_DIR) && $(GO) build -ldflags "$(LDFLAGS)" -o bin/meumanga$(EXE) ./cmd/meumanga
	@echo "✓ $(BIN)"

.PHONY: start
start: $(RUN_DIR) deps build ## Instala deps (se preciso), compila, sobe o app e abre o navegador
	@if curl -sf -o /dev/null $(URL)/api/ping; then echo "✓ já está rodando em $(URL)"; else \
		echo "→ subindo (:8080)…"; \
		MM_NO_TRAY=1 nohup $(BIN) > $(RUN_DIR)/app.log 2>&1 < /dev/null & echo $$! > $(RUN_DIR)/app.pid; \
		for i in $$(seq 1 30); do curl -sf -o /dev/null $(URL)/api/ping && break; sleep 1; done; \
		echo "✓ app em $(URL)"; \
	fi

.PHONY: app
app: build ## Compila e abre o app com o ícone na bandeja (como o executável da release)
	@$(BIN)

.PHONY: stop
stop: ## Encerra o app (e o Vite, se estiver em dev) e libera as portas
	@-curl -sf -o /dev/null -X POST $(URL)/api/quit && echo "→ pedi para o app encerrar" || true
	@-for name in app backend frontend; do \
		if [ -f $(RUN_DIR)/$$name.pid ]; then \
			pid=$$(cat $(RUN_DIR)/$$name.pid); \
			pkill -TERM -P $$pid 2>/dev/null; kill $$pid 2>/dev/null; \
			rm -f $(RUN_DIR)/$$name.pid; \
		fi; \
	done; true
	@-pkill -f 'vite dev' 2>/dev/null; true
	@echo "✓ parado"

.PHONY: localhost
localhost: $(RUN_DIR) deps ## Modo dev: backend (go run) + Vite com HMR em :3000
	@echo "→ subindo backend (:8080)…"
	@cd $(BACKEND_DIR) && MM_NO_TRAY=1 MM_NO_BROWSER=1 nohup $(GO) run ./cmd/meumanga > ../../$(RUN_DIR)/backend.log 2>&1 < /dev/null & echo $$! > $(RUN_DIR)/backend.pid
	@echo "→ subindo frontend em dev (:3000)…"
	@cd $(FRONTEND_DIR) && nohup $(BUN) run dev > ../../$(RUN_DIR)/frontend.log 2>&1 < /dev/null & echo $$! > $(RUN_DIR)/frontend.pid
	@for i in $$(seq 1 60); do curl -sf -o /dev/null $(URL)/api/ping && break; sleep 1; done
	@for i in $$(seq 1 40); do curl -s -o /dev/null http://localhost:3000 && break; sleep 1; done
	@echo "✓ dev em http://localhost:3000 (HMR) — abrindo no navegador…"
	@open http://localhost:3000 2>/dev/null || xdg-open http://localhost:3000 2>/dev/null || start http://localhost:3000 2>/dev/null || true

.PHONY: dev
dev: localhost ## Alias de localhost

.PHONY: install
install: tools ## Instala o toolchain (se preciso) e baixa as dependências do backend e frontend
	@cd $(BACKEND_DIR) && $(GO) mod download
	@cd $(FRONTEND_DIR) && $(BUN) install
	@echo "✓ dependências instaladas"

.PHONY: package
package: ui ## Gera o pacote da release para este sistema em dist/ (zip, dmg ou AppImage)
	@VERSION=$(VERSION) bash scripts/package.sh

.PHONY: test
test: ## Roda os testes do backend
	@cd $(BACKEND_DIR) && $(GO) test ./...

.PHONY: cover-gate
cover-gate: ## Testa o backend e exige cobertura >= 90% (pacotes puros; IO shells excluídos)
	@cd $(BACKEND_DIR) && $(GO) test ./... -coverprofile=coverage.out -covermode=atomic
	@cd $(BACKEND_DIR) && \
		grep -v -E 'meumanga/(cmd/|assets/|internal/app/|internal/infra/(browser|dialog|httpclient|jobstore|opener)/|internal/adapter/sakura/sakura\.go)' \
		coverage.out > coverage-pure.out; \
		total=$$($(GO) tool cover -func=coverage-pure.out | awk '/^total:/ {print substr($$3, 1, length($$3)-1)}'); \
		echo "cobertura total (pacotes puros): $$total%"; \
		awk "BEGIN {exit !($$total >= $(COVER_MIN))}" || { echo "✗ abaixo de $(COVER_MIN)%"; exit 1; }
	@echo "✓ cobertura OK"

.PHONY: cover
cover: ## Abre o relatório de cobertura no navegador
	@cd $(BACKEND_DIR) && $(GO) test ./... -coverprofile=coverage.out && $(GO) tool cover -html=coverage.out

.PHONY: fmt
fmt: ## Formata o código Go e do frontend
	@cd $(BACKEND_DIR) && $(GO) fmt ./...
	@cd $(FRONTEND_DIR) && $(BUN) x prettier --write src 2>/dev/null || true

.PHONY: tidy
tidy: ## Ajusta go.mod/go.sum
	@cd $(BACKEND_DIR) && $(GO) mod tidy

.PHONY: check
check: ## go vet + type-check do frontend
	@cd $(BACKEND_DIR) && $(GO) vet ./...
	@cd $(FRONTEND_DIR) && $(BUN) x tsc --noEmit

.PHONY: clean
clean: stop ## Remove artefatos de build e PIDs
	@rm -rf $(RUN_DIR) $(BIN_DIR) dist $(BACKEND_DIR)/coverage*.out $(FRONTEND_DIR)/dist
	@find $(WEBUI_DIST) -mindepth 1 ! -name .gitkeep -exec rm -rf {} + 2>/dev/null || true
	@echo "✓ limpo"

$(RUN_DIR):
	@mkdir -p $(RUN_DIR)
