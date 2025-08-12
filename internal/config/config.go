package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Galdoba/ffscan/internal/declare"
	"github.com/Galdoba/gogacon"
	"github.com/Galdoba/xdgpaths"
	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Version    string     `toml:"version"`
	Logger     Logger     `toml:"logger"`
	Statistics Statistics `toml:"statistics"`
}

type Logger struct {
	Enabled       bool   `toml:"enabled"`
	Path          string `toml:"log_path"`
	WriteTerminal bool   `toml:"write_to_terminal"`
	UseColor      bool   `toml:"use_color"`
	Level         string `toml:"log_level"`
}

type Statistics struct {
	Enabled  bool   `toml:"enabled"`
	DataPath string `toml:"statistics_file_path"`
}

func Default() Config {
	pathfinder := xdgpaths.New(declare.APP_NAME)
	return Config{
		Version: declare.APP_VERSION,
		Logger: Logger{
			Enabled:       false,
			Path:          pathfinder.LogFile(),
			WriteTerminal: false,
			UseColor:      false,
			Level:         "debug",
		},
		Statistics: Statistics{
			Enabled:  false,
			DataPath: filepath.Join(pathfinder.PersistentDataDir(), "statistics.json"),
		},
	}
}

func (cfg *Config) Marshal() ([]byte, error) {
	return toml.Marshal(cfg)
}
func (cfg *Config) Unmarshal(data []byte) error {
	return toml.Unmarshal(data, cfg)
}

func Load() (*Config, error) {
	cfg := Default()
	cm, err := gogacon.NewConfigManager(gogacon.Defaults{
		AppName:             declare.APP_NAME,
		DefaultConfigValues: &cfg,
	})
	if err != nil {
		return nil, fmt.Errorf("load config failed: %v", err)

	}
	if err := cm.LoadConfig(xdgpaths.New(declare.APP_NAME).ConfigFile(), &cfg); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &cfg, cm.SaveConfig(&cfg)
		}
		return nil, fmt.Errorf("unexpected error: %v", err)
	}
	return &cfg, nil
}
