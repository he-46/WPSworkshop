package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config 存储应用程序配置
type Config struct {
	MetasoAPIKey      string
	MetasoAPIEndpoint string
}

// LoadConfig 从 .env 文件加载配置
func LoadConfig() (*Config, error) {
	// 加载 .env 文件
	err := godotenv.Load()
	if err != nil {
		// 如果 .env 文件不存在，尝试从环境变量读取
		fmt.Println("警告: 未找到 .env 文件，尝试从环境变量读取")
	}

	apiKey := os.Getenv("METASO_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("METASO_API_KEY 未设置")
	}

	apiEndpoint := os.Getenv("METASO_API_ENDPOINT")
	if apiEndpoint == "" {
		// 使用默认端点
		apiEndpoint = "https://metaso.cn/api/v1/chat/completions"
	}

	return &Config{
		MetasoAPIKey:      apiKey,
		MetasoAPIEndpoint: apiEndpoint,
	}, nil
}
