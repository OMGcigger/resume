package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var Cfg *Config

type Config struct {
	MySQL    MySQLConfig
	Minio    MinioConfig
	Qdrant   QdrantConfig
	JWT      JWTConfig
	DeepSeek DeepSeekConfig
	Embed    EmbedConfig
}

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type MinioConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

type QdrantConfig struct {
	Host string
	Port string
}

type JWTConfig struct {
	Secret string
}

type DeepSeekConfig struct {
	APIKey  string
	BaseURL string
	Model   string
}

type EmbedConfig struct {
	APIKey  string
	BaseURL string
	Model   string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，尝试读取系统环境变量")
	}

	Cfg = &Config{
		MySQL: MySQLConfig{
			Host:     getEnv("MYSQL_HOST"),
			Port:     getEnv("MYSQL_PORT"),
			User:     getEnv("MYSQL_USER"),
			Password: getEnv("MYSQL_PASSWORD"),
			DBName:   getEnv("MYSQL_DBNAME"),
		},
		Minio: MinioConfig{
			Endpoint:  getEnv("MINIO_ENDPOINT"),
			AccessKey: getEnv("MINIO_ACCESS_KEY"),
			SecretKey: getEnv("MINIO_SECRET_KEY"),
			UseSSL:    false,
		},
		Qdrant: QdrantConfig{
			Host: getEnv("QDRANT_HOST"),
			Port: getEnv("QDRANT_PORT"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET"),
		},
		DeepSeek: DeepSeekConfig{
			APIKey:  getEnv("DS_API_KEY"),
			BaseURL: getEnv("DS_BASE_URL"),
			Model:   getEnv("DS_MODEL"),
		},
		Embed: EmbedConfig{
			APIKey:  getEnv("EMBED_API_KEY"),
			BaseURL: getEnv("EMBED_BASE_URL"),
			Model:   getEnv("EMBED_MODEL"),
		},
	}
	return Cfg
}

func getEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("环境变量 %s 未设置", key)
	}
	return val
}
