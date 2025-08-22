# Arcadia Grants - Makefile
# Команды для разработки и деплоя

.PHONY: help build run test clean docker-build docker-run docker-stop migrate contracts-compile contracts-deploy

# Переменные
APP_NAME = arcadia-grants
VERSION = 1.0.0
DOCKER_REGISTRY = registry.veles-empire.com

# Цвета для вывода
GREEN = \033[0;32m
YELLOW = \033[1;33m
RED = \033[0;31m
NC = \033[0m # No Color

help: ## Показать справку по командам
	@echo "$(GREEN)Arcadia Grants - Команды разработки$(NC)"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "$(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

# =============================================================================
# РАЗРАБОТКА
# =============================================================================

dev-setup: ## Настройка окружения разработки
	@echo "$(GREEN)Настройка окружения разработки...$(NC)"
	@cd backend && go mod tidy
	@cd frontend && npm install
	@cd contracts && npm install
	@echo "$(GREEN)Окружение готово!$(NC)"

dev-run: ## Запуск в режиме разработки
	@echo "$(GREEN)Запуск в режиме разработки...$(NC)"
	@docker-compose up -d postgres redis
	@sleep 5
	@cd backend && go run cmd/api/main.go &
	@cd frontend && npm run dev &
	@echo "$(GREEN)Сервисы запущены!$(NC)"
	@echo "$(YELLOW)API: http://localhost:8080$(NC)"
	@echo "$(YELLOW)Frontend: http://localhost:3000$(NC)"

dev-stop: ## Остановка режима разработки
	@echo "$(RED)Остановка сервисов...$(NC)"
	@pkill -f "go run cmd/api/main.go" || true
	@pkill -f "npm run dev" || true
	@docker-compose down
	@echo "$(GREEN)Сервисы остановлены!$(NC)"

# =============================================================================
# БИЛД И ТЕСТИРОВАНИЕ
# =============================================================================

build: ## Сборка всех компонентов
	@echo "$(GREEN)Сборка проекта...$(NC)"
	@cd backend && go build -o bin/api cmd/api/main.go
	@cd frontend && npm run build
	@echo "$(GREEN)Сборка завершена!$(NC)"

test: ## Запуск тестов
	@echo "$(GREEN)Запуск тестов...$(NC)"
	@cd backend && go test ./...
	@cd frontend && npm test
	@cd contracts && npm test
	@echo "$(GREEN)Тесты завершены!$(NC)"

test-coverage: ## Запуск тестов с покрытием
	@echo "$(GREEN)Запуск тестов с покрытием...$(NC)"
	@cd backend && go test -coverprofile=coverage.out ./...
	@cd backend && go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Отчет о покрытии создан: coverage.html$(NC)"

# =============================================================================
# DOCKER
# =============================================================================

docker-build: ## Сборка Docker образов
	@echo "$(GREEN)Сборка Docker образов...$(NC)"
	@docker-compose build
	@echo "$(GREEN)Docker образы собраны!$(NC)"

docker-run: ## Запуск через Docker Compose
	@echo "$(GREEN)Запуск через Docker Compose...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)Сервисы запущены!$(NC)"
	@echo "$(YELLOW)API: http://localhost:8080$(NC)"
	@echo "$(YELLOW)Frontend: http://localhost:3000$(NC)"
	@echo "$(YELLOW)Grafana: http://localhost:3001$(NC)"
	@echo "$(YELLOW)Prometheus: http://localhost:9090$(NC)"

docker-stop: ## Остановка Docker сервисов
	@echo "$(RED)Остановка Docker сервисов...$(NC)"
	@docker-compose down
	@echo "$(GREEN)Сервисы остановлены!$(NC)"

docker-logs: ## Просмотр логов Docker
	@docker-compose logs -f

docker-clean: ## Очистка Docker ресурсов
	@echo "$(RED)Очистка Docker ресурсов...$(NC)"
	@docker-compose down -v --remove-orphans
	@docker system prune -f
	@echo "$(GREEN)Очистка завершена!$(NC)"

# =============================================================================
# БАЗА ДАННЫХ
# =============================================================================

db-migrate: ## Запуск миграций базы данных
	@echo "$(GREEN)Запуск миграций...$(NC)"
	@cd backend && go run cmd/migrate/main.go
	@echo "$(GREEN)Миграции завершены!$(NC)"

db-reset: ## Сброс базы данных
	@echo "$(RED)Сброс базы данных...$(NC)"
	@docker-compose down -v
	@docker-compose up -d postgres
	@sleep 10
	@make db-migrate
	@echo "$(GREEN)База данных сброшена!$(NC)"

db-seed: ## Заполнение базы тестовыми данными
	@echo "$(GREEN)Заполнение тестовыми данными...$(NC)"
	@cd backend && go run cmd/seed/main.go
	@echo "$(GREEN)Тестовые данные добавлены!$(NC)"

# =============================================================================
# СМАРТ-КОНТРАКТЫ
# =============================================================================

contracts-compile: ## Компиляция смарт-контрактов
	@echo "$(GREEN)Компиляция смарт-контрактов...$(NC)"
	@cd contracts && npx hardhat compile
	@echo "$(GREEN)Контракты скомпилированы!$(NC)"

contracts-test: ## Тестирование смарт-контрактов
	@echo "$(GREEN)Тестирование смарт-контрактов...$(NC)"
	@cd contracts && npx hardhat test
	@echo "$(GREEN)Тесты контрактов завершены!$(NC)"

contracts-deploy-local: ## Деплой контрактов в локальную сеть
	@echo "$(GREEN)Деплой в локальную сеть...$(NC)"
	@cd contracts && npx hardhat run scripts/deploy.js --network localhost
	@echo "$(GREEN)Контракты задеплоены!$(NC)"

contracts-deploy-testnet: ## Деплой контрактов в тестнет
	@echo "$(GREEN)Деплой в тестнет...$(NC)"
	@cd contracts && npx hardhat run scripts/deploy.js --network testnet
	@echo "$(GREEN)Контракты задеплоены в тестнет!$(NC)"

contracts-deploy-mainnet: ## Деплой контрактов в мейннет
	@echo "$(RED)Деплой в мейннет...$(NC)"
	@read -p "Вы уверены? (y/N): " confirm && [ "$$confirm" = "y" ] || exit 1
	@cd contracts && npx hardhat run scripts/deploy.js --network mainnet
	@echo "$(GREEN)Контракты задеплоены в мейннет!$(NC)"

# =============================================================================
# МОНИТОРИНГ
# =============================================================================

monitoring-start: ## Запуск мониторинга
	@echo "$(GREEN)Запуск мониторинга...$(NC)"
	@docker-compose up -d prometheus grafana loki promtail
	@echo "$(GREEN)Мониторинг запущен!$(NC)"
	@echo "$(YELLOW)Grafana: http://localhost:3001 (admin/admin)$(NC)"
	@echo "$(YELLOW)Prometheus: http://localhost:9090$(NC)"

monitoring-stop: ## Остановка мониторинга
	@echo "$(RED)Остановка мониторинга...$(NC)"
	@docker-compose stop prometheus grafana loki promtail
	@echo "$(GREEN)Мониторинг остановлен!$(NC)"

# =============================================================================
# ДЕПЛОЙ
# =============================================================================

deploy-staging: ## Деплой в staging окружение
	@echo "$(GREEN)Деплой в staging...$(NC)"
	@docker build -t $(DOCKER_REGISTRY)/$(APP_NAME):staging .
	@docker push $(DOCKER_REGISTRY)/$(APP_NAME):staging
	@echo "$(GREEN)Деплой в staging завершен!$(NC)"

deploy-production: ## Деплой в production окружение
	@echo "$(RED)Деплой в production...$(NC)"
	@read -p "Вы уверены? (y/N): " confirm && [ "$$confirm" = "y" ] || exit 1
	@docker build -t $(DOCKER_REGISTRY)/$(APP_NAME):$(VERSION) .
	@docker push $(DOCKER_REGISTRY)/$(APP_NAME):$(VERSION)
	@echo "$(GREEN)Деплой в production завершен!$(NC)"

# =============================================================================
# УТИЛИТЫ
# =============================================================================

clean: ## Очистка временных файлов
	@echo "$(GREEN)Очистка временных файлов...$(NC)"
	@rm -rf backend/bin
	@rm -rf frontend/.next
	@rm -rf frontend/node_modules
	@rm -rf contracts/artifacts
	@rm -rf contracts/cache
	@rm -rf contracts/typechain-types
	@echo "$(GREEN)Очистка завершена!$(NC)"

lint: ## Проверка кода линтером
	@echo "$(GREEN)Проверка кода...$(NC)"
	@cd backend && golangci-lint run
	@cd frontend && npm run lint
	@echo "$(GREEN)Проверка завершена!$(NC)"

format: ## Форматирование кода
	@echo "$(GREEN)Форматирование кода...$(NC)"
	@cd backend && go fmt ./...
	@cd frontend && npm run format
	@echo "$(GREEN)Форматирование завершено!$(NC)"

security-scan: ## Сканирование безопасности
	@echo "$(GREEN)Сканирование безопасности...$(NC)"
	@docker run --rm -v $(PWD):/app aquasec/trivy fs /app
	@echo "$(GREEN)Сканирование завершено!$(NC)"

# =============================================================================
# ДОКУМЕНТАЦИЯ
# =============================================================================

docs-generate: ## Генерация документации
	@echo "$(GREEN)Генерация документации...$(NC)"
	@cd backend && swag init -g cmd/api/main.go
	@cd frontend && npm run docs
	@echo "$(GREEN)Документация сгенерирована!$(NC)"

docs-serve: ## Запуск документации
	@echo "$(GREEN)Запуск документации...$(NC)"
	@cd docs && python -m http.server 8000
	@echo "$(YELLOW)Документация доступна: http://localhost:8000$(NC)"

# =============================================================================
# РЕЗЕРВНОЕ КОПИРОВАНИЕ
# =============================================================================

backup-create: ## Создание резервной копии
	@echo "$(GREEN)Создание резервной копии...$(NC)"
	@docker-compose exec postgres pg_dump -U arcadia_grants arcadia_grants > backup_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "$(GREEN)Резервная копия создана!$(NC)"

backup-restore: ## Восстановление из резервной копии
	@echo "$(RED)Восстановление из резервной копии...$(NC)"
	@read -p "Введите имя файла резервной копии: " backup_file && \
	docker-compose exec -T postgres psql -U arcadia_grants arcadia_grants < $$backup_file
	@echo "$(GREEN)Восстановление завершено!$(NC)"

# =============================================================================
# СТАТУС
# =============================================================================

status: ## Показать статус сервисов
	@echo "$(GREEN)Статус сервисов:$(NC)"
	@docker-compose ps
	@echo ""
	@echo "$(GREEN)Использование ресурсов:$(NC)"
	@docker stats --no-stream --format "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}"

# =============================================================================
# ЭКСПОРТ/ИМПОРТ
# =============================================================================

export-env: ## Экспорт переменных окружения
	@echo "$(GREEN)Экспорт переменных окружения...$(NC)"
	@cp .env.example .env
	@echo "$(GREEN)Файл .env создан из .env.example$(NC)"

import-env: ## Импорт переменных окружения
	@echo "$(GREEN)Импорт переменных окружения...$(NC)"
	@if [ -f .env ]; then \
		export $$(cat .env | xargs); \
		echo "$(GREEN)Переменные окружения импортированы!$(NC)"; \
	else \
		echo "$(RED)Файл .env не найден!$(NC)"; \
		exit 1; \
	fi
