package main

import (
	"fmt"
)

// 统计字符出现次数，并返回出现次数最多的字符
func findMaxChar(s string) (rune, int) {
	// 用 map 存储：key=字符，value=出现次数
	countMap := make(map[rune]int)

	// 遍历字符串，统计每个字符
	for _, char := range s {
		countMap[char]++
	}

	// 查找出现次数最多的字符
	maxCount := 0
	maxChar := ' ' // 初始值
	for char, count := range countMap {
		if count > maxCount {
			maxCount = count
			maxChar = char
		}
	}

	return maxChar, maxCount
}

func main() {
	// 测试字符串（只包含字母+数字）
	str := "abca123abc1122334444"

	// 调用函数
	char, count := findMaxChar(str)

	// 输出结果
	fmt.Printf("字符串: %s\n", str)
	fmt.Printf("出现次数最多的字符: '%c'，出现次数: %d\n", char, count)
}