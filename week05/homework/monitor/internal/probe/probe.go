package probe

import (
	"context"
	"time"
	"week05/monitor/pkg/types"
)

// Probe 定义探测接口
type Probe interface {
	// Execute 执行探测并返回结果
	Execute(ctx context.Context) (*types.Result, error)
}

// BaseProbe 提供基础探测功能
type BaseProbe struct {
	Name       string
	Address    string
	Timeout    time.Duration
	ExpectCode int
	ExpectText string
}

// NewBaseProbe 创建基础探测实例
func NewBaseProbe(name, address string, timeout time.Duration, expectCode int, expectText string) *BaseProbe {
	return &BaseProbe{
		Name:       name,
		Address:    address,
		Timeout:    timeout,
		ExpectCode: expectCode,
		ExpectText: expectText,
	}
}
