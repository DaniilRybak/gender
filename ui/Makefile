# Makefile для сборки приложения Определение пола цыплят

.PHONY: help build run clean test coverage jetson-build install-deps

APP_NAME = chickdb-ui
VERSION = 1.0.0
LDFLAGS = -ldflags "-X main.Version=$(VERSION)"

help:
	@echo "Определение пола цыплят на базе ИИ - Makefile"
	@echo ""
	@echo "Доступные команды:"
	@echo "  make build         - Собрать приложение"
	@echo "  make run           - Запустить приложение"
	@echo "  make clean         - Удалить бинарник"
	@echo "  make test          - Запустить тесты"
	@echo "  make coverage      - Генерировать отчёт о покрытии"
	@echo "  make jetson-build  - Собрать для NVIDIA Jetson (ARM64)"
	@echo "  make install-deps  - Установить зависимости"
	@echo ""

build:
	@echo "Сборка приложения..."
	go build -o $(APP_NAME) $(LDFLAGS) \
		main.go database.go config.go screens.go theme.go ai_connector.go
	@echo "✓ Приложение собрано: $(APP_NAME)"

run: build
	@echo "Запуск приложения..."
	./$(APP_NAME)

clean:
	@echo "Очистка..."
	rm -f $(APP_NAME)
	rm -f coverage.out coverage.html
	@echo "✓ Очистка завершена"

test:
	@echo "Запуск тестов..."
	go test -v ./...

coverage:
	@echo "Генерирование отчёта о покрытии..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Отчёт сохранён в coverage.html"
	@which open > /dev/null && open coverage.html || true

fmt:
	@echo "Форматирование кода..."
	go fmt ./...
	@echo "✓ Код отформатирован"

vet:
	@echo "Проверка кода..."
	go vet ./...
	@echo "✓ Проверка завершена"

jetson-build:
	@echo "Сборка для NVIDIA Jetson (ARM64)..."
	GOOS=linux GOARCH=arm64 go build -o $(APP_NAME)-jetson $(LDFLAGS) \
		main.go database.go config.go screens.go theme.go ai_connector.go
	@echo "✓ Приложение для Jetson собрано: $(APP_NAME)-jetson"

install-deps:
	@echo "Установка зависимостей Go..."
	go mod download
	go mod tidy
	@echo "✓ Зависимости установлены"

deps-ubuntu:
	@echo "Установка системных зависимостей (Ubuntu/Debian)..."
	sudo apt update
	sudo apt install -y \
		build-essential \
		git \
		libx11-dev \
		libxcursor-dev \
		libxrandr-dev \
		libxinerama-dev \
		libxi-dev \
		libgl1-mesa-dev \
		libglu1-mesa-dev \
		sqlite3 \
		libsqlite3-dev
	@echo "✓ Системные зависимости установлены"

deps-jetson: deps-ubuntu
	@echo "Дополнительные зависимости для Jetson..."
	@echo "✓ Jetson зависимости установлены"

all: clean fmt vet install-deps build
	@echo "✓ Полная сборка завершена"

.DEFAULT_GOAL := help
