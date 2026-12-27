package config

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

const (
	DefaultConfigFile = "config.yaml"
)

type Config struct{}

func resolveConfigFilePath() (string, error) {
	home := os.Getenv("XDG_CONFIG_HOME")
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return "", err
		}
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return "", err
	}
	defer root.Close()
	configPath := filepath.Join(home, ".config", "wpm")
	if _, err := root.Lstat(configPath); os.IsNotExist(err) {
		if err := root.MkdirAll(configPath, os.ModeDir); err != nil {
			return "", err
		}
	}
	return filepath.Join(configPath, DefaultConfigFile), nil
}

func InitViper(l *slog.Logger) error {
	configFilePath, err := resolveConfigFilePath()
	if err != nil {
		return err
	}
	viper.SetConfigFile(configFilePath)
	viper.AutomaticEnv()
	viper.WithLogger(l)

	viper.OnConfigChange(func(e fsnotify.Event) {
		l.Debug("Config file changed", "event", e)
	})
	viper.WatchConfig()
	return nil
}

func Load() (*Config, error) {
	err := viper.ReadInConfig()
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	config := &Config{}
	if err := viper.Unmarshal(config); err != nil {
		return nil, err
	}
	return config, nil
}
