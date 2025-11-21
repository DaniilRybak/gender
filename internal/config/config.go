package config

import (
	"encoding/json"
	"os"

	"jetson-chick-sexing/domain"
)

var configPath = "config.json"
var jsonMarshalIndent = json.MarshalIndent

// Load — читает конфиг из файла. Если ошибка — возвращает её.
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
	data, err := jsonMarshalIndent(cfg, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0644)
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
	}

	if err := Save(cfg); err != nil {
	}

	return cfg, nil
}
