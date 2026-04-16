package reporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"week05/monitor/pkg/types"
)

// Reporter 报告生成器
type Reporter struct {
	verbose bool
}

// NewReporter 创建报告生成器
func NewReporter(verbose bool) *Reporter {
	return &Reporter{
		verbose: verbose,
	}
}

// PrintReport 打印报告到控制台
func (r *Reporter) PrintReport(report *types.Report) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("                   网络服务监控报告")
	fmt.Println(strings.Repeat("=", 60))

	// 基本信息
	fmt.Printf("监控时间: %s\n", report.GeneratedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("总耗时: %v\n", report.TotalDuration)
	fmt.Printf("监控目标数: %d\n", report.TotalTargets)
	fmt.Printf("成功: %d | 失败: %d | 成功率: %.1f%%\n", 
		report.SuccessCount, report.FailureCount, report.SuccessRate)

	if report.SuccessCount > 0 {
		fmt.Printf("平均响应时间: %v\n", report.AvgLatency)
		fmt.Printf("最快响应: %v | 最慢响应: %v\n", report.MinLatency, report.MaxLatency)
		
		if report.SlowestTarget != nil {
			fmt.Printf("最慢服务: %s (%s) - %v\n", 
				report.SlowestTarget.Name, report.SlowestTarget.Address, report.SlowestTarget.Latency)
		}
	}

	fmt.Println("\n" + strings.Repeat("-", 60))
	fmt.Println("详细结果:")

	// 详细结果
	for i, result := range report.Results {
		status := "✓ 成功"
		if !result.Success {
			status = "✗ 失败"
		}
		
		fmt.Printf("%2d. [%s] %s\n", i+1, status, result.Name)
		fmt.Printf("     地址: %s\n", result.Address)
		fmt.Printf("     响应时间: %v", result.Latency)
		
		if result.StatusCode > 0 {
			fmt.Printf(" | 状态码: %d", result.StatusCode)
		}
		
		if result.Retries > 0 {
			fmt.Printf(" | 重试: %d次", result.Retries)
		}
		
		fmt.Println()
		
		if !result.Success && result.Error != "" {
			fmt.Printf("     错误: %s\n", result.Error)
		}
		
		if i < len(report.Results)-1 {
			fmt.Println()
		}
	}

	fmt.Println(strings.Repeat("=", 60))
}

// SaveReport 保存报告到日志文件
func (r *Reporter) SaveReport(report *types.Report) (string, error) {
	// 生成文件名
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("monitor-log-%s.log", timestamp)
	
	// 创建文件
	file, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("创建日志文件失败: %w", err)
	}
	defer file.Close()

	// 将报告转换为JSON
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	
	if err := encoder.Encode(report); err != nil {
		return "", fmt.Errorf("写入日志文件失败: %w", err)
	}

	// 获取绝对路径
	absPath, err := filepath.Abs(filename)
	if err != nil {
		absPath = filename
	}

	if r.verbose {
		fmt.Printf("报告已保存到: %s\n", absPath)
	}

	return absPath, nil
}

// PrintSummary 打印简要总结
func (r *Reporter) PrintSummary(report *types.Report) {
	fmt.Printf("\n监控完成! 成功率: %.1f%%, 总耗时: %v\n", 
		report.SuccessRate, report.TotalDuration)
	
	if report.SlowestTarget != nil {
		fmt.Printf("最慢服务: %s (%v)\n", 
			report.SlowestTarget.Name, report.SlowestTarget.Latency)
	}
}
