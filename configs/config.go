package configs

import (
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"strconv"
	"sync"
)

var (
	once   sync.Once
	config Config
)

type App struct {
	Name     string
	Env      string
	Version  string
	URL      string
	Port     string
	Debug    bool
	LogLevel string
	Timezone string
}

type Cors struct {
	AllowOrigins string
}

// Config represents the application configuration.
type Config struct {
	App  App
	Cors Cors
}

// LoadConfig loads configuration from .env file and populates the Config struct.
func LoadConfig() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		return Config{}, fmt.Errorf("error loading .env file: %v", err)
	}

	var app App
	app.Name = os.Getenv("APP_NAME")
	app.Env = os.Getenv("APP_ENV")
	app.Version = os.Getenv("APP_VERSION")
	app.URL = os.Getenv("APP_URL")
	app.Port = os.Getenv("APP_PORT")
	app.Debug = getBoolEnv("APP_DEBUG")
	app.LogLevel = os.Getenv("APP_LOG_LEVEL")
	app.Timezone = os.Getenv("APP_TIMEZONE")

	var cors Cors
	cors.AllowOrigins = os.Getenv("CORS_ALLOW_ORIGINS")

	return Config{
		App: app,
	}, nil
}

// Helper function to convert string environment variable to bool
func getBoolEnv(key string) bool {
	val, _ := strconv.ParseBool(os.Getenv(key))
	return val
}

// Helper function to convert string environment variable to int
func getIntEnv(key string, defaultValue int) int {
	val, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return defaultValue
	}
	return val
}

func GetConfig() Config {
	once.Do(func() {
		var err error
		config, err = LoadConfig()
		if err != nil {
			panic(err)
		}
	})
	return config
}
