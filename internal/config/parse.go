package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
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
	
	// FIXME: 2) Валидируем валидатором из internal/validator.

	return cfg, nil
}
