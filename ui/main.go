package main

import (
	"log"

	db "jetson-chick-sexing/internal/database"
)

// Глобальные переменные приложения
var (
	AppConfig   *UIConfig
	Database    *db.DB
	CurrentUser *db.User
	Version     string = "dev"
)

func init() {
	// Инициализация логирования
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func main() {
	// Загружаем конфигурацию
	config, err := NewUIConfig()
	if err != nil {
		log.Fatalf("Не удалось загрузить конфигурацию: %v", err)
	}
	AppConfig = config

	// Инициализация базы данных
	var dbErr error
	Database, dbErr = db.NewDB(config.DBPath)
	if dbErr != nil {
		log.Fatalf("Не удалось инициализировать базу данных: %v", dbErr)
	}
	defer Database.Close()

	// Инициализация приложения Fyne
	app := NewFyneApp()
	app.Run()
}
