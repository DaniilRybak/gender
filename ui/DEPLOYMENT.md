# Руководство по развёртыванию на NVIDIA Jetson

## Предварительные требования

- NVIDIA Jetson Nano / TX2 / Xavier (или новее)
- Jetson OS / Ubuntu 20.04 или 22.04
- Минимум 2GB RAM (рекомендуется 4GB)
- Минимум 5GB свободного места на диске
- Подключение к интернету
- CSI камера (для реального использования)

## Пошаговая установка

### 1. Обновление системы

```bash
sudo apt update
sudo apt upgrade -y
```

### 2. Установка Go (если не установлен)

```bash
# Проверяем версию Go
go version

# Если не установлен, скачиваем и устанавливаем для ARM64
wget https://go.dev/dl/go1.21.0.linux-arm64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-arm64.tar.gz

# Добавляем в PATH
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Проверяем установку
go version
```

### 3. Установка системных зависимостей

```bash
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
    libsqlite3-dev \
    python3 \
    python3-pip
```

### 4. Клонирование репозитория

```bash
cd /home/jetson  # или другая директория
git clone <your-repository-url> Project-poultry-gender
cd Project-poultry-gender/ui
```

### 5. Сборка приложения

```bash
# Использование Makefile (рекомендуется)
make install-deps
make jetson-build

# Или вручную
go mod download
GOOS=linux GOARCH=arm64 go build -o chickdb-ui main.go database.go config.go screens.go theme.go ai_connector.go
```

### 6. Инициализация базы данных

```bash
chmod +x init-db.sh
./init-db.sh
```

### 7. Запуск приложения

```bash
# Убедитесь, что DISPLAY установлен
export DISPLAY=:0

# Запуск приложения
./chickdb-ui
```

## Автоматический запуск при загрузке

### Вариант 1: systemd сервис

Создайте файл `/etc/systemd/system/chickdb.service`:

```ini
[Unit]
Description=Chick Gender Detection AI Application
After=network.target display-manager.service

[Service]
Type=simple
User=jetson
WorkingDirectory=/home/jetson/Project-poultry-gender/ui
Environment="DISPLAY=:0"
Environment="XAUTHORITY=/home/jetson/.Xauthority"
ExecStart=/home/jetson/Project-poultry-gender/ui/chickdb-ui
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Активация:

```bash
sudo systemctl daemon-reload
sudo systemctl enable chickdb.service
sudo systemctl start chickdb.service

# Проверка статуса
sudo systemctl status chickdb.service
```

### Вариант 2: Автозагрузка через .xinitrc

Добавьте в `~/.xinitrc`:

```bash
/home/jetson/Project-poultry-gender/ui/chickdb-ui &
```

## Работа с камерой CSI

### Активация камеры

```bash
# Проверка подключения камеры
ls -la /dev/video*

# Тестирование камеры (если установлен gStreamer)
gst-launch-1.0 nvarguscamerasrc ! 'video/x-raw(memory:NVMM), width=1280, height=720' ! \
    nvvidconv ! 'video/x-raw, format=BGRx' ! \
    xvimagesink -e
```

### Интеграция с приложением

В `camera.go` реализуйте функцию `getFrameFromCamera()` с использованием:

```go
// Использование gStreamer через os/exec
cmd := exec.Command("gst-launch-1.0", "nvarguscamerasrc", "!", ...)

// Или использование GigE Vision камеры
// Или USB камеры через V4L2
```

## Оптимизация производительности

### 1. Настройка Jetson

```bash
# Установка максимальной производительности
sudo /usr/sbin/nvpmodel -m 0

# Максимизация GPU частоты
sudo jetson_clocks
```

### 2. Оптимизация памяти

```bash
# Увеличение swap памяти
sudo fallocate -l 4G /swapfile
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
```

## Подключение модуля ИИ

### Запуск Python сервера ИИ

```bash
# В отдельном терминале
python3 ui/ai_server_example.py --host 0.0.0.0 --port 5000

# С логированием
python3 ui/ai_server_example.py --host 0.0.0.0 --port 5000 --debug > ai_server.log 2>&1 &
```

### Настройка в приложении

1. Откройте приложение
2. Перейдите в Настройки (⚙️)
3. Установите IP: 127.0.0.1 (или IP сервера)
4. Установите Порт: 5000
5. Сохраните

## Резервное копирование

### Автоматическое резервное копирование

```bash
#!/bin/bash
# backup.sh - скрипт резервного копирования

BACKUP_DIR="/backup/chickdb"
DB_DIR="$HOME/.chickdb"
DATE=$(date +%Y-%m-%d_%H-%M-%S)

mkdir -p "$BACKUP_DIR"
cp -r "$DB_DIR" "$BACKUP_DIR/chickdb_$DATE"

# Удаляем старые резервные копии (старше 30 дней)
find "$BACKUP_DIR" -type d -mtime +30 -exec rm -rf {} \;

echo "Резервная копия создана: $BACKUP_DIR/chickdb_$DATE"
```

Добавьте в crontab для автоматического запуска:

```bash
crontab -e

# Запуск ежедневно в 2:00 AM
0 2 * * * /home/jetson/backup.sh
```

## Отладка

### Логирование

```bash
# Запуск с перенаправлением логов
./chickdb-ui > /tmp/chickdb.log 2>&1 &

# Просмотр логов в реальном времени
tail -f /tmp/chickdb.log
```

### Проверка соединения с сокетом

```bash
# Проверка доступности порта
netstat -tlnp | grep 5000

# Тестирование соединения
telnet 127.0.0.1 5000
```

### Отладка базы данных

```bash
# Открытие БД в sqlite3
sqlite3 ~/.chickdb/chickdb.sqlite

# Просмотр таблиц
.tables

# Просмотр содержимого классификаций
SELECT * FROM Classifications ORDER BY Timestamp DESC LIMIT 10;

# Выход
.quit
```

## Проблемы и решения

### Проблема: "DISPLAY not set"

```bash
export DISPLAY=:0
./chickdb-ui
```

### Проблема: "Permission denied"

```bash
chmod +x chickdb-ui
chmod +x init-db.sh
```

### Проблема: "Cannot access camera"

```bash
# Проверка прав доступа к устройству видео
ls -la /dev/video*

# Добавление пользователя в группу видео
sudo usermod -a -G video $USER
newgrp video
```

### Проблема: "Out of memory"

```bash
# Увеличение swap
sudo fallocate -l 8G /swapfile
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
```

## Мониторинг

### Скрипт мониторинга системы

```bash
#!/bin/bash
# monitor.sh

while true; do
    clear
    echo "=== Мониторинг системы Jetson ==="
    echo ""
    echo "Процессоры (CPU):"
    cat /proc/cpuinfo | grep "cpu MHz" | head -4
    echo ""
    echo "Память (RAM):"
    free -h
    echo ""
    echo "Тепература (GPU):"
    cat /sys/devices/virtual/thermal/thermal_zone1/temp | awk '{print $1/1000}'
    echo ""
    echo "Процессы Go:"
    ps aux | grep -i chickdb | grep -v grep
    echo ""
    sleep 5
done
```

## Дополнительные ресурсы

- [NVIDIA Jetson Documentation](https://developer.nvidia.com/embedded/learn/get-started-jetson-nano)
- [Fyne Documentation](https://docs.fyne.io/)
- [Go Documentation](https://golang.org/doc/)
- [SQLite Documentation](https://www.sqlite.org/docs.html)

## Поддержка

Для вопросов и проблем обратитесь в техническую поддержку.
