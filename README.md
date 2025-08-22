# 🎯 Arcadia Grants - Система грантов и баунти

**Arcadia Grants** - комплексная система грантов и баунти на блокчейне Arcadia с голосованием, распределением средств с кошелька бабок и автоматизацией через интеграцию с экосистемой VELES EMPIRE.

## 🚀 Быстрый старт

### Предварительные требования

- **Docker** и **Docker Compose**
- **Node.js** 18+ (для разработки)
- **Go** 1.21+ (для разработки)
- **Git**

### 1. Клонирование репозитория

```bash
git clone https://github.com/veles-empire/arcadia-grants.git
cd arcadia-grants
```

### 2. Настройка окружения

```bash
# Копирование переменных окружения
cp env.example .env

# Редактирование переменных (опционально)
nano .env
```

### 3. Запуск через Docker Compose

```bash
# Запуск всех сервисов
make docker-run

# Или напрямую
docker-compose up -d
```

### 4. Проверка работы

- **Frontend**: http://localhost:3000
- **API**: http://localhost:8080
- **Grafana**: http://localhost:3001 (admin/admin)
- **Prometheus**: http://localhost:9090

## 🛠️ Разработка

### Настройка окружения разработки

```bash
# Установка зависимостей
make dev-setup

# Запуск в режиме разработки
make dev-run

# Остановка
make dev-stop
```

### Команды разработки

```bash
# Показать все команды
make help

# Сборка проекта
make build

# Запуск тестов
make test

# Проверка кода
make lint

# Форматирование кода
make format
```

## 📋 Функциональность

### 🎯 Основные возможности

- **Все типы грантов**: Частные, инвестиционные, распределительные
- **Система голосования**: Взвешенное голосование за гранты
- **Распределение средств**: Автоматическое распределение с кошелька бабок
- **Благотворительный фонд**: Автоматические комиссии (2.5%)
- **Интеграции**: Полная интеграция с экосистемой VELES EMPIRE

### 🔗 Интеграции с экосистемой

- **Arcadia ID**: Единая аутентификация через подпись кошельком
- **Arcadia Pay**: Платежи в ACD токенах
- **Arcadia Forge**: Интеграция с Git-платформой
- **VELES Security Suite**: Комплексная безопасность
- **Telegram**: Уведомления и боты

## 🏗️ Архитектура

### Компоненты системы

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Frontend      │    │   Backend API   │    │  Smart Contracts│
│   (React/Next)  │◄──►│   (Go/Gin)      │◄──►│   (Solidity)    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                       ┌─────────────────┐
                       │   Database      │
                       │   (PostgreSQL)  │
                       └─────────────────┘
```

### Технологический стек

- **Frontend**: React, Next.js, TypeScript, Tailwind CSS
- **Backend**: Go, Gin, GORM, PostgreSQL, Redis
- **Blockchain**: Solidity, Web3.js, Arcadia RPC
- **Infrastructure**: Docker, Kubernetes, Helm
- **Monitoring**: Prometheus, Grafana, Loki

## 📊 Смарт-контракты

### Основные контракты

1. **ArcadiaGrants.sol** - Основной контракт грантов
2. **ArcadiaDistribution.sol** - Распределение средств
3. **ArcadiaCharity.sol** - Благотворительный фонд

### Компиляция и деплой

```bash
# Компиляция контрактов
make contracts-compile

# Тестирование контрактов
make contracts-test

# Деплой в локальную сеть
make contracts-deploy-local

# Деплой в тестнет
make contracts-deploy-testnet
```

## 🐳 Docker

### Управление контейнерами

```bash
# Сборка образов
make docker-build

# Запуск сервисов
make docker-run

# Остановка сервисов
make docker-stop

# Просмотр логов
make docker-logs

