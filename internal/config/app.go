// package config contains only env args and another paramets fron outthere, jaml, json, another config and other
// ТАжке можно делить файлы на разные для разных конфигов
package config

import (
	"log"
	"os"
)

const PortDefault = ":8080"

// Config or default config чтобы запустить приложение в test окружение или для тестов и не париться
// Не стоит заморачиваться насчет
type Config struct {
	// Есть вопросы по поводу ENV и его целесообразности применимости.
	Environment string `json:"environment,omitempty"`
	Port        string `json:"port,omitempty"`
}

func (s *Config) valid() bool {
	if s.Environment == "" {
		return false
	}
	if s.Port == "" {
		return false
	}
	return true
}

func NewDefaultConfig() Config {
	// При таком подходе тестируемость программы упрощается до вызова 1 функции
	// Также данный код следует методологии TDD
	// Конфиг не представляет ценности бизнес логики, не явялется каким-то
	// отдельным модулем и без него просто напросто не запустится программа.
	// А если и запустится то наполовину что недопустимо

	env := os.Getenv("ENV")

	if env == "" {
		env = "TEST"
	}

	cfg := Config{
		Environment: env,
		Port:        PortDefault,
	}

	if !cfg.valid() {
		log.Fatal("Invalid environment configuration")
	}

	return cfg
}

// This is just example
type ParamsForProgramComponents struct {
	ENV  string `json:"environment,omitempty"`
	Port string `json:"port,omitempty"`

	// GRPC GRPC
	// HTTP HTTP
	// SERVER SERVER
	// DB DB
	// +
}

func NewConfigWithParams(params ParamsForProgramComponents) Config {
	cfg := Config{
		Environment: params.ENV,
		Port:        params.Port,
	}

	if !cfg.valid() {
		// Следует разделять когда нужно писать fatal log а когда error, в данном случае
		log.Fatalln("Invalid environment configuration")
	}

	return cfg
}
