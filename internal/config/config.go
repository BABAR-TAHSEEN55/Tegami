package config

import (
	"flag"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type HttpServer struct {
	Port    int    `yaml:"port"`
	Address string `yaml:"address"`
	Timeout int    `yaml:"timeout"`
}

type Config struct {
	Env          string     `yaml:"env"`
	DATABASE_URL string     `yaml:"DATABASE_URL"`
	HttpServer   HttpServer `yaml:"http_server"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		flags := flag.String("config", "", "path to config file")
		flag.Parse()
		configPath = *flags
	}

	if configPath == "" {
		log.Fatal("config path is not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatalf("failed to read config file: %v", err)
	}

	var cfg Config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("failed to parse config file: %v", err)
	}

	return &cfg
}
