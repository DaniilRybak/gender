# Определение пола цыплят на базе ИИ - Графический интерфейс

Полнофункциональное приложение на Go с использованием Fyne для определения пола цыплят с помощью нейронной сети на NVIDIA Jetson.

## Структура проекта

```
ui/
├── main.go              # Точка входа приложения
├── database.go          # Работа с SQLite БД
├── config.go            # Управление конфигурацией
├── screens.go           # Все UI экраны
├── theme.go             # Кастомная тема Fyne
├── ai_connector.go      # Коннектор к Python-модулю ИИ
├── go.mod              # Зависимости
└── go.sum              # Хеши зависимостей
```

## Основные возможности

### 1. Авторизация
- Окно входа с проверкой учётных данных
- Учётные данные по умолчанию: `admin`/`admin`
- Хеширование паролей SHA256

### 2. Главный экран
- Видео с камеры CSI (заглушка)
- Отображение пола и вероятности в реальном времени
- Быстрый доступ к функциям:
  - Выбор датасета
  - Просмотр статистики
  - Просмотр отчётов
  - Карта маршрута
  - Полноэкранный просмотр видео

### 3. Управление данными
- SQLite база данных с таблицами для:
  - Пользователей
  - Сессий
  - Изображений
  - Результатов классификации
- Индексы для оптимизации запросов
- Триггеры для автоматического обновления

### 4. Отчёты и анализ
- Таблица результатов с фильтрацией
- Круговые диаграммы распределения
- Экспорт в CSV/PDF
- Печать отчётов

### 5. Настройки
- Конфигурация IP/порта сокета
- Путь к базе данных
- Резервное копирование
- Смена пароля

## Требования

- Go 1.21+
- Linux (Ubuntu, Jetson OS)
- gcc/make для компиляции
- SQLite3

## Установка зависимостей

### На NVIDIA Jetson (Ubuntu 20.04/22.04)

```bash
# Обновляем пакеты
sudo apt update && sudo apt upgrade -y

# Устанавливаем необходимые пакеты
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

# Устанавливаем Go (если не установлен)
wget https://go.dev/dl/go1.21.0.linux-arm64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-arm64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### На локальной машине (для разработки)

```bash
# macOS
brew install go sqlite3

# Ubuntu/Debian
sudo apt install -y golang-go sqlite3 libsqlite3-dev

# Fedora/RHEL
sudo dnf install -y golang sqlite-devel
```

## Сборка приложения

```bash
cd ui/

# Загружаем зависимости
go mod download

# Собираем приложение
go build -o chickdb-ui main.go database.go config.go screens.go theme.go ai_connector.go

# Или для Jetson (если нужна кросс-компиляция)
GOOS=linux GOARCH=arm64 go build -o chickdb-ui main.go database.go config.go screens.go theme.go ai_connector.go
```

## Запуск приложения

```bash
# Простой запуск
./chickdb-ui

# С логированием в файл
./chickdb-ui > app.log 2>&1 &

# С переменными окружения
DISPLAY=:0 ./chickdb-ui &
```

## Конфигурация

Конфигурация сохраняется в `~/.chickdb/config.json`:

```json
{
  "socket_ip": "127.0.0.1",
  "socket_port": 5000,
  "database_path": "chickdb.sqlite",
  "video_width": 640,
  "video_height": 480,
  "backup_enabled": true
}
```

## База данных

База данных автоматически инициализируется при первом запуске. Она находится в `~/.chickdb/chickdb.sqlite`.

### Таблицы:
- **Users** - пользователи системы
- **Sessions** - сессии работы
- **Images** - изображения с камеры
- **Classifications** - результаты классификации

## API модуля ИИ

Приложение подключается к Python-модулю ИИ через TCP сокет.

**Протокол отправки изображения:**
```
Клиент -> Сервер: IMAGE:/path/to/image.jpg\n
Сервер -> Клиент: GENDER:male PROB:0.95\n
```

**Пример сервера на Python:**
```python
import socket

server = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
server.bind(("0.0.0.0", 5000))
server.listen(1)

while True:
    conn, addr = server.accept()
    data = conn.recv(1024).decode()
    # Обработка изображения и ИИ анализ
    response = "GENDER:male PROB:0.95\n"
    conn.send(response.encode())
    conn.close()
```

## Переменные окружения

```bash
# Указать кастомный путь к конфиг файлу
export CHICKDB_CONFIG=/custom/path/config.json

# Указать уровень логирования
export CHICKDB_LOG_LEVEL=DEBUG
```

## Разработка

### Структура кода

- **main.go** - инициализация приложения
- **database.go** - CRUD операции с БД
- **config.go** - управление конфигурацией
- **screens.go** - все UI экраны и навигация
- **theme.go** - кастомизация стилей
- **ai_connector.go** - подключение к модулю ИИ

### Добавление новых экранов

```go
func (f *FyneApp) createNewScreen() fyne.CanvasObject {
    // Создание UI элементов
    title := canvas.NewText("Новый экран", color.White)
    
    // Возвращение контейнера
    return container.NewVBox(
        f.createTitleBarWithBack("home"),
        title,
    )
}

// Добавить в метод showScreen
case "new_screen":
    screen = f.createNewScreen()
```

## Тестирование

```bash
# Запуск модульных тестов
go test -v ./...

# С покрытием
go test -cover ./...

# С детальным отчётом о покрытии
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Устранение проблем

### Проблема: "cannot open display"
```bash
export DISPLAY=:0
./chickdb-ui
```

### Проблема: "permission denied"
```bash
chmod +x chickdb-ui
```

### Проблема: "database is locked"
Убедитесь, что только один процесс приложения запущен.

## Лицензия

Проприетарное ПО. Все права защищены.

## Автор

Разработано для NVIDIA Jetson платформы.
