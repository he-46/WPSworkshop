package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"week05/monitor/internal/config"
	"week05/monitor/internal/engine"
	"week05/monitor/internal/reporter"
)

var (
	version = "1.0.0"
	build   = "20260325"
)

func main() {
	// 解析命令行参数
	configFile := flag.String("config", "config.json", "配置文件路径")
	timeout := flag.Int("timeout", 3, "单次探测超时时间（秒）")
	verbose := flag.Bool("v", false, "开启详细模式")
	showVersion := flag.Bool("version", false, "显示版本信息")
	flag.Parse()

	// 显示版本信息
	if *showVersion {
		fmt.Printf("网络服务监控工具 v%s (Build: %s)\n", version, build)
		return
	}

	// 加载配置
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		os.Exit(1)
	}

	// 覆盖配置中的超时时间
	if *timeout > 0 {
		cfg.Timeout = *timeout
	}

	// 显示启动信息
	fmt.Printf("网络服务监控工具 v%s\n", version)
	fmt.Printf("配置文件: %s\n", *configFile)
	fmt.Printf("超时时间: %d秒\n", cfg.Timeout)
	fmt.Printf("监控目标数: %d\n", len(cfg.Targets))
	fmt.Printf("详细模式: %v\n", *verbose)
	fmt.Println(strings.Repeat("-", 40))

	// 创建上下文，支持优雅退出
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 处理中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n接收到中断信号，正在停止...")
		cancel()
	}()

	// 创建引擎和报告器
	engine := engine.NewEngine(*verbose)
	reporter := reporter.NewReporter(*verbose)

	// 执行监控
	startTime := time.Now()
	report, err := engine.Run(ctx, cfg)
	if err != nil {
		fmt.Printf("监控执行失败: %v\n", err)
		os.Exit(1)
	}

	// 生成报告
	if *verbose {
		reporter.PrintReport(report)
	} else {
		reporter.PrintSummary(report)
	}

	// 保存日志文件
	logPath, err := reporter.SaveReport(report)
	if err != nil {
		fmt.Printf("警告: 保存日志文件失败: %v\n", err)
	} else if *verbose {
		fmt.Printf("日志文件: %s\n", logPath)
	}

	// 显示总耗时
	totalTime := time.Since(startTime)
	fmt.Printf("总执行时间: %v\n", totalTime)
}
