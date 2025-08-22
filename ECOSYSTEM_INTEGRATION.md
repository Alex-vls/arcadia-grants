# arcadia-grants - Интеграция с экосистемой VELES EMPIRE

## Обзор

Система грантов и баунти, интегрированный в экосистему VELES EMPIRE. Проект использует единые стандарты аутентификации, платежей и безопасности.

## Ключевые интеграции

### Arcadia ID
- **SSO/RBAC** - единая аутентификация
- **Ролевой доступ** - admin, analyst, viewer
- **Аудит** - логирование всех действий

### Arcadia Pay
- **ACD токены** - нативная валюта
- **Smart contracts** - автоматизация платежей
- **Usage billing** - оплата по использованию
- **Webhook интеграции** - уведомления

### Arcadia Names
- **Блокчейн-домены** - децентрализованные имена
- **DNS интеграция** - с VELES DNS Intelligence
- **Верификация** - проверка подлинности

### VELES Security Suite
- **Мониторинг** - интеграция с VSS
- **Безопасность** - единые стандарты
- **Алерты** - централизованные уведомления

## Технические стандарты

### Аутентификация
```typescript
interface AuthRequest {
  wallet: string;           // Адрес кошелька
  nonce: string;           // Уникальный nonce
  signature: string;       // Подпись nonce
  timestamp: number;       // Unix timestamp
  domain: string;          // Домен приложения
}
```

### API Endpoints
```yaml
# Основные эндпоинты
api:
  - /api/v1/auth/login
  - /api/v1/auth/logout
  - /api/v1/health
  - /api/v1/metrics
```

## Конфигурация

### Переменные окружения
```bash
# Arcadia ID
ARCADIA_ID_URL=https://id.veles-empire.com
ARCADIA_ID_CLIENT_ID=arcadia_grants_client_id
ARCADIA_ID_CLIENT_SECRET=your_client_secret
ARCADIA_ID_REDIRECT_URI=https://arcadia-grants.veles-empire.com/callback

# Arcadia Pay
ARCADIA_PAY_URL=https://pay.veles-empire.com
ARCADIA_PAY_CONTRACT=0x...
ARCADIA_PAY_API_KEY=your_api_key

# VELES Security Suite
VSS_API_URL=https://vss.veles-empire.com
VSS_API_KEY=your_vss_api_key

# Мониторинг
PROMETHEUS_URL=http://prometheus:9090
GRAFANA_URL=http://grafana:3000
LOKI_URL=http://loki:3100
```

### Docker конфигурация
```yaml
version: '3.8'
services:
  arcadia-grants:
    image: registry.veles-empire.com/arcadia-grants:latest
    environment:
      - ARCADIA_ID_URL=https://id.veles-empire.com
      - ARCADIA_ID_CLIENT_ID=arcadia_grants_client_id
    networks:
      - veles-empire-network
    labels:
      - "veles-empire.project=arcadia-grants"
      - "veles-empire.version=1.0.0"

networks:
  veles-empire-network:
    external: true
```

## Разработка

### Локальная разработка
```bash
# Клонирование репозитория
git clone https://github.com/veles-empire/arcadia-grants.git
cd arcadia-grants

# Установка зависимостей
npm install

# Настройка переменных окружения
cp .env.example .env
# Редактирование .env с реальными значениями

# Запуск в режиме разработки
npm run dev

# Запуск тестов
npm test
```

## Развёртывание

### Kubernetes (Helm)
```bash
# Добавление репозитория
helm repo add veles-empire https://charts.veles-empire.com
helm repo update

# Установка
helm install arcadia-grants veles-empire/arcadia-grants \
  --namespace arcadia-grants --create-namespace \
  --set auth.oidc.clientSecret=your_real_secret

# Обновление
helm upgrade arcadia-grants veles-empire/arcadia-grants \
  --namespace arcadia-grants \
  --set image.tag=1.0.1
```

### Docker Compose
```bash
# Запуск всех сервисов
docker-compose up -d

# Проверка статуса
docker-compose ps

# Просмотр логов
docker-compose logs -f arcadia-grants

# Остановка
docker-compose down
```

## Мониторинг

### Метрики Prometheus
```yaml
# Основные метрики
arcadia_grants_requests_total{method="GET",endpoint="/api/v1/health"}
arcadia_grants_response_time_seconds{quantile="0.95"}
arcadia_grants_errors_total{type="api_error"}
```

### Дашборды Grafana
- **Overview** - общий обзор сервиса
- **Performance** - производительность
- **Errors** - ошибки и исключения
- **Business** - бизнес-метрики

### Алерты
```yaml
# Критические алерты
- alert: Arcadia-grantsServiceDown
  expr: up{job="arcadia-grants"} == 0
  for: 1m
  labels:
    severity: critical
  annotations:
    summary: "Arcadia-grants недоступен"

- alert: Arcadia-grantsHighErrorRate
  expr: rate(arcadia_grants_errors_total[5m]) > 0.1
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "Высокий процент ошибок в arcadia-grants"
```

## Поддержка

### Каналы связи
- **Slack**: #arcadia-grants
- **Email**: arcadia-grants@veles-empire.com
- **Issues**: https://github.com/veles-empire/arcadia-grants/issues
- **Documentation**: https://docs.veles-empire.com/arcadia-grants

### Документация
- **API Reference**: https://docs.veles-empire.com/arcadia-grants/api
- **User Guide**: https://docs.veles-empire.com/arcadia-grants/user-guide
- **Developer Guide**: https://docs.veles-empire.com/arcadia-grants/developer
- **Deployment Guide**: https://docs.veles-empire.com/arcadia-grants/deployment

## Next steps

1. **Интеграция с Arcadia ID** - настройка SSO
2. **Подключение Arcadia Pay** - интеграция платежей
3. **Настройка мониторинга** - подключение к VSS
4. **Документирование** - создание руководств
5. **Тестирование** - проверка интеграций

---

**Версия**: 1.0  
**Проект**: arcadia-grants  
**Дата создания**: 19 августа 2025  
**Ответственный**: VELES EMPIRE Team
