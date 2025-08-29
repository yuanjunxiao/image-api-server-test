package config

import (
	"os"
	"strconv"
)

// Config 存储应用程序配置
type Config struct {
	Port           string
	DatabaseURL    string
	AllowedOrigins string
	Debug          bool
}

// LoadConfig 从环境变量加载配置
func LoadConfig() *Config {
	config := &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "file:images.db?cache=shared&mode=rwc"),
		AllowedOrigins: getEnv("ALLOWED_ORIGINS", "*"),
		Debug:          getEnvAsBool("DEBUG", false),
	}
	
	return config
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsBool 获取环境变量并转换为布尔值
func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, strconv.FormatBool(defaultValue))
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}