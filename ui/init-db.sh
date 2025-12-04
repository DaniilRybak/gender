#!/bin/bash
# Скрипт инициализации базы данных для приложения Определение пола цыплят

set -e

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Определяем пути
DB_DIR="$HOME/.chickdb"
DB_FILE="$DB_DIR/chickdb.sqlite"

echo -e "${YELLOW}Инициализация базы данных Определение пола цыплят${NC}"
echo ""

# Проверяем, установлена ли sqlite3
if ! command -v sqlite3 &> /dev/null; then
    echo -e "${RED}✗ sqlite3 не установлен${NC}"
    echo "Установите: sudo apt install sqlite3"
    exit 1
fi

# Создаём директорию если её нет
if [ ! -d "$DB_DIR" ]; then
    echo "Создание директории: $DB_DIR"
    mkdir -p "$DB_DIR"
    echo -e "${GREEN}✓ Директория создана${NC}"
fi

# Создаём/инициализируем БД
if [ -f "$DB_FILE" ]; then
    echo -e "${YELLOW}⚠ База данных уже существует: $DB_FILE${NC}"
    read -p "Перезаписать? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Отмена."
        exit 0
    fi
    rm "$DB_FILE"
fi

echo "Создание таблиц базы данных..."

sqlite3 "$DB_FILE" << 'EOF'
-- Создание таблицы Users (пользователи для авторизации)
CREATE TABLE IF NOT EXISTS Users (
    UserID INTEGER PRIMARY KEY AUTOINCREMENT,
    Username TEXT NOT NULL UNIQUE,
    PasswordHash TEXT NOT NULL
);

-- Создание таблицы Sessions (сессии работы приложения)
CREATE TABLE IF NOT EXISTS Sessions (
    SessionID INTEGER PRIMARY KEY AUTOINCREMENT,
    UserID INTEGER NOT NULL,
    StartTime DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    EndTime DATETIME,
    FOREIGN KEY (UserID) REFERENCES Users(UserID) ON DELETE CASCADE
);

-- Создание таблицы Images (изображения с камеры)
CREATE TABLE IF NOT EXISTS Images (
    ImageID INTEGER PRIMARY KEY AUTOINCREMENT,
    Path TEXT NOT NULL,
    UploadDate DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Создание таблицы Classifications (результаты классификации ИИ)
CREATE TABLE IF NOT EXISTS Classifications (
    ClassificationID INTEGER PRIMARY KEY AUTOINCREMENT,
    SessionID INTEGER NOT NULL,
    ImageID INTEGER,
    Gender TEXT NOT NULL CHECK (Gender IN ('male', 'female')),
    Probability REAL NOT NULL CHECK (Probability BETWEEN 0.0 AND 1.0),
    Timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (SessionID) REFERENCES Sessions(SessionID) ON DELETE CASCADE,
    FOREIGN KEY (ImageID) REFERENCES Images(ImageID) ON DELETE SET NULL
);

-- Создание индексов для оптимизации запросов
CREATE INDEX IF NOT EXISTS idx_session_id ON Classifications(SessionID);
CREATE INDEX IF NOT EXISTS idx_timestamp ON Classifications(Timestamp);
CREATE INDEX IF NOT EXISTS idx_gender ON Classifications(Gender);

-- Создание триггера для автоматического обновления EndTime сессии
CREATE TRIGGER IF NOT EXISTS UpdateSessionEndTime
AFTER INSERT ON Classifications
FOR EACH ROW
BEGIN
    UPDATE Sessions
    SET EndTime = CURRENT_TIMESTAMP
    WHERE SessionID = NEW.SessionID AND EndTime IS NULL;
END;

-- Вставляем пользователя admin с паролем admin (SHA256 hash)
-- Хеш 'admin': e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
INSERT INTO Users (Username, PasswordHash) VALUES 
    ('admin', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855');

EOF

# Проверяем, была ли БД создана успешно
if [ -f "$DB_FILE" ]; then
    echo -e "${GREEN}✓ База данных инициализирована: $DB_FILE${NC}"
    
    # Выводим информацию о таблицах
    echo ""
    echo "Таблицы в базе данных:"
    sqlite3 "$DB_FILE" ".tables"
    
    echo ""
    echo -e "${GREEN}✓ Инициализация завершена успешно${NC}"
    echo ""
    echo "Учётные данные по умолчанию:"
    echo "  Пользователь: admin"
    echo "  Пароль: admin"
    echo ""
    echo "Путь к БД: $DB_FILE"
else
    echo -e "${RED}✗ Не удалось создать базу данных${NC}"
    exit 1
fi
