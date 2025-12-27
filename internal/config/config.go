package config

import (
	"encoding/json"
	"os"

	"jetson-chick-sexing/domain"
)

var configPath = "config.json"
var jsonMarshalIndent = json.MarshalIndent

// Load — загружает конфиг из файла
func Load() (*domain.Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	var cfg domain.Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save — сохраняет конфиг в файл
func Save(cfg *domain.Config) error {
	return SaveAtomic(cfg)
}

// SaveAtomic writes config to a temp file and renames it to ensure atomic update
func SaveAtomic(cfg *domain.Config) error {
	data, err := jsonMarshalIndent(cfg, "", "    ")
	if err != nil {
		return err
	}
	tmp := configPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, configPath)
}

// Get — главная функция. Пытается загрузить, если не получается — создаёт дефолтный.
func Get() (*domain.Config, error) {
	cfg, err := Load()
	if err == nil {
		return cfg, nil
	}

	cfg = &domain.Config{
		SocketHost: "127.0.0.1",
		SocketPort: 5000,
		DBPath:     "poultry.db",
		Username:   "admin",
		Password:   "",
		UseTLS:     false,
		TLSCAPath:  "",
		BackupDir:  "backups",
		LogPath:    "logs/app.log",
	}

	if err := Save(cfg); err != nil {
	}

	return cfg, nil
}
