package config

import (
	"os"
	"strconv"
)

// Config 保存服务运行的全部配置,全部来自环境变量
type Config struct {
	AppPort        string
	AppEnv         string
	DBDriver       string // postgres | sqlite(本地开发/测试)
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	DBSSLMode      string
	JWTSecret      string
	TokenExpiryHrs int
	UploadPath     string
	MaxUploadSize  int64 // 字节
	AdminUsername  string
	AdminPassword  string
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

// Load 从环境变量加载配置
func Load() *Config {
	return &Config{
		AppPort:        getEnv("APP_PORT", "8080"),
		AppEnv:         getEnv("APP_ENV", "release"),
		DBDriver:       getEnv("DB_DRIVER", "postgres"),
		DBHost:         getEnv("DB_HOST", "127.0.0.1"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBName:         getEnv("DB_NAME", "bugtracker"),
		DBUser:         getEnv("DB_USER", "bugtracker"),
		DBPassword:     getEnv("DB_PASSWORD", "change_me"),
		DBSSLMode:      getEnv("DB_SSLMODE", "disable"),
		JWTSecret:      getEnv("JWT_SECRET", ""),
		TokenExpiryHrs: getEnvInt("TOKEN_EXPIRY_HOURS", 72),
		UploadPath:     getEnv("UPLOAD_PATH", "./data/uploads"),
		MaxUploadSize:  getEnvInt64("MAX_UPLOAD_SIZE", 20971520),
		AdminUsername:  getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword:  getEnv("ADMIN_PASSWORD", "admin123"),
	}
}

// IsDev 是否开发环境
func (c *Config) IsDev() bool { return c.AppEnv == "dev" }
