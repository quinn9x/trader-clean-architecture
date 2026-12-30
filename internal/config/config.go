package config

import (
	"fmt"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type ServerConfig struct {
	Port int `koanf:"port"`
}

type MongoConfig struct {
	Host        string `koanf:"host" validate:"required"`
	Port        string `koanf:"port" validate:"required"`
	Username    string `koanf:"username"`
	Password    string `koanf:"password"`
	Params      string `koanf:"params"`
	Database    string `koanf:"database" validate:"required"`
	AppName     string `koanf:"appName" validate:"required"`
	MinPoolSize int    `koanf:"minPoolSize" validate:"required"`
	MaxPoolSize int    `koanf:"maxPoolSize" validate:"required"`
}

type Config struct {
	MongoConfig MongoConfig  `koanf:"mongo" validate:"required"`
	HTTPConfig  ServerConfig `koanf:"http" validate:"required"`
}

func GetConfig() (*Config, error) {
	k := koanf.New(".")

	// Read YAML file.
	if err := k.Load(file.Provider("config.yml"), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// Convert YAML data into Go struct.
	var cfg Config

	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

func (c MongoConfig) GetConnectionURI() string {
	result := fmt.Sprintf("mongodb://%s:%s", c.Host, c.Port)

	if c.Username != "" && c.Password != "" {
		result = fmt.Sprintf("mongodb://%s:%s@%s:%s", c.Username, c.Password, c.Host, c.Port)
	}

	if c.Params != "" {
		result += fmt.Sprintf("/%s", c.Params)
	}

	return result
}
