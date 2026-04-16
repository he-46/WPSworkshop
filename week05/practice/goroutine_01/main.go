package main

import (
	"fmt"
	"sync"
	"time"
)

// calculateSquareSum 计算切片子部分的平方和，通过channel返回结果
func calculateSquareSum(data []int, wg *sync.WaitGroup, resultChan chan<- int) {
	defer wg.Done() // 协程完成时通知WaitGroup
	sum := 0
	for _, num := range data {
		sum += num * num
	}
	resultChan <- sum // 将子部分结果发送到channel
}

func main() {
	// 1. 生成长度为1000的整数切片（1~1000）
	const sliceSize = 1000
	data := make([]int, sliceSize)
	for i := 0; i < sliceSize; i++ {
		data[i] = i + 1
	}

	// 2. 配置并发参数：分4个goroutine计算（可根据CPU核心数调整）
	const workerCount = 4
	blockSize := sliceSize / workerCount // 每个goroutine处理的元素数量

	// 3. 初始化同步工具
	var wg sync.WaitGroup
	resultChan := make(chan int, workerCount) // 带缓冲的channel，避免阻塞

	// 4. 启动goroutine分块计算
	wg.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		start := i * blockSize
		end := start + blockSize
		// 最后一个goroutine处理剩余所有元素（处理1000不能被4整除的边界情况）
		if i == workerCount-1 {
			end = sliceSize
		}
		go calculateSquareSum(data[start:end], &wg, resultChan)
	}

	// 5. 启动goroutine关闭channel（所有子协程完成后关闭）
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 6. 汇总所有子部分的平方和
	totalSum := 0
	for sum := range resultChan {
		totalSum += sum
	}

	// 7. 题目要求的time.Sleep(1)（单位为秒，可根据需求调整）
	time.Sleep(1 * time.Second)

	// 8. 打印最终结果
	fmt.Printf("切片总长度: %d\n", sliceSize)
	fmt.Printf("并发goroutine数量: %d\n", workerCount)
	fmt.Printf("所有元素的平方和: %d\n", totalSum)

	// 验证：用公式计算1~n的平方和 n(n+1)(2n+1)/6，对比结果正确性
	verifySum := sliceSize * (sliceSize + 1) * (2*sliceSize + 1) / 6
	fmt.Printf("公式验证结果: %d\n", verifySum)
	fmt.Printf("结果是否正确: %v\n", totalSum == verifySum)
}