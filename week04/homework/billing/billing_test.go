package main

import (
	"testing"
)

// 测试阶梯计费函数
func TestCalculateTierCost(t *testing.T) {
	tests := []struct {
		name     string
		usage    float64
		expected float64
	}{
		// 第一档测试
		{"0度", 0.0, 0.0},
		{"100度", 100.0, 100.0 * TIER1_PRICE},
		{"200度", 200.0, 200.0 * TIER1_PRICE},
		
		// 第二档测试
		{"250度", 250.0, 200.0*TIER1_PRICE + 50.0*TIER2_PRICE},
		{"400度", 400.0, 200.0*TIER1_PRICE + 200.0*TIER2_PRICE},
		
		// 第三档测试
		{"450度", 450.0, 200.0*TIER1_PRICE + 200.0*TIER2_PRICE + 50.0*TIER3_PRICE},
		{"500度", 500.0, 200.0*TIER1_PRICE + 200.0*TIER2_PRICE + 100.0*TIER3_PRICE},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := calculateTierCost(tt.usage)
			if actual != tt.expected {
				t.Errorf("calculateTierCost(%v) = %v, expected %v", tt.usage, actual, tt.expected)
			}
		})
	}
}

// 测试时段调节因子函数
func TestGetTimeFactor(t *testing.T) {
	tests := []struct {
		name     string
		timeStr  string
		expected float64
	}{
		// 高峰时段测试 (8:00-22:00，不包括22:00)
		{"高峰开始", "08:00", PEAK_FACTOR},
		{"高峰中间", "14:30", PEAK_FACTOR},
		{"高峰结束前", "21:59", PEAK_FACTOR},
		
		// 低谷时段测试 (22:00-次日8:00，不包括8:00)
		{"低谷开始", "22:00", OFF_PEAK_FACTOR},
		{"低谷中间", "02:30", OFF_PEAK_FACTOR},
		{"低谷结束前", "07:59", OFF_PEAK_FACTOR},
		
		// 测试边界情况
		{"午夜", "00:00", OFF_PEAK_FACTOR},
		{"中午", "12:00", PEAK_FACTOR},
		{"凌晨4点", "04:00", OFF_PEAK_FACTOR},
		{"晚上20点", "20:00", PEAK_FACTOR},
		
		// 测试无效时间格式
		{"无效时间1", "25:00", NORMAL_FACTOR}, // 无效小时
		{"无效时间2", "12:60", NORMAL_FACTOR}, // 无效分钟
		{"无效时间3", "abc", NORMAL_FACTOR},   // 完全无效
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := getTimeFactor(tt.timeStr)
			if actual != tt.expected {
				t.Errorf("getTimeFactor(%v) = %v, expected %v", tt.timeStr, actual, tt.expected)
			}
		})
	}
}

// 测试总费用计算函数
func TestCalculateTotalCost(t *testing.T) {
	tests := []struct {
		name     string
		usage    float64
		timeStr  string
		expected float64
	}{
		{"高峰250度", 250.0, "14:30", (200.0*TIER1_PRICE + 50.0*TIER2_PRICE) * PEAK_FACTOR},
		{"低谷100度", 100.0, "23:00", (100.0 * TIER1_PRICE) * OFF_PEAK_FACTOR},
		{"高峰400度", 400.0, "10:00", (200.0*TIER1_PRICE + 200.0*TIER2_PRICE) * PEAK_FACTOR},
		{"低谷450度", 450.0, "03:00", (200.0*TIER1_PRICE + 200.0*TIER2_PRICE + 50.0*TIER3_PRICE) * OFF_PEAK_FACTOR},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := calculateTotalCost(tt.usage, tt.timeStr)
			// 使用容差比较浮点数
			if (actual - tt.expected) > 0.001 || (tt.expected - actual) > 0.001 {
				t.Errorf("calculateTotalCost(%v, %v) = %v, expected %v", tt.usage, tt.timeStr, actual, tt.expected)
			}
		})
	}
}

// 测试边界条件
func TestEdgeCases(t *testing.T) {
	// 测试正好在边界值
	t.Run("正好200度", func(t *testing.T) {
		actual := calculateTierCost(200.0)
		expected := 200.0 * TIER1_PRICE
		if actual != expected {
			t.Errorf("calculateTierCost(200) = %v, expected %v", actual, expected)
		}
	})
	
	t.Run("正好400度", func(t *testing.T) {
		actual := calculateTierCost(400.0)
		expected := 200.0*TIER1_PRICE + 200.0*TIER2_PRICE
		if actual != expected {
			t.Errorf("calculateTierCost(400) = %v, expected %v", actual, expected)
		}
	})
	
	// 测试时间边界
	t.Run("时间边界8:00", func(t *testing.T) {
		actual := getTimeFactor("08:00")
		if actual != PEAK_FACTOR {
			t.Errorf("getTimeFactor('08:00') = %v, expected %v", actual, PEAK_FACTOR)
		}
	})
	
	t.Run("时间边界22:00", func(t *testing.T) {
		actual := getTimeFactor("22:00")
		if actual != OFF_PEAK_FACTOR {
			t.Errorf("getTimeFactor('22:00') = %v, expected %v", actual, OFF_PEAK_FACTOR)
		}
	})
}

