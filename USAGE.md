# Fast Redirect Service - Готово к использованию! 🚀

## Что мы создали

Высокопроизводительный сервис редиректов на Go, который может обрабатывать миллионы URL-адресов с минимальной задержкой.

### Основные возможности:

✅ **Высокая производительность** - обработка тысяч запросов в секунду  
✅ **Хранение в памяти** - все редиректы в RAM для максимальной скорости  
✅ **Поддержка всех HTTP статус кодов** - 301, 302, 307, 308  
✅ **Встроенный мониторинг** - статистика и health check  
✅ **Docker поддержка** - готовые образы для развертывания  
✅ **Graceful shutdown** - корректное завершение работы  
✅ **Логирование** - JSON логи для удобства парсинга  

## Структура проекта

```
fast-redirect/
├── main.go                    # Основное приложение
├── go.mod                     # Зависимости Go
├── config.yaml                # Конфигурация
├── redirects_example.txt      # Пример редиректов
├── tools/
│   ├── generate_redirects.go   # Генератор Go кода
│   ├── generate_large_redirects.go # Генератор тестовых данных
│   ├── test_app.go            # Тестирование приложения
│   └── benchmark.go           # Тест производительности
├── Dockerfile                 # Docker образ
├── docker-compose.yml         # Docker Compose
├── Makefile                   # Управление проектом
└── README.md                  # Документация
```

## Быстрый старт

### 1. Запуск приложения

```bash
# Установите зависимости
go mod download

# Запустите сервис
go run main.go
```

### 2. Тестирование

```bash
# Протестируйте основные функции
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

### 3. Проверка API

```bash
# Health check
curl http://localhost:8080/health

# Статистика
curl http://localhost:8080/stats

# Тест редиректа
curl -I http://localhost:8080/old-page
```

## Добавление ваших редиректов

### Вариант 1: Использование файла

1. Создайте файл `redirects.txt`:
```
/old-page /new-page 301
/legacy /modern 301
/redirect-test https://example.com 302
```

2. Сгенерируйте Go код:
```bash
go run tools/generate_redirects.go redirects.txt
```

3. Перезапустите сервис:
```bash
go run main.go
```

### Вариант 2: Генерация тестовых данных

```bash
# Генерируем 1000 тестовых редиректов
go run tools/generate_large_redirects.go

# Создаем Go код
go run tools/generate_redirects.go large_redirects.txt

# Запускаем сервис
go run main.go
```

## Производительность

### Ожидаемые результаты:

- **2.5M редиректов в памяти**: ~512MB RAM
- **Пропускная способность**: 50,000+ запросов/сек
- **Latency**: <1ms для 95% запросов

### Тест производительности:

```bash
go run tools/benchmark.go
```

## Развертывание

### Docker

```bash
# Сборка образа
docker build -t fast-redirect .

# Запуск контейнера
docker run -p 8080:8080 fast-redirect
```

### Docker Compose

```bash
docker-compose up -d
```

### Продакшен

```bash
# Сборка для продакшена
make prod-build

# Запуск
make prod-run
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
    
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

## Мониторинг

### Health Check
```bash
curl http://localhost:8080/health
```

### Статистика
```bash
curl http://localhost:8080/stats
```

Ответ:
```json
{
  "total_redirects": 10,
  "memory_usage_mb": 0,
  "uptime": "2h30m15s",
  "timestamp": 1703123456
}
```

## Логирование

Логи выводятся в JSON формате:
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

## Управление проектом

Используйте Makefile для удобного управления:

```bash
# Показать справку
make help

# Сборка
make build

# Запуск
make run

# Docker
make docker-build
make docker-run

# Тестирование
make benchmark

# Очистка
make clean
```

## Поддержка

Если у вас есть вопросы или проблемы:

1. Проверьте логи приложения
2. Убедитесь, что порт 8080 свободен
3. Проверьте, что файл `generated_redirects.go` создан
4. Убедитесь, что пути в редиректах корректны

## Следующие шаги

1. **Добавьте ваши редиректы** в файл `redirects.txt`
2. **Настройте мониторинг** (Prometheus, Grafana)
3. **Настройте логирование** (ELK Stack)
4. **Добавьте SSL/TLS** для продакшена
5. **Настройте балансировку нагрузки** для высокой доступности

---

**Готово! Ваш высокопроизводительный сервис редиректов работает! 🎉**
