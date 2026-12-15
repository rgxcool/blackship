package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort                string   `mapstructure:"APP_PORT"`
	DatabaseURL            string   `mapstructure:"DATABASE_URL"`
	AllowedOrigins         []string `mapstructure:"ALLOWED_ORIGINS"`
	CountryServiceURL      string   `mapstructure:"COUNTRY_SERVICE_URL"`
	GodURL                 string   `mapstructure:"GOD_URL"`
	CentralDirectorySecret string   `mapstructure:"CENTRAL_DIRECTORY_SECRET"`
	GodDirectorySecret     string   `mapstructure:"GOD_DIRECTORY_SECRET"`
	AppEnv                 string   `mapstructure:"APP_ENV"`
	LogLevel               string   `mapstructure:"LOG_LEVEL"`
	LogDir                 string   `mapstructure:"LOG_DIR"`

	// Application log records saved to the app_log table.
	LogDBEnabled       bool   `mapstructure:"LOG_DB_ENABLED"`
	LogDBLevel         string `mapstructure:"LOG_DB_LEVEL"`
	LogDBRetentionDays int    `mapstructure:"LOG_DB_RETENTION_DAYS"`

	CasdoorEndpoint     string `mapstructure:"CASDOOR_ENDPOINT"`
	CasdoorClientID     string `mapstructure:"CASDOOR_CLIENT_ID"`
	CasdoorClientSecret string `mapstructure:"CASDOOR_CLIENT_SECRET"`
	CasdoorCertificate  string `mapstructure:"CASDOOR_CERTIFICATE"`
	CasdoorOrganization string `mapstructure:"CASDOOR_ORGANIZATION"`
	CasdoorApplication  string `mapstructure:"CASDOOR_APPLICATION"`

	// CasdoorGroup is the Casdoor group whose members may sign in.
	CasdoorGroup string `mapstructure:"CASDOOR_GROUP"`
}

func Load() (*Config, error) {

	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	// .env is optional; containers pass config as environment variables.
	if err := viper.ReadInConfig(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	viper.AutomaticEnv()

	cfg := &Config{
		AppPort:                viper.GetString("APP_PORT"),
		DatabaseURL:            viper.GetString("DATABASE_URL"),
		AllowedOrigins:         splitOrigins(viper.GetString("ALLOWED_ORIGINS")),
		CountryServiceURL:      viper.GetString("COUNTRY_SERVICE_URL"),
		GodURL:                 viper.GetString("GOD_URL"),
		CentralDirectorySecret: viper.GetString("CENTRAL_DIRECTORY_SECRET"),
		GodDirectorySecret:     viper.GetString("GOD_DIRECTORY_SECRET"),
		AppEnv:                 viper.GetString("APP_ENV"),
		LogLevel:               viper.GetString("LOG_LEVEL"),
		LogDir:                 viper.GetString("LOG_DIR"),

		LogDBEnabled:       true, // on unless LOG_DB_ENABLED=false
		LogDBLevel:         viper.GetString("LOG_DB_LEVEL"),
		LogDBRetentionDays: 30,

		CasdoorEndpoint:     viper.GetString("CASDOOR_ENDPOINT"),
		CasdoorClientID:     viper.GetString("CASDOOR_CLIENT_ID"),
		CasdoorClientSecret: viper.GetString("CASDOOR_CLIENT_SECRET"),
		CasdoorOrganization: viper.GetString("CASDOOR_ORGANIZATION"),
		CasdoorApplication:  viper.GetString("CASDOOR_APPLICATION"),
		CasdoorGroup:        viper.GetString("CASDOOR_GROUP"),
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development" // defult development
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}
	if cfg.LogDir == "" {
		cfg.LogDir = "logs"
	}
	if viper.IsSet("LOG_DB_ENABLED") {
		cfg.LogDBEnabled = viper.GetBool("LOG_DB_ENABLED")
	}
	if cfg.LogDBLevel == "" {
		cfg.LogDBLevel = "info"
	}
	if viper.IsSet("LOG_DB_RETENTION_DAYS") {
		cfg.LogDBRetentionDays = viper.GetInt("LOG_DB_RETENTION_DAYS") // 0 keeps logs forever
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if len(cfg.AllowedOrigins) == 0 {
		cfg.AllowedOrigins = []string{"http://localhost:5173", "http://localhost:5174"}
	}
	if cfg.CountryServiceURL == "" {
		cfg.CountryServiceURL = "https://country.dev.asterconsult.app"
	}

	for _, key := range []string{
		"CASDOOR_ENDPOINT", "CASDOOR_CLIENT_ID", "CASDOOR_CLIENT_SECRET",
		"CASDOOR_CERTIFICATE", "CASDOOR_ORGANIZATION", "CASDOOR_APPLICATION",
		"CASDOOR_GROUP",
	} {
		if viper.GetString(key) == "" {
			return nil, fmt.Errorf("%s is required", key)
		}
	}

	cert, err := base64.StdEncoding.DecodeString(viper.GetString("CASDOOR_CERTIFICATE"))
	if err != nil {
		return nil, fmt.Errorf("CASDOOR_CERTIFICATE must be base64: %w", err)
	}
	cfg.CasdoorCertificate = string(cert)

	return cfg, nil
}

func splitOrigins(s string) []string {
	var out []string
	for o := range strings.SplitSeq(s, ",") {
		if o = strings.TrimSpace(o); o != "" {
			out = append(out, o)
		}
	}
	return out
}
