package probe

import (
	"time"
	"week05/monitor/pkg/types"
)

// Factory 探测工厂
type Factory struct{}

// NewFactory 创建探测工厂
func NewFactory() *Factory {
	return &Factory{}
}

// CreateProbe 根据配置创建探测实例
func (f *Factory) CreateProbe(target types.Target, timeout time.Duration) Probe {
	switch target.Protocol {
	case "http", "https":
		return NewHTTPProbe(target.Name, target.Address, timeout, target.ExpectCode, target.ExpectText)
	case "tcp":
		return NewTCPProbe(target.Name, target.Address, timeout)
	default:
		// 默认使用HTTP探测
		return NewHTTPProbe(target.Name, target.Address, timeout, target.ExpectCode, target.ExpectText)
	}
}
