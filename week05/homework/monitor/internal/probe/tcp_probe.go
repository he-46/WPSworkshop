package probe

import (
	"context"
	"fmt"
	"net"
	"time"
	"week05/monitor/pkg/types"
)

// TCPProbe TCP探测实现
type TCPProbe struct {
	*BaseProbe
}

// NewTCPProbe 创建TCP探测实例
func NewTCPProbe(name, address string, timeout time.Duration) *TCPProbe {
	return &TCPProbe{
		BaseProbe: NewBaseProbe(name, address, timeout, 0, ""),
	}
}

// Execute 执行TCP探测
func (p *TCPProbe) Execute(ctx context.Context) (*types.Result, error) {
	startTime := time.Now()
	result := &types.Result{
		Name:      p.Name,
		Address:   p.Address,
		Timestamp: startTime,
	}

	// 创建带超时的拨号器
	dialer := &net.Dialer{
		Timeout: p.Timeout,
	}

	// 建立TCP连接
	conn, err := dialer.DialContext(ctx, "tcp", p.Address)
	result.Latency = time.Since(startTime)

	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("连接失败: %v", err)
		return result, nil
	}
	defer conn.Close()

	// 人为添加1秒延迟以展示并发性能（根据要求）
	time.Sleep(1 * time.Second)

	result.Success = true
	return result, nil
}
