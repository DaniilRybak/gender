package config

import (
	"errors"
	"os"
	"testing"

	"jetson-chick-sexing/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGet_LoadsValidConfig(t *testing.T) {
	os.Remove("config.json")

	cfg := &domain.Config{
		SocketHost: "10.0.0.5",
		SocketPort: 8888,
		DBPath:     "test.db",
		Username:   "user",
		Password:   "",
	}
	_ = Save(cfg)

	loaded, err := Get()
	require.NoError(t, err)
	assert.Equal(t, "10.0.0.5", loaded.SocketHost)
	assert.Equal(t, 8888, loaded.SocketPort)
}

func TestGet_CreatesDefaultWhenNoFile(t *testing.T) {
	os.Remove("config.json")

	cfg, err := Get()
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", cfg.SocketHost)
	assert.Equal(t, 5000, cfg.SocketPort)
	assert.FileExists(t, "config.json")

	os.Remove("config.json")
}

func TestGet_RecoversFromCorruptedJson(t *testing.T) {
	os.WriteFile("config.json", []byte("invalid json"), 0644)

	cfg, err := Get()
	require.NoError(t, err)
	assert.Equal(t, 5000, cfg.SocketPort)

	os.Remove("config.json")
}

func TestGet_SaveFails_StillReturnsConfig(t *testing.T) {
	os.Remove("config.json")
	os.MkdirAll("config.json", 0755)
	defer os.RemoveAll("config.json")

	cfg, err := Get()
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", cfg.SocketHost)
	assert.Equal(t, 5000, cfg.SocketPort)
}

func TestSaveAndLoadRoundtrip(t *testing.T) {
	os.Remove("config.json")

	cfg := &domain.Config{SocketHost: "192.168.1.100", SocketPort: 6000}
	require.NoError(t, Save(cfg))

	loaded, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 6000, loaded.SocketPort)

	os.Remove("config.json")
}

func TestLoad_FileMissingReturnsError(t *testing.T) {
	os.Remove("config.json")

	_, err := Load()
	require.Error(t, err)
}

func TestSave_WriteFailsReturnsError(t *testing.T) {
	// backup configPath and restore later
	oldPath := configPath
	defer func() { configPath = oldPath }()

	// create a directory with the name used for the config file to force WriteFile to fail
	bad := "config_dir_for_test"
	_ = os.RemoveAll(bad)
	require.NoError(t, os.MkdirAll(bad, 0755))
	configPath = bad

	err := Save(&domain.Config{SocketHost: "x"})
	require.Error(t, err)

	_ = os.RemoveAll(bad)
}

func TestSave_MarshalFails_ReturnsError(t *testing.T) {
	old := jsonMarshalIndent
	defer func() { jsonMarshalIndent = old }()

	jsonMarshalIndent = func(v interface{}, prefix, indent string) ([]byte, error) {
		return nil, errors.New("marshal fail")
	}

	os.Remove("config.json")
	err := Save(&domain.Config{SocketHost: "x"})
	require.Error(t, err)
}
