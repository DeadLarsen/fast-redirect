# Fast Redirect Service

[![CI](https://github.com/your-username/fast-redirect/workflows/CI/badge.svg)](https://github.com/your-username/fast-redirect/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/your-username/fast-redirect)](https://goreportcard.com/report/github.com/your-username/fast-redirect)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Release](https://img.shields.io/github/release/your-username/fast-redirect.svg)](https://github.com/your-username/fast-redirect/releases/latest)

Высокопроизводительный сервис редиректов на Go для обработки миллионов URL-адресов.

> **English**: [README_EN.md](README_EN.md)

## Особенности

- 🚀 **Высокая производительность** - обработка тысяч запросов в секунду
- 💾 **Хранение в памяти** - все редиректы хранятся в RAM для максимальной скорости
- 🔧 **Гибкая конфигурация** - поддержка различных HTTP статус кодов (301, 302, 307, 308)
- 📊 **Мониторинг** - встроенная статистика и health check
- 🐳 **Docker поддержка** - готовые образы для развертывания
- 🔄 **Graceful shutdown** - корректное завершение работы

## Архитектура

```
[Client] → [Nginx] → [Fast Redirect Service] → [Your Application]
                    или
[Client] → [Fast Redirect Service] → [Nginx] → [Your Application]
```

## Установка и запуск

### Требования

- Go 1.21+
- Docker (опционально)

## Быстрый старт

1. **Клонируйте репозиторий:**
```bash
git clone https://github.com/your-username/fast-redirect.git
cd fast-redirect
```

2. **Установите зависимости:**
```bash
go mod download
```

3. **Запустите сервис:**
```bash
go run main.go
```

4. **Протестируйте:**
```bash
go run tools/test_app.go
```

Вы должны увидеть:
```
Testing health endpoint...
Health status: 200

Testing redirect...
Redirect status: 301
Location header: /new-page

Testing stats...
Stats status: 200

All tests completed successfully!
```

### Генерация тестовых данных

Для тестирования производительности с большим количеством редиректов:

```bash
# Генерируем 1000 тестовых редиректов
go run tools/generate_large_redirects.go

# Создаем Go код с редиректами
go run tools/generate_redirects.go large_redirects.txt

# Запускаем сервис
go run main.go
```

### Запуск с Docker

1. Соберите образ:
```bash
docker build -t fast-redirect .
```

2. Запустите контейнер:
```bash
docker run -p 8080:8080 fast-redirect
```

### Запуск с Docker Compose

```bash
docker-compose up -d
```

## Конфигурация

### Файл конфигурации (config.yaml)

```yaml
server:
  port: 8080
  read_timeout: 5s
  write_timeout: 10s
  max_header_bytes: 1048576

logging:
  level: info
  format: json

redirects:
  file: "redirects.txt"
  generate_test_data: 1000
```

### Переменные окружения

- `PORT` - порт для прослушивания (по умолчанию 8080)
- `CONFIG_FILE` - путь к файлу конфигурации

### Параметры командной строки

```bash
./fast-redirect -port 8080 -config config.yaml
```

## Формат файла редиректов

Создайте файл `redirects.txt` в следующем формате:

```
/old-page /new-page 301
/legacy /modern 301
/redirect-test https://example.com 302
/old-blog /blog 301
```

Где:
- Первая колонка - исходный URL
- Вторая колонка - целевой URL
- Третья колонка (опционально) - HTTP статус код (по умолчанию 301)

## Генерация Go кода

Для больших объемов редиректов (миллионы) используйте генератор:

```bash
go run generate_redirects.go redirects.txt
```

Это создаст файл `generated_redirects.go` с оптимизированным кодом.

## API Endpoints

### Редирект
```
GET /any-path
```
Автоматически выполняет редирект если путь найден в списке.

### Health Check
```
GET /health
```
Возвращает статус сервиса.

### Статистика
```
GET /stats
```
Возвращает статистику сервиса:
```json
{
  "total_redirects": 2500000,
  "memory_usage_mb": 512,
  "uptime": "2h30m15s",
  "timestamp": 1703123456
}
```

## Интеграция с Nginx

### Вариант 1: Fast Redirect Service перед Nginx

```nginx
upstream fast_redirect {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name example.com;
    
    location / {
        proxy_pass http://fast_redirect;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

### Вариант 2: Fast Redirect Service после Nginx

```nginx
server {
    listen 80;
    server_name example.com;
    
    # Обрабатываем редиректы через Fast Redirect Service
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
    
    # Остальные маршруты
    location /api {
        proxy_pass http://your_app;
    }
}
```

## Производительность

### Тесты производительности

```bash
# Установите wrk
go install github.com/wrk/wrk@latest

# Запустите тест
wrk -t12 -c400 -d30s http://localhost:8080/old-page
```

### Ожидаемые результаты

- **2.5M редиректов в памяти**: ~512MB RAM
- **Пропускная способность**: 50,000+ запросов/сек
- **Latency**: <1ms для 95% запросов

## Мониторинг

### Prometheus метрики

Добавьте в `main.go`:

```go
import "github.com/prometheus/client_golang/prometheus/promhttp"

// В setupRoutes()
s.router.GET("/metrics", gin.WrapH(promhttp.Handler()))
```

### Логирование

Логи выводятся в JSON формате для удобства парсинга:

```json
{
  "level": "info",
  "msg": "Redirect executed",
  "from": "/old-page",
  "to": "/new-page",
  "code": 301,
  "ip": "192.168.1.1",
  "time": "2024-01-01T12:00:00Z"
}
```

## Развертывание в продакшене

### Systemd сервис

Создайте `/etc/systemd/system/fast-redirect.service`:

```ini
[Unit]
Description=Fast Redirect Service
After=network.target

[Service]
Type=simple
User=fast-redirect
WorkingDirectory=/opt/fast-redirect
ExecStart=/opt/fast-redirect/fast-redirect
Restart=always
RestartSec=5
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
```

### Nginx конфигурация для продакшена

```nginx
upstream fast_redirect {
    server 127.0.0.1:8080 max_fails=3 fail_timeout=30s;
    keepalive 32;
}

server {
    listen 80;
    server_name example.com;
    
    # Кэширование статических файлов
    location ~* \.(css|js|png|jpg|jpeg|gif|ico|svg)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
    
    # Редиректы через Fast Redirect Service
    location / {
        proxy_pass http://fast_redirect;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Таймауты
        proxy_connect_timeout 5s;
        proxy_send_timeout 10s;
        proxy_read_timeout 10s;
        
        # Keep-alive
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }
}
```

## Troubleshooting

### Проблемы с памятью

Если сервис потребляет много памяти:

1. Проверьте количество редиректов
2. Увеличьте лимиты памяти в Docker
3. Используйте профилирование Go

### Медленная работа

1. Проверьте логи на наличие ошибок
2. Убедитесь что все редиректы загружены
3. Проверьте нагрузку на CPU

### Редиректы не работают

1. Проверьте что файл `generated_redirects.go` создан
2. Убедитесь что пути в редиректах корректны
3. Проверьте логи сервиса

## Участие в разработке

Мы приветствуем вклад в проект! Пожалуйста, ознакомьтесь с [CONTRIBUTING.md](CONTRIBUTING.md) для получения подробной информации.

### Быстрое участие

1. Сделайте fork репозитория
2. Создайте ветку для ваших изменений (`git checkout -b feature/AmazingFeature`)
3. Зафиксируйте изменения (`git commit -m 'Add some AmazingFeature'`)
4. Отправьте изменения в ветку (`git push origin feature/AmazingFeature`)
5. Создайте Pull Request

## Поддержка

- 📖 [Документация](USAGE.md)
- 🐛 [Сообщить о баге](https://github.com/your-username/fast-redirect/issues/new?template=bug_report.md)
- 💡 [Предложить улучшение](https://github.com/your-username/fast-redirect/issues/new?template=feature_request.md)
- 💬 [Обсуждения](https://github.com/your-username/fast-redirect/discussions)

## Лицензия

Этот проект лицензирован под лицензией MIT - подробности в файле [LICENSE](LICENSE).

## Авторы

- **Автор** - Создатель проекта
- Смотрите также список [участников](https://github.com/your-username/fast-redirect/contributors), которые внесли вклад в проект.

## Благодарности

- [Gin Web Framework](https://github.com/gin-gonic/gin) - для HTTP сервера
- [Logrus](https://github.com/sirupsen/logrus) - для логирования
- [Viper](https://github.com/spf13/viper) - для конфигурации

---

⭐ Если этот проект был полезен, поставьте звездочку!
