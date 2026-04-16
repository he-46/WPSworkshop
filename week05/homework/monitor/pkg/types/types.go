package types

import "time"

// Target 定义监控目标
type Target struct {
	Name       string `json:"name"`
	Address    string `json:"address"`
	Protocol   string `json:"protocol"` // "http", "tcp"
	ExpectCode int    `json:"expect_code,omitempty"` // HTTP状态码
	ExpectText string `json:"expect_text,omitempty"` // 期望包含的文本
	RetryCount int    `json:"retry_count,omitempty"` // 重试次数 (0-3)
}

// Config 定义配置文件结构
type Config struct {
	Targets []Target `json:"targets"`
	Timeout int      `json:"timeout"` // 全局超时时间（秒）
}

// Result 定义探测结果
type Result struct {
	Name       string        `json:"name"`
	Address    string        `json:"address"`
	Success    bool          `json:"success"`
	Latency    time.Duration `json:"latency"`
	StatusCode int           `json:"status_code,omitempty"`
	Error      string        `json:"error,omitempty"`
	Timestamp  time.Time     `json:"timestamp"`
	Retries    int           `json:"retries"` // 实际重试次数
}

// Report 定义最终报告
type Report struct {
	TotalTargets  int           `json:"total_targets"`
	SuccessCount  int           `json:"success_count"`
	FailureCount  int           `json:"failure_count"`
	SuccessRate   float64       `json:"success_rate"`
	TotalDuration time.Duration `json:"total_duration"`
	AvgLatency    time.Duration `json:"avg_latency"`
	MaxLatency    time.Duration `json:"max_latency"`
	MinLatency    time.Duration `json:"min_latency"`
	SlowestTarget *Result       `json:"slowest_target,omitempty"`
	Results       []Result      `json:"results"`
	GeneratedAt   time.Time     `json:"generated_at"`
}
