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

func TestConfig_AddressAndValidate(t *testing.T) {
	cfg := &domain.Config{SocketHost: "1.2.3.4", SocketPort: 1234, DBPath: "db.sqlite"}
	require.NoError(t, cfg.Validate())
	assert.Equal(t, "1.2.3.4:1234", cfg.Address())

	bad := &domain.Config{SocketHost: "", SocketPort: -1, DBPath: ""}
	require.Error(t, bad.Validate())
}

func TestSaveAtomic_WritesAtomically(t *testing.T) {
	os.Remove("config.json")

	cfg := &domain.Config{SocketHost: "8.8.8.8", SocketPort: 3333, DBPath: "db.sqlite"}
	require.NoError(t, SaveAtomic(cfg))

	// load back and verify
	loaded, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 3333, loaded.SocketPort)

	// ensure tmp file not left
	_, err = os.Stat("config.json.tmp")
	assert.True(t, os.IsNotExist(err))

	os.Remove("config.json")
}

func TestSaveAtomic_WriteFileError(t *testing.T) {
	// create a regular file and use it as a parent dir to force WriteFile to fail
	_ = os.RemoveAll("parent")
	// create a file named 'parent'
	require.NoError(t, os.WriteFile("parent", []byte("file"), 0644))
	oldPath := configPath
	defer func() { configPath = oldPath; _ = os.Remove("parent") }()

	configPath = "parent/config.json"
	err := SaveAtomic(&domain.Config{SocketHost: "x", SocketPort: 1, DBPath: "db"})
	require.Error(t, err)
}

func TestSaveAtomic_RenameError(t *testing.T) {
	_ = os.RemoveAll("destdir")
	require.NoError(t, os.MkdirAll("destdir", 0755))
	oldPath := configPath
	defer func() { configPath = oldPath; _ = os.RemoveAll("destdir") }()

	configPath = "destdir"
	err := SaveAtomic(&domain.Config{SocketHost: "x", SocketPort: 1, DBPath: "db"})
	require.Error(t, err)
}
