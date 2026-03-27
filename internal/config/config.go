package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port         string        `mapstructure:"port"`
	ReadTimout   time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

type DataBaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            string        `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	DBName          string        `mapstructure:"dbname"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifeTime time.Duration `mapstructure:"conn_max_life_time"`
}

type ShortenerConfig struct {
	BaseURL    string `mapstructure:"base_url"`
	CodeLength int    `mapstructure:"code_length"`
	MaxRetries int    `mapstructure:"max_retries"`
}

// RateLimitConfig содержит настройки rate limiting
type RateLimitConfig struct {
	RequestsPerSecond int `mapstructure:"requests_per_second"` // максимальное количество запросов в секунду
	Burst             int `mapstructure:"burst"`               // максимальный burst
}

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DataBaseConfig  `mapstructure:"database"`
	Shortener ShortenerConfig `mapstructure:"shortener"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	setDefaualt()

	if err := viper.ReadInConfig(); err != nil {
		if !errors.Is(err, viper.ConfigFileNotFoundError{}) { // Не удалось найти файл конфигурации
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &config, nil
}

func setDefaualt() {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.read_timeout", "5s")
	viper.SetDefault("server.write_timeout", "10s")
	viper.SetDefault("server.idle_timeout", "60s")

	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5433")
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "postgres")
	viper.SetDefault("database.dbname", "urlshortener")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 25)
	viper.SetDefault("conn_max_lidetime", "5m")

	viper.SetDefault("shortener.base_url", "http://localhost:8080")
	viper.SetDefault("shortener.code_length", 6)
	viper.SetDefault("shortener.max_retries", 3)

	viper.SetDefault("rate_limit.requests_per_second", 100)
	viper.SetDefault("rate_limit.burst", 150)
}

func (c *Config) validate() error {
	if c.Shortener.CodeLength < 4 || c.Shortener.CodeLength > 10 {
		return fmt.Errorf("code_length must be between 4 and 10, got %d", c.Shortener.CodeLength)
	}

	if c.Shortener.MaxRetries < 1 {
		return fmt.Errorf("max_retries must be at least 1, got %d", c.Shortener.MaxRetries)
	}

	if c.Database.MaxOpenConns < 1 {
		return fmt.Errorf("max_open_conns must be at least 1, got %d", c.Database.MaxOpenConns)
	}

	return nil
}

func (c *DataBaseConfig) DBConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}
