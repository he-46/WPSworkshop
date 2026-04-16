package engine

import (
	"context"
	"fmt"
	"sync"
	"time"
	"week05/monitor/internal/probe"
	"week05/monitor/pkg/types"
)

// Engine 并发探测引擎
type Engine struct {
	factory *probe.Factory
	verbose bool
}

// NewEngine 创建并发探测引擎
func NewEngine(verbose bool) *Engine {
	return &Engine{
		factory: probe.NewFactory(),
		verbose: verbose,
	}
}

// Job 定义探测任务
type Job struct {
	Target    types.Target
	Timeout   time.Duration
	RetryCount int
}

// ResultWithRetry 包含重试信息的结果
type ResultWithRetry struct {
	Result *types.Result
	Retries int
}

// Run 执行并发探测
func (e *Engine) Run(ctx context.Context, config *types.Config) (*types.Report, error) {
	startTime := time.Now()
	
	// 准备任务
	jobs := make([]Job, len(config.Targets))
	for i, target := range config.Targets {
		jobs[i] = Job{
			Target:    target,
			Timeout:   time.Duration(config.Timeout) * time.Second,
			RetryCount: target.RetryCount,
		}
	}

	// 执行并发探测
	results := e.executeConcurrently(ctx, jobs)

	// 生成报告
	report := e.generateReport(results, time.Since(startTime))
	
	return report, nil
}

// executeConcurrently 并发执行探测任务
func (e *Engine) executeConcurrently(ctx context.Context, jobs []Job) []ResultWithRetry {
	var wg sync.WaitGroup
	results := make([]ResultWithRetry, len(jobs))
	resultChan := make(chan struct {
		index int
		result ResultWithRetry
	}, len(jobs))

	// 为每个任务启动goroutine
	for i, job := range jobs {
		wg.Add(1)
		go func(idx int, job Job) {
			defer wg.Done()
			
			result := e.executeWithRetry(ctx, job)
			resultChan <- struct {
				index int
				result ResultWithRetry
			}{
				index:  idx,
				result: result,
			}

			// 详细模式输出
			if e.verbose {
				status := "✓"
				if !result.Result.Success {
					status = "✗"
				}
				fmt.Printf("[%s] %s (%s) - %v (重试: %d次)\n", 
					status, result.Result.Name, result.Result.Address, 
					result.Result.Latency, result.Retries)
			}
		}(i, job)
	}

	// 等待所有任务完成
	wg.Wait()
	close(resultChan)

	// 收集结果
	for item := range resultChan {
		results[item.index] = item.result
	}

	return results
}

// executeWithRetry 执行探测并支持重试
func (e *Engine) executeWithRetry(ctx context.Context, job Job) ResultWithRetry {
	maxRetries := job.RetryCount
	if maxRetries < 0 {
		maxRetries = 0
	}

	var lastResult *types.Result
	var retries int

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// 创建带超时的上下文
		ctxWithTimeout, cancel := context.WithTimeout(ctx, job.Timeout)
		
		// 创建探测实例
		p := e.factory.CreateProbe(job.Target, job.Timeout)
		
		// 执行探测
		result, err := p.Execute(ctxWithTimeout)
		cancel()

		if err != nil {
			result = &types.Result{
				Name:      job.Target.Name,
				Address:   job.Target.Address,
				Success:   false,
				Error:     fmt.Sprintf("探测执行错误: %v", err),
				Timestamp: time.Now(),
			}
		}

		lastResult = result
		retries = attempt

		// 如果成功或达到最大重试次数，退出循环
		if result.Success || attempt == maxRetries {
			break
		}

		// 等待一段时间后重试
		if attempt < maxRetries {
			time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
		}
	}

	// 更新重试次数
	if lastResult != nil {
		lastResult.Retries = retries
	}

	return ResultWithRetry{
		Result:  lastResult,
		Retries: retries,
	}
}

// generateReport 生成报告
func (e *Engine) generateReport(results []ResultWithRetry, totalDuration time.Duration) *types.Report {
	report := &types.Report{
		GeneratedAt:   time.Now(),
		TotalDuration: totalDuration,
	}

	// 收集结果
	report.Results = make([]types.Result, len(results))
	var totalLatency time.Duration
	var successCount int
	var slowestResult *types.Result

	for i, item := range results {
		report.Results[i] = *item.Result
		report.TotalTargets++

		if item.Result.Success {
			successCount++
			totalLatency += item.Result.Latency

			// 查找最慢的目标
			if slowestResult == nil || item.Result.Latency > slowestResult.Latency {
				slowestResult = item.Result
			}

			// 更新最大/最小延迟
			if report.MaxLatency == 0 || item.Result.Latency > report.MaxLatency {
				report.MaxLatency = item.Result.Latency
			}
			if report.MinLatency == 0 || item.Result.Latency < report.MinLatency {
				report.MinLatency = item.Result.Latency
			}
		}
	}

	// 计算统计信息
	report.SuccessCount = successCount
	report.FailureCount = report.TotalTargets - successCount
	
	if report.TotalTargets > 0 {
		report.SuccessRate = float64(successCount) / float64(report.TotalTargets) * 100
	}
	
	if successCount > 0 {
		report.AvgLatency = totalLatency / time.Duration(successCount)
	}
	
	report.SlowestTarget = slowestResult

	return report
}
