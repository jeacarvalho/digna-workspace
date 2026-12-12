# Makefile para Digna Workspace
# Facilita execução de testes em múltiplos módulos Go

.PHONY: help test test-all test-core test-integration test-distribution build clean lint ci-check

# Cores para output
BLUE := \033[36m
GREEN := \033[32m
YELLOW := \033[33m
RED := \033[31m
NC := \033[0m

ROOT_DIR := $(CURDIR)
MODULES := modules/core_lume modules/ui_web modules/distribution modules/lifecycle modules/legal_facade modules/reporting modules/sync_engine modules/integrations modules/integration_test

help:
	@echo "$(BLUE)Digna Workspace - Comandos disponíveis:$(NC)"
	@echo ""
	@echo "  $(GREEN)make init$(NC)          - Inicializa empresas de teste"
	@echo "  $(GREEN)make run$(NC)           - Inicia servidor web (porta 8088)"
	@echo "  $(GREEN)make test$(NC)          - Roda testes em todos os módulos"
	@echo "  $(GREEN)make test-core$(NC)     - Roda testes do core_lume"
	@echo "  $(GREEN)make test-integration$(NC) - Roda testes de integração"
	@echo "  $(GREEN)make test-distribution$(NC) - Roda testes do distribution"
	@echo "  $(GREEN)make test-coverage$(NC) - Roda testes com cobertura"
	@echo "  $(GREEN)make build$(NC)         - Builda todos os módulos"
	@echo "  $(GREEN)make clean$(NC)         - Limpa arquivos de build e caches"
	@echo "  $(GREEN)make lint$(NC)          - Roda linter em todos os módulos"
	@echo ""

test:
	@echo "$(BLUE)🧪 Executando testes em todos os módulos...$(NC)"
	@for module in $(MODULES); do \
		echo "$(YELLOW)▶ Testando $$module...$(NC)"; \
		cd $(ROOT_DIR)/$$module && go test ./... -v 2>&1 | grep -E "(PASS|FAIL|---)" || true; \
		echo ""; \
	done

test-core:
	@echo "$(BLUE)🧪 Executando testes do core_lume...$(NC)"
	@cd $(ROOT_DIR)/modules/core_lume && go test ./... -v

test-integration:
	@echo "$(BLUE)🧪 Executando testes de integração...$(NC)"
	@cd $(ROOT_DIR)/modules/integration_test && go test ./... -v

test-distribution:
	@echo "$(BLUE)🧪 Executando testes do distribution...$(NC)"
	@cd $(ROOT_DIR)/modules/distribution && go test ./... -v

test-coverage:
	@echo "$(BLUE)📊 Executando testes com cobertura...$(NC)"
	@for module in $(MODULES); do \
		echo "$(YELLOW)▶ Cobertura em $$module...$(NC)"; \
		cd $(ROOT_DIR)/$$module && go test ./... -cover 2>&1 | grep -E "(coverage|ok|FAIL)" || true; \
		echo ""; \
	done

build:
	@echo "$(BLUE)🔨 Buildando módulos...$(NC)"
	@cd $(ROOT_DIR)/modules/ui_web && go build -o ../../bin/digna-server .
	@echo "$(GREEN)✅ Build concluído: bin/digna-server$(NC)"

clean:
	@echo "$(BLUE)🧹 Limpando arquivos...$(NC)"
	@rm -rf $(ROOT_DIR)/bin/ $(ROOT_DIR)/dist/
	@find $(ROOT_DIR) -name "*.db" -delete
	@find $(ROOT_DIR) -name "*.db-journal" -delete
	@find $(ROOT_DIR) -name "*.db-wal" -delete
	@go clean -cache
	@echo "$(GREEN)✅ Limpeza concluída$(NC)"

lint:
	@echo "$(BLUE)🔍 Rodando linter...$(NC)"
	@for module in $(MODULES); do \
		echo "$(YELLOW)▶ Lint em $$module...$(NC)"; \
		cd $(ROOT_DIR)/$$module && go vet ./... 2>&1 | head -20 || true; \
	done

# Gates do contrato docs/contratos/ING-00.md (metodo-ia-dev). Roda em TODOS os módulos de
# go.work (não só $(MODULES), que não cobre budget/cash_flow/accountant_dashboard/supply/pdv_ui —
# lacuna pré-existente, fora do escopo de ING-00, não corrigida aqui).
ci-check:
	@echo "$(BLUE)🔎 lint (diff contra origin/main)...$(NC)"
	@FAILED=0; \
	for mod in $(ROOT_DIR)/modules/*/; do \
		name=$$(basename $$mod); \
		echo "$(YELLOW)▶ lint: $$name$(NC)"; \
		(cd $$mod && golangci-lint run --new-from-rev=origin/main -c $(ROOT_DIR)/.golangci.yml ./...) || FAILED=1; \
	done; \
	echo "$(BLUE)🔒 scan de segredo (diff staged)...$(NC)"; \
	gitleaks protect --staged -v || FAILED=1; \
	echo "$(BLUE)🛡️  auditoria de dependências...$(NC)"; \
	for mod in $(ROOT_DIR)/modules/*/; do \
		name=$$(basename $$mod); \
		echo "$(YELLOW)▶ govulncheck: $$name$(NC)"; \
		(cd $$mod && govulncheck ./...) || FAILED=1; \
	done; \
	exit $$FAILED

# Testes rápidos (sem verbose)
test-quick:
	@echo "$(BLUE)⚡ Testes rápidos...$(NC)"
	@for module in $(MODULES); do \
		cd $(ROOT_DIR)/$$module && go test ./... 2>&1 | grep -E "(ok|FAIL)" || true; \
	done

# Inicializar empresas de teste
init:
	@echo "$(BLUE)🔧 Inicializando empresas de teste...$(NC)"
	@./init_test_companies.sh

# Executar servidor web
run:
	@echo "$(BLUE)🚀 Iniciando servidor Digna...$(NC)"
	@echo "$(YELLOW)📱 Acesse: http://localhost:8088/login$(NC)"
	@echo "$(YELLOW)👥 Empresas de teste:$(NC)"
	@echo "   • Café Digna (usuário: cafe_digna, senha: cd0123)"
	@echo "   • Queijaria Digna (usuário: queijaria_digna, senha: qd321)"
	@echo ""
	@cd modules/ui_web && go run main.go
