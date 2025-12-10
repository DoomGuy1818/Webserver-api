package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port int
	Dsn  string
}

func MustLoad() *Config {
	var cfg Config

	err := godotenv.Load("./config/config.env")
	if err != nil {
		panic("Error loading .env file" + err.Error())
	}

	cfg.Dsn = os.Getenv("DB_URL")
	cfg.Port, err = strconv.Atoi(os.Getenv("API_PORT"))
	if err != nil {
		panic("Error parsing API_PORT")
	}

	return &cfg
}
