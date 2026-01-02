package config

import (
	"log"

	"github.com/joho/godotenv"
)

type Config struct {
	Database struct {
		Name        string
		SeedCSVPath string
		SchemaPath  string
	}

	Cache struct {
		Host string
		Port string
	}

	Server struct {
		Port     string
		UseSonic bool
		Prefork  bool
	}
}

func LoadENV() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func NewConfig() *Config {
	return &Config{
		Database: struct {
			Name        string
			SeedCSVPath string
			SchemaPath  string
		}{
			Name:        getEnvOrDie("DB_NAME"),
			SeedCSVPath: getEnvOrDie("DB_SEED_FILE"),
			SchemaPath:  getEnvOrDie("DB_SCHEMA_FILE"),
		},

		Server: struct {
			Port     string
			UseSonic bool
			Prefork  bool
		}{
			Port: getEnvOrDie("SERVER_PORT"),
		},
	}
}
