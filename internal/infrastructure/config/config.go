package config

import (
	"github.com/spf13/viper"
)

// Config holds all configuration for the application.
// It's populated from environment variables.
type Config struct {
	Server struct {
		Port string
	}
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
		DBName   string
		Schema   string
	}
}

// LoadConfig reads configuration from environment variables.
func LoadConfig() (config Config, err error) {
	viper.AutomaticEnv()

	// Set default values
	viper.SetDefault("SERVER_PORT", "8090")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", 5432)
	viper.SetDefault("DB_USER", "user")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_NAME", "database")
	viper.SetDefault("DB_SCHEMA", "public")

	// Populate config struct directly from viper
	config.Server.Port = viper.GetString("SERVER_PORT")

	config.Database.Host = viper.GetString("DB_HOST")
	config.Database.Port = viper.GetInt("DB_PORT")
	config.Database.User = viper.GetString("DB_USER")
	config.Database.Password = viper.GetString("DB_PASSWORD")
	config.Database.DBName = viper.GetString("DB_NAME")
	config.Database.Schema = viper.GetString("DB_SCHEMA")

	return config, nil
}
