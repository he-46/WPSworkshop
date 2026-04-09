package main

import (
	"fmt"
	"time"
)

// 常量定义
const (
	// 阶梯阈值
	TIER1_LIMIT = 200.0
	TIER2_LIMIT = 400.0

	// 阶梯单价（元/度）
	TIER1_PRICE = 0.5
	TIER2_PRICE = 0.8
	TIER3_PRICE = 1.2

	// 峰谷调节因子
	PEAK_FACTOR   = 1.1  // 高峰 +10%
	OFF_PEAK_FACTOR = 0.8 // 低谷 -20%
	NORMAL_FACTOR = 1.0  // 平段

	// 系统信息
	VERSION = "1.0.0"
)

// 初始化函数
func init() {
	fmt.Printf("=== 电费计费系统初始化 ===\n")
	fmt.Printf("计费规则版本号: %s\n", VERSION)
	fmt.Printf("系统初始化时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println()
}

// 计算阶梯电费
func calculateTierCost(usage float64) float64 {
	var cost float64

	if usage <= TIER1_LIMIT {
		// 第一档
		cost = usage * TIER1_PRICE
	} else if usage <= TIER2_LIMIT {
		// 第二档：第一档全价 + 超出部分第二档价格
		cost = TIER1_LIMIT*TIER1_PRICE + (usage-TIER1_LIMIT)*TIER2_PRICE
	} else {
		// 第三档：第一档全价 + 第二档全价 + 超出部分第三档价格
		cost = TIER1_LIMIT*TIER1_PRICE +
			(TIER2_LIMIT-TIER1_LIMIT)*TIER2_PRICE +
			(usage-TIER2_LIMIT)*TIER3_PRICE
	}

	return cost
}

// 根据时间获取调节因子
// 高峰时段: (8:00-22:00) 不包括22:00
// 低谷时段: (22:00-次日8:00) 不包括8:00
// 平段: 其他时间或无效时间
func getTimeFactor(timeStr string) float64 {
	// 解析时间字符串，格式为 "HH:MM"
	var hour, minute int
	n, err := fmt.Sscanf(timeStr, "%d:%d", &hour, &minute)
	
	// 检查解析是否成功
	if n != 2 || err != nil {
		// 无效时间格式，返回平段因子
		return NORMAL_FACTOR
	}
	
	// 验证时间范围
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		// 无效时间，返回平段因子
		return NORMAL_FACTOR
	}
	
	// 转换为分钟数
	totalMinutes := hour*60 + minute
	
	// 定义时段边界（分钟）
	startPeak := 8*60      // 8:00
	endPeak := 22*60       // 22:00
	startOffPeak := 22*60  // 22:00
	endOffPeak := 8*60     // 8:00 (次日)
	
	// 处理跨天的低谷时段
	if totalMinutes >= startPeak && totalMinutes < endPeak {
		// 高峰时段
		return PEAK_FACTOR
	} else if totalMinutes >= startOffPeak || totalMinutes < endOffPeak {
		// 低谷时段 (22:00-24:00 或 0:00-8:00)
		return OFF_PEAK_FACTOR
	} else {
		// 平段 (实际上根据当前规则不会发生，但保留逻辑)
		return NORMAL_FACTOR
	}
}

// 计算总电费
func calculateTotalCost(usage float64, timeStr string) float64 {
	baseCost := calculateTierCost(usage)
	timeFactor := getTimeFactor(timeStr)
	return baseCost * timeFactor
}

// 获取用户输入
func getUserInput() (float64, string) {
	var usage float64
	var timeStr string
	
	fmt.Print("请输入用电量（度）: ")
	fmt.Scanln(&usage)
	
	fmt.Print("请输入用电时段（格式 HH:MM，如 14:30）: ")
	fmt.Scanln(&timeStr)
	
	return usage, timeStr
}

// 显示账单明细
func displayBill(usage float64, timeStr string, cost float64) {
	fmt.Println()
	fmt.Println("--- 账单明细 ---")
	fmt.Printf("当前用电: %.2f 度\n", usage)
	fmt.Printf("当前时段: %s 点\n", timeStr)
	fmt.Printf("最终电费: %.2f 元\n", cost)
}

// 主函数
func main() {
	usage, timeStr := getUserInput()
	cost := calculateTotalCost(usage, timeStr)
	displayBill(usage, timeStr, cost)
}
