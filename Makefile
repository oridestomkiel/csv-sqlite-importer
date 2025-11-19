.PHONY: install dev build test lint run docker-build docker-run clean help

# Variáveis
PROJECT_NAME = csv-sqlite-importer
BINARY_NAME = csv-importer
DOCKER_IMAGE = $(PROJECT_NAME):latest
GO_FILES = $(shell find . -name '*.go' -not -path "./vendor/*")

help: ## Mostrar esta ajuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Instalar dependências
	@echo "📦 Instalando dependências Go..."
	@go mod download
	@go mod tidy

dev: build ## Executar em modo desenvolvimento
	@echo "🚀 Executando..."
	@./$(BINARY_NAME) --help

build: ## Compilar o projeto
	@echo "🔨 Compilando projeto..."
	@CGO_ENABLED=1 go build -o $(BINARY_NAME) ./cmd/csv-importer

test: ## Executar testes
	@echo "🧪 Executando testes..."
	@go test -v ./tests/...

lint: ## Executar linter
	@echo "🔍 Executando go vet..."
	@go vet ./...
	@echo "🔍 Executando go fmt check..."
	@test -z "$$(gofmt -l $(GO_FILES))" || (echo "Arquivos precisam de formatação:" && gofmt -l $(GO_FILES) && exit 1)

format: ## Formatar código
	@echo "✨ Formatando código..."
	@go fmt ./...

run: build ## Executar versão compilada
	@echo "▶️  Executando exemplo..."
	@echo "name,age,city" > sample.csv
	@echo "João,30,São Paulo" >> sample.csv
	@echo "Maria,25,Rio de Janeiro" >> sample.csv
	@./$(BINARY_NAME) import sample.csv --table users --database sample.db
	@echo ""
	@./$(BINARY_NAME) query "SELECT * FROM users" --database sample.db
	@rm -f sample.csv sample.db

docker-build: ## Construir imagem Docker
	@echo "🐳 Construindo imagem Docker..."
	@docker build -t $(DOCKER_IMAGE) .

docker-run: docker-build ## Executar no Docker
	@echo "🐳 Executando no Docker..."
	@mkdir -p data
	@echo "name,age,city" > data/sample.csv
	@echo "João,30,São Paulo" >> data/sample.csv
	@docker run -v $$(pwd)/data:/data $(DOCKER_IMAGE) import /data/sample.csv --table users --database /data/app.db
	@docker run -v $$(pwd)/data:/data $(DOCKER_IMAGE) query "SELECT * FROM users" --database /data/app.db

clean: ## Limpar arquivos gerados
	@echo "🧹 Limpando arquivos gerados..."
	@rm -f $(BINARY_NAME)
	@rm -f *.db
	@rm -f *.csv
	@rm -rf data/

.DEFAULT_GOAL := help
