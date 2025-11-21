package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server struct {
		Port             int `mapstructure:"port"`
		GRPCPort         int `mapstructure:"grpc_port"`
		ReadTimeoutSecs  int `mapstructure:"read_timeout_seconds"`
		WriteTimeoutSecs int `mapstructure:"write_timeout_seconds"`
	} `mapstructure:"server"`

	Database struct {
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		User     string `mapstructure:"user"`
		Password string `mapstructure:"password"`
		DBName   string `mapstructure:"dbname"`
		SSLMode  string `mapstructure:"sslmode"`
	} `mapstructure:"database"`

	Redis struct {
		Addr     string `mapstructure:"addr"`
		Password string `mapstructure:"password"`
	} `mapstructure:"redis"`

	Keycloak struct {
		URL          string `mapstructure:"url"`
		Realm        string `mapstructure:"realm"`
		ClientID     string `mapstructure:"client_id"`
		ClientSecret string `mapstructure:"client_secret"`
		AdminUser    string `mapstructure:"admin_user"`
		AdminPass    string `mapstructure:"admin_pass"`
	} `mapstructure:"keycloak"`

	MinIO struct {
		Endpoint   string `mapstructure:"endpoint"`
		PublicURL  string `mapstructure:"public_url"`
		AccessKey  string `mapstructure:"access_key"`
		SecretKey  string `mapstructure:"secret_key"`
		BucketName string `mapstructure:"bucket_name"`
		UseSSL     bool   `mapstructure:"use_ssl"`
	} `mapstructure:"minio"`

	Logger struct {
		Level string `mapstructure:"level"`
	} `mapstructure:"logger"`
}

var Cfg *Config

// LoadConfig loads configuration from file and environment variables
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")   // Name of config file (without extension)
	viper.SetConfigType("yml")      // REQUIRED if the config file does not have the extension in the name
	viper.AddConfigPath(".")        // Look for config in the current directory
	viper.AddConfigPath("/app")     // Path in the Docker container
	viper.AddConfigPath("./config") // You can also place it in a config directory

	// Read the config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("Config file not found, using default values and env vars.")
		} else {
			log.Fatalf("Error reading config file: %s", err)
		}
	}

	// --- Environment Variables ---
	// This allows env vars to override config.yml
	// e.g. DB_HOST overrides database.host
	viper.SetEnvPrefix("")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Bind top-level keys
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.user", "DB_USER")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.dbname", "DB_NAME")
	viper.BindEnv("database.sslmode", "DB_SSL_MODE")

	viper.BindEnv("redis.addr", "REDIS_ADDR")
	viper.BindEnv("redis.password", "REDIS_PASSWORD")

	viper.BindEnv("keycloak.url", "KEYCLOAK_URL")
	viper.BindEnv("keycloak.realm", "KEYCLOAK_REALM")
	viper.BindEnv("keycloak.client_id", "KEYCLOAK_CLIENT_ID")
	viper.BindEnv("keycloak.client_secret", "KEYCLOAK_CLIENT_SECRET")
	viper.BindEnv("keycloak.admin_user", "KEYCLOAK_ADMIN_USER")
	viper.BindEnv("keycloak.admin_pass", "KEYCLOAK_ADMIN_PASSWORD")

	viper.BindEnv("minio.endpoint", "MINIO_ENDPOINT")
	viper.BindEnv("minio.public_url", "MINIO_PUBLIC_URL") 
	viper.BindEnv("minio.access_key", "MINIO_ACCESS_KEY")
	viper.BindEnv("minio.secret_key", "MINIO_SECRET_KEY")
	viper.BindEnv("minio.bucket_name", "MINIO_BUCKET_NAME")
	viper.BindEnv("minio.use_ssl", "MINIO_USE_SSL")

	// Unmarshal the config into our struct
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	Cfg = &config // Set the global config variable
	return &config, nil
}