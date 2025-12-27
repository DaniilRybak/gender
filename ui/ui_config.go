package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"jetson-chick-sexing/domain"
	cfg "jetson-chick-sexing/internal/config"
)

// UIConfig оборачивает domain.Config с дополнительными UI-специфичными методами
type UIConfig struct {
	*domain.Config
	BackupEnabled bool
	configPath    string
}

// NewUIConfig создаёт новый UIConfig из основной конфигурации
func NewUIConfig() (*UIConfig, error) {
	baseConfig, err := cfg.Get()
	if err != nil {
		return nil, err
	}

	if err := baseConfig.Validate(); err != nil {
		return nil, err
	}

	homeDir, _ := os.UserHomeDir()
	configPath := filepath.Join(homeDir, ".chickdb", "config.json")

	return &UIConfig{
		Config:        baseConfig,
		BackupEnabled: true,
		configPath:    configPath,
	}, nil
}

// SetSocket обновляет IP и порт
func (u *UIConfig) SetSocket(ip string, port int) {
	u.SocketHost = ip
	u.SocketPort = port
}

// GetSocketIP возвращает IP адрес (для совместимости с экранами)
func (u *UIConfig) GetSocketIP() string {
	return u.SocketHost
}

// SetSocketIP устанавливает IP адрес (для совместимости с экранами)
func (u *UIConfig) SetSocketIP(ip string) {
	u.SocketHost = ip
}

// SetDatabasePath обновляет путь к БД
func (u *UIConfig) SetDatabasePath(path string) {
	u.DBPath = path
}

// SetBackupEnabled устанавливает флаг резервного копирования
func (u *UIConfig) SetBackupEnabled(enabled bool) {
	u.BackupEnabled = enabled
}

// Save сохраняет конфигурацию в JSON файл
func (u *UIConfig) Save() error {
	// Сначала сохраняем через основной модуль
	if err := cfg.Save(u.Config); err != nil {
		return err
	}

	// Дополнительно сохраняем UI-специфичные параметры
	data := map[string]interface{}{
		"socket_host":    u.SocketHost,
		"socket_port":    u.SocketPort,
		"db_path":        u.DBPath,
		"username":       u.Username,
		"backup_enabled": u.BackupEnabled,
		"use_tls":        u.UseTLS,
		"tls_ca_path":    u.TLSCAPath,
		"backup_dir":     u.BackupDir,
		"log_path":       u.LogPath,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(u.configPath, jsonData, 0644)
}
