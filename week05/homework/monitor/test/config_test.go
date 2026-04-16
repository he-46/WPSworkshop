package test

import (
	"os"
	"testing"
	"week05/monitor/internal/config"
)

func TestLoadConfig(t *testing.T) {
	// 创建临时配置文件
	configContent := `{
		"timeout": 5,
		"targets": [
			{
				"name": "测试HTTP",
				"address": "https://example.com",
				"protocol": "http",
				"expect_code": 200
			},
			{
				"name": "测试TCP",
				"address": "localhost:8080",
				"protocol": "tcp"
			}
		]
	}`

	tmpFile, err := os.CreateTemp("", "test-config-*.json")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("写入临时文件失败: %v", err)
	}
	tmpFile.Close()

	// 测试加载配置
	cfg, err := config.LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	// 验证配置
	if cfg.Timeout != 5 {
		t.Errorf("期望超时时间 5, 实际 %d", cfg.Timeout)
	}

	if len(cfg.Targets) != 2 {
		t.Errorf("期望目标数 2, 实际 %d", len(cfg.Targets))
	}

	// 验证第一个目标
	target1 := cfg.Targets[0]
	if target1.Name != "测试HTTP" {
		t.Errorf("期望名称 '测试HTTP', 实际 '%s'", target1.Name)
	}
	if target1.Protocol != "http" {
		t.Errorf("期望协议 'http', 实际 '%s'", target1.Protocol)
	}
	if target1.ExpectCode != 200 {
		t.Errorf("期望状态码 200, 实际 %d", target1.ExpectCode)
	}
}

func TestLoadConfig_Invalid(t *testing.T) {
	// 测试无效配置文件
	configContent := `{
		"timeout": 0,
		"targets": []
	}`

	tmpFile, err := os.CreateTemp("", "test-config-invalid-*.json")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("写入临时文件失败: %v", err)
	}
	tmpFile.Close()

	// 应该返回错误
	_, err = config.LoadConfig(tmpFile.Name())
	if err == nil {
		t.Error("期望验证失败错误, 但实际没有错误")
	}
}

func TestLoadConfig_DefaultTimeout(t *testing.T) {
	// 测试默认超时时间
	configContent := `{
		"timeout": 0,
		"targets": [
			{
				"name": "测试",
				"address": "https://example.com",
				"protocol": "http"
			}
		]
	}`

	tmpFile, err := os.CreateTemp("", "test-config-default-*.json")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("写入临时文件失败: %v", err)
	}
	tmpFile.Close()

	cfg, err := config.LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}

	// 应该使用默认值3
	if cfg.Timeout != 3 {
		t.Errorf("期望默认超时时间 3, 实际 %d", cfg.Timeout)
	}
}
