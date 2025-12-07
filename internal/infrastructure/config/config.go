// package config contains only env args and another paramets fron outthere, jaml, json, another config and other
// ТАжке можно делить файлы на разные для разных конфигов
package config

import (
	"log"
	"os"
	"time"
)

const PortDefault = ":8080"

type Config struct {
	// Есть вопросы по поводу ENV и его целесообразности применимости.
	Environment string `json:"environment,omitempty"`
	Server      Server `json:"server"`
	DB          DB     `json:"db"`
}

type Server struct {
	Port         string        `json:"port,omitempty"`
	ReadTimeout  time.Duration `json:"readTimeout"`
	WriteTimeout time.Duration `json:"writeTimeout"`
	IdleTimeout  time.Duration `json:"idleTimeout"`
}

type DB struct {
}

func (s *Config) valid() bool {
	if s.Environment == "" {
		return false
	}

	return true
}

func Init() Config {
	env := os.Getenv("ENV")

	cfg := Config{
		Environment: env,
		Server:      Server{Port: PortDefault},
		DB:          DB{},
	}

	if !cfg.valid() {
		log.Fatal("Invalid environment configuration")
	}

	return cfg
}
