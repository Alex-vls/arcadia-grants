package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App        AppConfig        `mapstructure:"app"`
	Server     ServerConfig     `mapstructure:"server"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Redis      RedisConfig      `mapstructure:"redis"`
	Blockchain BlockchainConfig `mapstructure:"blockchain"`
	Auth       AuthConfig       `mapstructure:"auth"`
	CORS       CORSConfig       `mapstructure:"cors"`
	Log        LogConfig        `mapstructure:"log"`
}

type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
	Env     string `mapstructure:"env"`
}

type ServerConfig struct {
	Port          int    `mapstructure:"port"`
	Host          string `mapstructure:"host"`
	EnableSwagger bool   `mapstructure:"enable_swagger"`
}

type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"database"`
	SSLMode         string `mapstructure:"ssl_mode"`
	MaxConnections  int    `mapstructure:"max_connections"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	Database int    `mapstructure:"database"`
}

type BlockchainConfig struct {
	RPCURL               string `mapstructure:"rpc_url"`
	ChainID              int64  `mapstructure:"chain_id"`
	GrantsContract       string `mapstructure:"grants_contract"`
	VotingContract       string `mapstructure:"voting_contract"`
	DistributionContract string `mapstructure:"distribution_contract"`
	CharityContract      string `mapstructure:"charity_contract"`
	PrivateKey           string `mapstructure:"private_key"`
}

type AuthConfig struct {
	JWTSecret       string `mapstructure:"jwt_secret"`
	JWTExpiration   int    `mapstructure:"jwt_expiration"`
	ArcadiaIDURL    string `mapstructure:"arcadia_id_url"`
	ArcadiaIDSecret string `mapstructure:"arcadia_id_secret"`
}

type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	AllowedMethods []string `mapstructure:"allowed_methods"`
	AllowedHeaders []string `mapstructure:"allowed_headers"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

func Load() *Config {
	// Set default values
	setDefaults()

	// Read from environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read from config file if exists
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/arcadia-grants")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Printf("Error reading config file: %v\n", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		panic(fmt.Sprintf("Error unmarshaling config: %v", err))
	}

	// Validate configuration
	validateConfig(&config)

	return &config
}

func setDefaults() {
	// App defaults
	viper.SetDefault("app.name", "Arcadia Grants")
	viper.SetDefault("app.version", "1.0.0")
	viper.SetDefault("app.env", "development")

	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.enable_swagger", true)

	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "arcadia_grants")
	viper.SetDefault("database.password", "")
	viper.SetDefault("database.database", "arcadia_grants")
	viper.SetDefault("database.ssl_mode", "disable")
	viper.SetDefault("database.max_connections", 100)
	viper.SetDefault("database.max_idle_conns", 10)
	viper.SetDefault("database.conn_max_lifetime", 3600)

	// Redis defaults
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.database", 0)

	// Blockchain defaults
	viper.SetDefault("blockchain.rpc_url", "https://api.arcadia.su")
	viper.SetDefault("blockchain.chain_id", 1)
	viper.SetDefault("blockchain.grants_contract", "")
	viper.SetDefault("blockchain.voting_contract", "")
	viper.SetDefault("blockchain.distribution_contract", "")
	viper.SetDefault("blockchain.charity_contract", "")
	viper.SetDefault("blockchain.private_key", "")

	// Auth defaults
	viper.SetDefault("auth.jwt_secret", "your-secret-key")
	viper.SetDefault("auth.jwt_expiration", 3600)
	viper.SetDefault("auth.arcadia_id_url", "https://id.veles-empire.com")
	viper.SetDefault("auth.arcadia_id_secret", "")

	// CORS defaults
	viper.SetDefault("cors.allowed_origins", []string{"*"})
	viper.SetDefault("cors.allowed_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("cors.allowed_headers", []string{"Origin", "Content-Type", "Accept", "Authorization"})

	// Log defaults
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "text")
}

