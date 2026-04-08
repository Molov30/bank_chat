package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"

	"github.com/Molov30/bank_chat/internal/validator"
)

func ParseAndValidate(filename string) (Config, error) {
	cfgFile, err := os.Open(filename)
	if err != nil {
		return Config{}, fmt.Errorf("failed to open config file: %v", err)
	}

	var cfg Config
	if _, err := toml.NewDecoder(cfgFile).Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("failed to decode config: %v", err)
	}

	if err := validator.Validator.Struct(cfg); err != nil {
		return Config{}, fmt.Errorf("failed to validate config: %v", err)
	}

	return cfg, nil
}
