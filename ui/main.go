package main

import (
	"log"
	"os"
	"path/filepath"
)

// Константы приложения
const (
	AppName    = "Определение пола цыплят на базе ИИ"
	AppVersion = "1.0.0"
	DBFileName = "chickdb.sqlite"
	ConfigFile = "config.json"
)

// Глобальные переменные приложения
var (
	AppConfig   *Config
	Database    *DB
	CurrentUser *User
)

func init() {
	// Инициализация логирования
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func main() {
	// Определяем директорию для хранения данных
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Не удалось получить домашнюю директорию: %v", err)
	}

	appDataDir := filepath.Join(homeDir, ".chickdb")
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		log.Fatalf("Не удалось создать директорию приложения: %v", err)
	}

	// Инициализация конфигурации
	configPath := filepath.Join(appDataDir, ConfigFile)
	AppConfig = NewConfig(configPath)
	if err := AppConfig.Load(); err != nil {
		log.Printf("Не удалось загрузить конфигурацию: %v, используем значения по умолчанию", err)
	}

	// Инициализация базы данных
	dbPath := filepath.Join(appDataDir, DBFileName)
	var dbErr error
	Database, dbErr = NewDB(dbPath)
	if dbErr != nil {
		log.Fatalf("Не удалось инициализировать базу данных: %v", dbErr)
	}
	defer Database.Close()

	// Инициализация приложения Fyne
	app := NewFyneApp()
	app.Run()
}