// 测试负数和边界用电量
func TestNegativeAndEdgeUsage(t *testing.T) {
	tests := []struct {
		name     string
		usage    float64
		expected float64
	}{
		{"负用电量", -10.0, -10.0 * TIER1_PRICE}, // 负值也应该能处理
		{"极小正数", 0.001, 0.001 * TIER1_PRICE},
		{"接近第一档上限", 199.999, 199.999 * TIER1_PRICE},
		{"接近第二档上限", 399.999, 200.0*TIER1_PRICE + 199.999*TIER2_PRICE},
		{"极大用电量", 1000.0, 200.0*TIER1_PRICE + 200.0*TIER2_PRICE + 600.0*TIER3_PRICE},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := calculateTierCost(tt.usage)
			// 使用容差比较浮点数
			if (actual - tt.expected) > 0.001 || (tt.expected - actual) > 0.001 {
				t.Errorf("calculateTierCost(%v) = %v, expected %v", tt.usage, actual, tt.expected)
			}
		})
	}
}

// 测试更多时间边界情况
func TestMoreTimeBoundaries(t *testing.T) {
	tests := []struct {
		name     string
		timeStr  string
		expected float64
	}{
		{"7:59:59边界", "07:59", OFF_PEAK_FACTOR},
		{"8:00:01边界", "08:00", PEAK_FACTOR},
		{"21:59:59边界", "21:59", PEAK_FACTOR},
		{"22:00:01边界", "22:00", OFF_PEAK_FACTOR},
		{"23:59边界", "23:59", OFF_PEAK_FACTOR},
		{"00:01边界", "00:01", OFF_PEAK_FACTOR},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := getTimeFactor(tt.timeStr)
			if actual != tt.expected {
				t.Errorf("getTimeFactor(%v) = %v, expected %v", tt.timeStr, actual, tt.expected)
			}
		})
	}
}

// 测试calculateTotalCost的更多情况
func TestMoreCalculateTotalCost(t *testing.T) {
	tests := []struct {
		name     string
		usage    float64
		timeStr  string
		expected float64
	}{
		{"平段用电", 150.0, "25:00", 150.0 * TIER1_PRICE * NORMAL_FACTOR}, // 无效时间，使用平段
		{"负用电量高峰", -50.0, "14:30", -50.0 * TIER1_PRICE * PEAK_FACTOR},
		{"零用电量低谷", 0.0, "03:00", 0.0},
		{"第二档平段", 300.0, "12:60", (200.0*TIER1_PRICE + 100.0*TIER2_PRICE) * NORMAL_FACTOR}, // 无效分钟
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := calculateTotalCost(tt.usage, tt.timeStr)
			// 使用容差比较浮点数
			if (actual - tt.expected) > 0.001 || (tt.expected - actual) > 0.001 {
				t.Errorf("calculateTotalCost(%v, %v) = %v, expected %v", tt.usage, tt.timeStr, actual, tt.expected)
			}
		})
	}
}

// 测试displayBill函数（通过捕获输出）
func TestDisplayBill(t *testing.T) {
	// 由于displayBill直接输出到控制台，我们无法直接测试其输出
	// 但我们可以确保它不会panic
	t.Run("正常情况", func(t *testing.T) {
		// 确保函数不会panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("displayBill panicked: %v", r)
			}
		}()
		displayBill(100.0, "14:30", 55.0)
	})
	
	t.Run("零用电量", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("displayBill panicked: %v", r)
			}
		}()
		displayBill(0.0, "00:00", 0.0)
	})
	
	t.Run("负费用", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("displayBill panicked: %v", r)
			}
		}()
		displayBill(-50.0, "14:30", -27.5)
	})
}

// 测试init函数（通过检查它是否执行）
func TestInitFunction(t *testing.T) {
	// init函数在包初始化时自动执行
	// 我们无法直接测试它，但可以确保它不会导致测试失败
	// 如果init函数有问题，测试会在开始时失败
	t.Run("init执行", func(t *testing.T) {
		// 这个测试只是确保init函数不会导致panic
		// 实际测试中，如果init函数有问题，整个测试套件会失败
	})
}