# Очистка ресурсов
make docker-clean
```

### Сервисы

- **postgres**: База данных PostgreSQL
- **redis**: Кэш Redis
- **api**: Go backend API
- **frontend**: React frontend
- **nginx**: Reverse proxy
- **prometheus**: Мониторинг метрик
- **grafana**: Дашборды
- **loki**: Логирование
- **hardhat**: Локальный блокчейн

## 📈 Мониторинг

### Запуск мониторинга

```bash
# Запуск только мониторинга
make monitoring-start

# Остановка мониторинга
make monitoring-stop
```

### Доступные дашборды

- **Grafana**: http://localhost:3001 (admin/admin)
- **Prometheus**: http://localhost:9090
- **Loki**: http://localhost:3100

## 🗄️ База данных

### Управление базой данных

```bash
# Запуск миграций
make db-migrate

# Сброс базы данных
make db-reset

# Заполнение тестовыми данными
make db-seed
```

### Создание резервной копии

```bash
# Создание бэкапа
make backup-create

# Восстановление из бэкапа
make backup-restore
```

## 🔐 Безопасность

### Сканирование безопасности

```bash
# Сканирование уязвимостей
make security-scan
```

### Настройки безопасности

- **Rate Limiting**: Ограничение запросов
- **CORS**: Настройка кросс-доменных запросов
- **JWT**: Токены аутентификации
- **SSL/TLS**: Шифрование трафика
- **Input Validation**: Валидация входных данных

## 📚 Документация

### Генерация документации

```bash
# Генерация API документации
make docs-generate

# Запуск документации
make docs-serve
```

### Доступная документация

- **API Reference**: Swagger UI
- **Architecture**: Архитектурные диаграммы
- **Deployment**: Руководство по развертыванию
- **Integration**: Интеграции с экосистемой

## 🚀 Деплой

### Staging окружение

```bash
# Деплой в staging
make deploy-staging
```

### Production окружение

```bash
# Деплой в production
make deploy-production
```

## 🧪 Тестирование

### Запуск тестов

```bash
# Все тесты
make test

# Тесты с покрытием
make test-coverage

# Тесты контрактов
make contracts-test
```

## 📝 Переменные окружения

Основные переменные окружения:

```bash
# Приложение
APP_NAME=Arcadia Grants
APP_VERSION=1.0.0
APP_ENV=development

# База данных
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=arcadia_grants
DATABASE_PASSWORD=secure_password_123

# Блокчейн
BLOCKCHAIN_RPC_URL=https://api.arcadia.su
BLOCKCHAIN_CHAIN_ID=1

# Аутентификация
AUTH_JWT_SECRET=your-secret-key
AUTH_ARCADIA_ID_URL=https://id.veles-empire.com
```

## 🤝 Участие в разработке

### Процесс разработки

1. **Fork** репозитория
2. Создайте **feature branch** (`git checkout -b feature/amazing-feature`)
3. **Commit** изменения (`git commit -m 'Add amazing feature'`)
4. **Push** в branch (`git push origin feature/amazing-feature`)
5. Откройте **Pull Request**

### Стандарты кода

- **Go**: `gofmt`, `golint`, `go vet`
- **JavaScript**: ESLint, Prettier
- **Solidity**: Solhint, Prettier
- **Commits**: Conventional Commits

## 📞 Поддержка

### Каналы связи

- **Issues**: GitHub Issues
- **Discord**: VELES EMPIRE Discord
- **Email**: grants@veles-empire.com

### Полезные команды

```bash
# Статус сервисов
make status

# Просмотр логов
make docker-logs

# Очистка временных файлов
make clean
```

## 📄 Лицензия

Этот проект лицензирован под MIT License - см. файл [LICENSE](LICENSE) для деталей.

## 🙏 Благодарности

- **VELES EMPIRE Team** - за создание экосистемы
- **Arcadia Blockchain** - за блокчейн-платформу
- **OpenZeppelin** - за безопасные смарт-контракты

---

**Arcadia Grants** - создано с ❤️ командой VELES EMPIRE
