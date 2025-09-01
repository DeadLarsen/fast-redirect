.PHONY: help build run test clean docker-build docker-run docker-stop benchmark generate-redirects

# Переменные
BINARY_NAME=fast-redirect
DOCKER_IMAGE=fast-redirect
DOCKER_CONTAINER=fast-redirect-container
PORT=8080

help: ## Показать справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Собрать приложение
	@echo "Сборка приложения..."
	go build -o $(BINARY_NAME) .

run: build ## Запустить приложение
	@echo "Запуск приложения на порту $(PORT)..."
	./$(BINARY_NAME) -port $(PORT)

test: ## Запустить тесты
	@echo "Запуск тестов..."
	go test -v ./...

clean: ## Очистить собранные файлы
	@echo "Очистка..."
	rm -f $(BINARY_NAME)
	rm -f generated_redirects.go
	go clean

docker-build: ## Собрать Docker образ
	@echo "Сборка Docker образа..."
	docker build -t $(DOCKER_IMAGE) .

docker-run: docker-build ## Запустить в Docker
	@echo "Запуск в Docker на порту $(PORT)..."
	docker run -d --name $(DOCKER_CONTAINER) -p $(PORT):8080 $(DOCKER_IMAGE)

docker-stop: ## Остановить Docker контейнер
	@echo "Остановка Docker контейнера..."
	docker stop $(DOCKER_CONTAINER) || true
	docker rm $(DOCKER_CONTAINER) || true

docker-compose-up: ## Запустить с Docker Compose
	@echo "Запуск с Docker Compose..."
	docker-compose up -d

docker-compose-down: ## Остановить Docker Compose
	@echo "Остановка Docker Compose..."
	docker-compose down

benchmark: ## Запустить тест производительности
	@echo "Запуск теста производительности..."
	go run benchmark.go

generate-redirects: ## Сгенерировать Go код с редиректами
	@if [ -z "$(FILE)" ]; then \
		echo "Укажите файл с редиректами: make generate-redirects FILE=redirects.txt"; \
		exit 1; \
	fi
	@echo "Генерация Go кода с редиректами из $(FILE)..."
	go run generate_redirects.go $(FILE)

install-deps: ## Установить зависимости
	@echo "Установка зависимостей..."
	go mod download

dev: ## Запуск в режиме разработки
	@echo "Запуск в режиме разработки..."
	gin --appPort $(PORT) --port 3000 --build ./main.go

lint: ## Проверка кода линтером
	@echo "Проверка кода..."
	golangci-lint run

format: ## Форматирование кода
	@echo "Форматирование кода..."
	go fmt ./...
	go vet ./...

# Команды для продакшена
prod-build: ## Сборка для продакшена
	@echo "Сборка для продакшена..."
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o $(BINARY_NAME) .

prod-run: prod-build ## Запуск для продакшена
	@echo "Запуск для продакшена..."
	./$(BINARY_NAME) -port $(PORT)

# Команды для мониторинга
status: ## Показать статус сервиса
	@echo "Проверка статуса сервиса..."
	@curl -s http://localhost:$(PORT)/health | jq . || echo "Сервис не отвечает"

stats: ## Показать статистику
	@echo "Статистика сервиса..."
	@curl -s http://localhost:$(PORT)/stats | jq . || echo "Сервис не отвечает"

logs: ## Показать логи Docker контейнера
	@echo "Логи Docker контейнера..."
	docker logs -f $(DOCKER_CONTAINER) || echo "Контейнер не найден"

# Команды для масштабирования
scale: ## Масштабировать сервис
	@if [ -z "$(REPLICAS)" ]; then \
		echo "Укажите количество реплик: make scale REPLICAS=3"; \
		exit 1; \
	fi
	@echo "Масштабирование до $(REPLICAS) реплик..."
	docker-compose up -d --scale fast-redirect=$(REPLICAS)

# Команды для обновления
update: ## Обновить редиректы без перезапуска
	@echo "Обновление редиректов..."
	@if [ -f "redirects.txt" ]; then \
		make generate-redirects FILE=redirects.txt; \
		echo "Редиректы обновлены. Перезапустите сервис для применения изменений."; \
	else \
		echo "Файл redirects.txt не найден"; \
	fi

# Команды для резервного копирования
backup: ## Создать резервную копию конфигурации
	@echo "Создание резервной копии..."
	@if [ -f "config.yaml" ]; then \
		cp config.yaml config.yaml.backup.$(shell date +%Y%m%d_%H%M%S); \
		echo "Резервная копия создана"; \
	else \
		echo "Файл config.yaml не найден"; \
	fi

restore: ## Восстановить конфигурацию из резервной копии
	@echo "Восстановление конфигурации..."
	@ls -la config.yaml.backup.* 2>/dev/null || (echo "Резервные копии не найдены" && exit 1)
	@echo "Доступные резервные копии:"
	@ls -la config.yaml.backup.*
	@echo "Укажите файл для восстановления: make restore FILE=config.yaml.backup.YYYYMMDD_HHMMSS"
