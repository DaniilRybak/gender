package domain

import (
	"errors"
	"fmt"
)

type Config struct {
	SocketHost string `json:"socket_host"`
	SocketPort int    `json:"socket_port"`
	DBPath     string `json:"db_path"`
	Username   string `json:"username"`
	Password   string `json:"password_hash"`
	UseTLS     bool   `json:"use_tls"`
	TLSCAPath  string `json:"tls_ca_path"`
	BackupDir  string `json:"backup_dir"`
	LogPath    string `json:"log_path"`
}

func (c *Config) Address() string {
	return fmt.Sprintf("%s:%d", c.SocketHost, c.SocketPort)
}

func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}
	if c.SocketHost == "" {
		return errors.New("socket host is empty")
	}
	if c.SocketPort <= 0 || c.SocketPort > 65535 {
		return errors.New("socket port out of range")
	}
	if c.DBPath == "" {
		return errors.New("db path is empty")
	}
	if c.UseTLS && c.TLSCAPath == "" {
		return errors.New("tls ca path is empty while tls enabled")
	}
	return nil
}