func validateConfig(config *Config) {
	// Validate required fields
	if config.Database.Host == "" {
		panic("Database host is required")
	}

	if config.Database.User == "" {
		panic("Database user is required")
	}

	if config.Database.Database == "" {
		panic("Database name is required")
	}

	if config.Blockchain.RPCURL == "" {
		panic("Blockchain RPC URL is required")
	}

	if config.Auth.JWTSecret == "" {
		panic("JWT secret is required")
	}
}

// GetDatabaseURL returns the database connection string
func (c *DatabaseConfig) GetDatabaseURL() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode)
}

// GetRedisURL returns the Redis connection string
func (c *RedisConfig) GetRedisURL() string {
	if c.Password != "" {
		return fmt.Sprintf("redis://:%s@%s:%d/%d", c.Password, c.Host, c.Port, c.Database)
	}
	return fmt.Sprintf("redis://%s:%d/%d", c.Host, c.Port, c.Database)
}

// LoadFromEnv loads configuration from environment variables
func LoadFromEnv() *Config {
	config := &Config{
		App: AppConfig{
			Name:    getEnv("APP_NAME", "Arcadia Grants"),
			Version: getEnv("APP_VERSION", "1.0.0"),
			Env:     getEnv("APP_ENV", "development"),
		},
		Server: ServerConfig{
			Port:          getEnvAsInt("SERVER_PORT", 8080),
			Host:          getEnv("SERVER_HOST", "0.0.0.0"),
			EnableSwagger: getEnvAsBool("SERVER_ENABLE_SWAGGER", true),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DATABASE_HOST", "localhost"),
			Port:            getEnvAsInt("DATABASE_PORT", 5432),
			User:            getEnv("DATABASE_USER", "arcadia_grants"),
			Password:        getEnv("DATABASE_PASSWORD", ""),
			Database:        getEnv("DATABASE_NAME", "arcadia_grants"),
			SSLMode:         getEnv("DATABASE_SSL_MODE", "disable"),
			MaxConnections:  getEnvAsInt("DATABASE_MAX_CONNECTIONS", 100),
			MaxIdleConns:    getEnvAsInt("DATABASE_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getEnvAsInt("DATABASE_CONN_MAX_LIFETIME", 3600),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvAsInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			Database: getEnvAsInt("REDIS_DATABASE", 0),
		},
		Blockchain: BlockchainConfig{
			RPCURL:               getEnv("BLOCKCHAIN_RPC_URL", "https://api.arcadia.su"),
			ChainID:              getEnvAsInt64("BLOCKCHAIN_CHAIN_ID", 1),
			GrantsContract:       getEnv("BLOCKCHAIN_GRANTS_CONTRACT", ""),
			VotingContract:       getEnv("BLOCKCHAIN_VOTING_CONTRACT", ""),
			DistributionContract: getEnv("BLOCKCHAIN_DISTRIBUTION_CONTRACT", ""),
			CharityContract:      getEnv("BLOCKCHAIN_CHARITY_CONTRACT", ""),
			PrivateKey:           getEnv("BLOCKCHAIN_PRIVATE_KEY", ""),
		},
		Auth: AuthConfig{
			JWTSecret:       getEnv("AUTH_JWT_SECRET", "your-secret-key"),
			JWTExpiration:   getEnvAsInt("AUTH_JWT_EXPIRATION", 3600),
			ArcadiaIDURL:    getEnv("AUTH_ARCADIA_ID_URL", "https://id.veles-empire.com"),
			ArcadiaIDSecret: getEnv("AUTH_ARCADIA_ID_SECRET", ""),
		},
		CORS: CORSConfig{
			AllowedOrigins: getEnvAsSlice("CORS_ALLOWED_ORIGINS", []string{"*"}),
			AllowedMethods: getEnvAsSlice("CORS_ALLOWED_METHODS", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
			AllowedHeaders: getEnvAsSlice("CORS_ALLOWED_HEADERS", []string{"Origin", "Content-Type", "Accept", "Authorization"}),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "text"),
		},
	}

	validateConfig(config)
	return config
}

// Helper functions for environment variables
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}