// 展示测试案例计算结果（用于验证和演示）
func TestShowCalculationResults(t *testing.T) {
	// 这个测试不会失败，只是展示计算结果
	// 使用t.Log来输出信息，而不是t.Errorf
	
	t.Log("=== 电费计费测试案例计算结果 ===")
	t.Log("")
	
	// 测试案例1: 高峰250度
	usage1 := 250.0
	timeStr1 := "14:30"
	baseCost1 := calculateTierCost(usage1)
	timeFactor1 := getTimeFactor(timeStr1)
	totalCost1 := calculateTotalCost(usage1, timeStr1)
	
	t.Logf("测试案例1: 高峰250度")
	t.Logf("  用电量: %.2f 度", usage1)
	t.Logf("  时段: %s (高峰时段，调节因子: %.1f)", timeStr1, timeFactor1)
	t.Logf("  阶梯电费: %.2f 元", baseCost1)
	t.Logf("  总电费: %.2f × %.1f = %.2f 元", baseCost1, timeFactor1, totalCost1)
	t.Logf("  预期值: (200×0.5 + 50×0.8) × 1.1 = 154.00 元")
	t.Logf("  实际值: %.2f 元", totalCost1)
	t.Logf("  结果: %s", checkResult(totalCost1, 154.00))
	t.Log("")
	
	// 测试案例2: 低谷100度
	usage2 := 100.0
	timeStr2 := "23:00"
	baseCost2 := calculateTierCost(usage2)
	timeFactor2 := getTimeFactor(timeStr2)
	totalCost2 := calculateTotalCost(usage2, timeStr2)
	
	t.Logf("测试案例2: 低谷100度")
	t.Logf("  用电量: %.2f 度", usage2)
	t.Logf("  时段: %s (低谷时段，调节因子: %.1f)", timeStr2, timeFactor2)
	t.Logf("  阶梯电费: %.2f 元", baseCost2)
	t.Logf("  总电费: %.2f × %.1f = %.2f 元", baseCost2, timeFactor2, totalCost2)
	t.Logf("  预期值: (100×0.5) × 0.8 = 40.00 元")
	t.Logf("  实际值: %.2f 元", totalCost2)
	t.Logf("  结果: %s", checkResult(totalCost2, 40.00))
	t.Log("")
	
	// 测试案例3: 高峰400度
	usage3 := 400.0
	timeStr3 := "10:00"
	baseCost3 := calculateTierCost(usage3)
	timeFactor3 := getTimeFactor(timeStr3)
	totalCost3 := calculateTotalCost(usage3, timeStr3)
	
	t.Logf("测试案例3: 高峰400度")
	t.Logf("  用电量: %.2f 度", usage3)
	t.Logf("  时段: %s (高峰时段，调节因子: %.1f)", timeStr3, timeFactor3)
	t.Logf("  阶梯电费: %.2f 元", baseCost3)
	t.Logf("  总电费: %.2f × %.1f = %.2f 元", baseCost3, timeFactor3, totalCost3)
	t.Logf("  预期值: (200×0.5 + 200×0.8) × 1.1 = 286.00 元")
	t.Logf("  实际值: %.2f 元", totalCost3)
	t.Logf("  结果: %s", checkResult(totalCost3, 286.00))
	t.Log("")
	
	// 测试案例4: 低谷450度
	usage4 := 450.0
	timeStr4 := "03:00"
	baseCost4 := calculateTierCost(usage4)
	timeFactor4 := getTimeFactor(timeStr4)
	totalCost4 := calculateTotalCost(usage4, timeStr4)
	
	t.Logf("测试案例4: 低谷450度")
	t.Logf("  用电量: %.2f 度", usage4)
	t.Logf("  时段: %s (低谷时段，调节因子: %.1f)", timeStr4, timeFactor4)
	t.Logf("  阶梯电费: %.2f 元", baseCost4)
	t.Logf("  总电费: %.2f × %.1f = %.2f 元", baseCost4, timeFactor4, totalCost4)
	t.Logf("  预期值: (200×0.5 + 200×0.8 + 50×1.2) × 0.8 = 256.00 元")
	t.Logf("  实际值: %.2f 元", totalCost4)
	t.Logf("  结果: %s", checkResult(totalCost4, 256.00))
	t.Log("")
	
	// 验证所有测试案例
	t.Log("=== 测试总结 ===")
	allPassed := checkResult(totalCost1, 154.00) == "通过" &&
		checkResult(totalCost2, 40.00) == "通过" &&
		checkResult(totalCost3, 286.00) == "通过" &&
		checkResult(totalCost4, 256.00) == "通过"
	
	if allPassed {
		t.Log("所有测试案例计算正确！")
	} else {
		t.Error("部分测试案例计算错误！")
	}
}

// 辅助函数：检查计算结果
func checkResult(actual, expected float64) string {
	// 使用容差比较浮点数
	if (actual-expected) > 0.001 || (expected-actual) > 0.001 {
		return "失败"
	}
	return "通过"
}
