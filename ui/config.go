package main

import (
	"encoding/json"
	"io/ioutil"
	"log"
)

// Config содержит конфигурацию приложения
type Config struct {
	filePath      string
	SocketIP      string `json:"socket_ip"`
	SocketPort    int    `json:"socket_port"`
	DatabasePath  string `json:"database_path"`
	VideoWidth    int    `json:"video_width"`
	VideoHeight   int    `json:"video_height"`
	BackupEnabled bool   `json:"backup_enabled"`
}

// NewConfig создаёт новую конфигурацию с значениями по умолчанию
func NewConfig(filePath string) *Config {
	return &Config{
		filePath:      filePath,
		SocketIP:      "127.0.0.1",
		SocketPort:    5000,
		DatabasePath:  "chickdb.sqlite",
		VideoWidth:    640,
		VideoHeight:   480,
		BackupEnabled: true,
	}
}

// Load загружает конфигурацию из файла
func (c *Config) Load() error {
	data, err := ioutil.ReadFile(c.filePath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, c)
}

// Save сохраняет конфигурацию в файл
func (c *Config) Save() error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(c.filePath, data, 0644)
}

// GetSocketAddress возвращает адрес сокета в формате IP:Port
func (c *Config) GetSocketAddress() string {
	return c.SocketIP + ":" + string(rune(c.SocketPort))
}

// SetSocket устанавливает IP и порт сокета
func (c *Config) SetSocket(ip string, port int) error {
	c.SocketIP = ip
	c.SocketPort = port
	return c.Save()
}

// SetDatabasePath устанавливает путь к БД
func (c *Config) SetDatabasePath(path string) error {
	c.DatabasePath = path
	return c.Save()
}

// SetVideoResolution устанавливает разрешение видео
func (c *Config) SetVideoResolution(width, height int) error {
	c.VideoWidth = width
	c.VideoHeight = height
	return c.Save()
}

// SetBackupEnabled устанавливает флаг резервного копирования
func (c *Config) SetBackupEnabled(enabled bool) error {
	c.BackupEnabled = enabled
	return c.Save()
}

// LogConfig выводит конфигурацию в лог
func (c *Config) LogConfig() {
	log.Printf("Конфигурация приложения:")
	log.Printf("  Сокет: %s:%d", c.SocketIP, c.SocketPort)
	log.Printf("  БД: %s", c.DatabasePath)
	log.Printf("  Видео: %dx%d", c.VideoWidth, c.VideoHeight)
	log.Printf("  Резервное копирование: %v", c.BackupEnabled)
}
