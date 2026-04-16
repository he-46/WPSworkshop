package probe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"week05/monitor/pkg/types"
)

// HTTPProbe HTTP探测实现
type HTTPProbe struct {
	*BaseProbe
	client *http.Client
}

// NewHTTPProbe 创建HTTP探测实例
func NewHTTPProbe(name, address string, timeout time.Duration, expectCode int, expectText string) *HTTPProbe {
	return &HTTPProbe{
		BaseProbe: NewBaseProbe(name, address, timeout, expectCode, expectText),
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Execute 执行HTTP探测
func (p *HTTPProbe) Execute(ctx context.Context) (*types.Result, error) {
	startTime := time.Now()
	result := &types.Result{
		Name:      p.Name,
		Address:   p.Address,
		Timestamp: startTime,
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, "GET", p.Address, nil)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("创建请求失败: %v", err)
		result.Latency = time.Since(startTime)
		return result, nil
	}

	// 设置User-Agent
	req.Header.Set("User-Agent", "Monitor-CLI/1.0")

	// 发送请求
	resp, err := p.client.Do(req)
	result.Latency = time.Since(startTime)

	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("请求失败: %v", err)
		return result, nil
	}
	defer resp.Body.Close()

	// 记录状态码
	result.StatusCode = resp.StatusCode

	// 检查状态码
	if p.ExpectCode > 0 && resp.StatusCode != p.ExpectCode {
		result.Success = false
		result.Error = fmt.Sprintf("期望状态码 %d, 实际 %d", p.ExpectCode, resp.StatusCode)
		return result, nil
	}

	// 检查响应内容
	if p.ExpectText != "" {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			result.Success = false
			result.Error = fmt.Sprintf("读取响应体失败: %v", err)
			return result, nil
		}

		if !strings.Contains(string(body), p.ExpectText) {
			result.Success = false
			result.Error = fmt.Sprintf("响应体不包含期望文本: %s", p.ExpectText)
			return result, nil
		}
	}

	// 人为添加1秒延迟以展示并发性能（根据要求）
	time.Sleep(1 * time.Second)

	result.Success = true
	return result, nil
}
