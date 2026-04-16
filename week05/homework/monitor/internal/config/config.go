package config

import (
	"encoding/json"
	"fmt"
	"os"
	"week05/monitor/pkg/types"
)

// LoadConfig 从文件加载配置
func LoadConfig(filePath string) (*types.Config, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开配置文件失败: %w", err)
	}
	defer file.Close()

	var config types.Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 设置默认值
	if config.Timeout <= 0 {
		config.Timeout = 3 // 默认3秒
	}

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	return &config, nil
}

// validateConfig 验证配置的合法性
func validateConfig(config *types.Config) error {
	if len(config.Targets) == 0 {
		return fmt.Errorf("监控目标列表不能为空")
	}

	for i, target := range config.Targets {
		if target.Name == "" {
			return fmt.Errorf("第%d个目标: 名称不能为空", i+1)
		}
		if target.Address == "" {
			return fmt.Errorf("目标'%s': 地址不能为空", target.Name)
		}
		if target.Protocol != "http" && target.Protocol != "tcp" {
			return fmt.Errorf("目标'%s': 协议必须是'http'或'tcp'", target.Name)
		}
		if target.RetryCount < 0 || target.RetryCount > 3 {
			return fmt.Errorf("目标'%s': 重试次数必须在0-3之间", target.Name)
		}
	}

	if config.Timeout < 1 || config.Timeout > 30 {
		return fmt.Errorf("超时时间必须在1-30秒之间")
	}

	return nil
}
