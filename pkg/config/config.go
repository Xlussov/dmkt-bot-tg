package config

import (
	"fmt"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Env      string   `yaml:"env" env-default:"prod" env-required:"true"`
	Telegram Telegram `yaml:"telegram"`
}

type Telegram struct {
	BotToken string  `yaml:"bot_token" env:"TELEGRAM_BOT_TOKEN"`
	Sticker  Sticker `yaml:"sticker"`
}

type Sticker struct {
	FileID string `yaml:"file_id"`
}

func LoadENV() error {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file")
	}
	return nil
}

func LoadConfig() (*Config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		return nil, fmt.Errorf("CONFIG_PATH is not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file does not exist: %s", configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		return nil, fmt.Errorf("cannot read config: %w", err)
	}

	return &cfg, nil
}

func MustLoad() *Config {
	if err := LoadENV(); err != nil {
		log.Fatalf("[CONFIG] %v", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("[CONFIG] %v", err)
	}

	return cfg
}
