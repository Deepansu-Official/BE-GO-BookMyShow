// Package config handles initial config loading and validation
package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"

	"github.com/joho/godotenv"
)

// HTTPServer defines the network configuration for the application's web server.
type HTTPServer struct {
	// Address is the network address for the server to listen on,
	Address string `yaml:"address"`
}

// JWTConfig defines the jwt auth config.
type JWTConfig struct {
	// ExpiryHours is the number of hours after which the access tokens stands expired
	AccessExpiryHours uint8 `yaml:"access_expiry_hours"`

	// ExpiryHours is the number of days after which the refresh tokens stands expired
	RefreshExpiryDays uint8 `yaml:"refresh_expiry_days"`

	// The Secret for jwt
	JWTSecret string `env:"JWT_SECRET"`
}

// Config defines the config for the application
// like which mode(env) , database url , httpserver config etc.
type Config struct {
	// Env defines the environment to run the app in (production or development)
	// Default - production
	Env string `yaml:"env" env-default:"production"`

	// DatabaseURL specifies the database link string
	DatabaseURL string `yaml:"database_url"`

	// HTTPServer specifies the config for the HTTP server
	HTTPServer `yaml:"http_server"`

	// JWTConfig specifies the jwt config for authentication
	JWTConfig `yaml:"jwt_config"`
}

// MustLoad :
// reads the server configuration from the file path specified in environment variables.
// It returns a pointer to the Config
// and fails if the configuration fails to load.
func MustLoad() *Config {

	// Load .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file")
	}

	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		log.Fatal("Config Path not set")
	}

	// Check if no file exist at path passed
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("No config file at given path: %s", configPath)
	}

	var ServerConfig Config

	// Parse config file at the path to cfg variable
	err := cleanenv.ReadConfig(configPath, &ServerConfig)

	if err != nil {
		log.Fatalf("Cannot read config file: %s", err.Error())
	}

	return &ServerConfig
}
