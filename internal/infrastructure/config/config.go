package config

import (
	"errors"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Logger   LoggerConfig   `mapstructure:"logger"`
	Storage  StorageConfig  `mapstructure:"storage"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

type LoggerConfig struct {
	Level      string `mapstructure:"level"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

type StorageConfig struct {
	Type string `mapstructure:"type"` // s3, azure

	// AWS / MinIO
	AWSRegion          string `mapstructure:"aws_region"`
	AWSAccessKeyID     string `mapstructure:"aws_access_key_id"`
	AWSSecretAccessKey string `mapstructure:"aws_secret_access_key"`
	AWSBucketName      string `mapstructure:"aws_bucket_name"`
	AWSEndpoint        string `mapstructure:"aws_endpoint"`
	AWSForcePathStyle  bool   `mapstructure:"aws_force_path_style"`

	// Azure
	AzureAccountName   string `mapstructure:"azure_account_name"`
	AzureAccountKey    string `mapstructure:"azure_account_key"`
	AzureContainerName string `mapstructure:"azure_container_name"`
}

func (c *Config) Validate() error {
	if c.Storage.Type == "s3" {
		if c.Storage.AWSRegion == "" || c.Storage.AWSAccessKeyID == "" || c.Storage.AWSSecretAccessKey == "" || c.Storage.AWSBucketName == "" {
			return errors.New("missing required S3 configuration: region, access_key_id, secret_access_key, bucket_name")
		}
		// Ensure Azure fields are empty (or at least not used, but requirement says "not available")
		// We can enforce they are empty strings if loaded from env, but Viper might load them if present.
		// To strictly "not be available", we can zero them out here.
		c.Storage.AzureAccountName = ""
		c.Storage.AzureAccountKey = ""
		c.Storage.AzureContainerName = ""
	} else if c.Storage.Type == "azure" {
		if c.Storage.AzureAccountName == "" || c.Storage.AzureAccountKey == "" || c.Storage.AzureContainerName == "" {
			return errors.New("missing required Azure configuration: account_name, account_key, container_name")
		}
		// Zero out S3 fields
		c.Storage.AWSRegion = ""
		c.Storage.AWSAccessKeyID = ""
		c.Storage.AWSSecretAccessKey = ""
		c.Storage.AWSBucketName = ""
		c.Storage.AWSEndpoint = ""
		c.Storage.AWSForcePathStyle = false
	}
	return nil
}

func LoadConfig() (*Config, error) {
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 1. Try to read config.yaml
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	_ = viper.ReadInConfig()

	// 2. Try to merge .env
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	_ = viper.MergeInConfig()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &config, nil
}
