package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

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

	if err := setupLogging(config.LogPath); err != nil {
		log.Printf("не удалось настроить логирование: %v", err)
	}

	// Инициализация базы данных
	var dbErr error
	Database, dbErr = db.NewDB(config.DBPath)
	if dbErr != nil {
		log.Fatalf("Не удалось инициализировать базу данных: %v", dbErr)
	}
	defer Database.Close()

	// Планируем резервное копирование с проверкой восстановления
	if config.BackupEnabled {
		startBackupScheduler(Database, config.BackupDir)
	}

	// Инициализация приложения Fyne
	app := NewFyneApp()
	app.Run()
}

// startBackupScheduler запускает ежедневный бэкап с проверкой.
func startBackupScheduler(store *db.DB, destDir string) {
	if store == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			path, err := store.Backup(destDir)
			if err != nil {
				log.Printf("backup failed: %v", err)
			} else {
				log.Printf("backup created: %s", path)
			}
			<-ticker.C
		}
	}()
}

// setupLogging настраивает лог-файл с простой ротацией по размеру (5 МБ).
func setupLogging(logPath string) error {
	if logPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return err
	}

	rotateIfLarge := func(path string) error {
		info, err := os.Stat(path)
		if err != nil {
			return nil
		}
		if info.Size() < 5*1024*1024 {
			return nil
		}
		rotated := path + "." + time.Now().Format("20060102-150405")
		return os.Rename(path, rotated)
	}

	_ = rotateIfLarge(logPath)

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	log.SetOutput(f)
	return nil
}
