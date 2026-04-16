package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

func main() {
	// 1. 定义命令行参数
	filePath := flag.String("file", "", "指定要处理的文件路径 (必填)")
	operation := flag.String("operation", "", "指定操作类型: count/upper/lower/reverse (必填)")
	outputPath := flag.String("output", "", "指定输出文件路径 (可选，不填则输出到控制台)")
	flag.Parse()

	// 2. 校验必填参数
	if *filePath == "" || *operation == "" {
		fmt.Println("错误: -file 和 -operation 为必填参数")
		flag.Usage()
		os.Exit(1)
	}

	// 3. 读取输入文件
	content, err := ioutil.ReadFile(*filePath)
	if err != nil {
		fmt.Printf("读取文件失败: %v\n", err)
		os.Exit(1)
	}
	inputStr := string(content)

	// 4. 根据操作类型执行对应功能
	var result string
	switch strings.ToLower(*operation) {
	case "count":
		// 统计字符数（包含换行符，按rune统计支持中文）
		count := len([]rune(inputStr))
		result = fmt.Sprintf("文件 %s 总字符数: %d\n", *filePath, count)

	case "upper":
		// 全部转为大写
		result = strings.ToUpper(inputStr)

	case "lower":
		// 全部转为小写
		result = strings.ToLower(inputStr)

	case "reverse":
		// 反转文本（按rune处理支持中文）
		runes := []rune(inputStr)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		result = string(runes)

	default:
		fmt.Printf("不支持的操作类型: %s，支持的操作: count/upper/lower/reverse\n", *operation)
		os.Exit(1)
	}

	// 5. 处理输出（文件/控制台）
	if *outputPath != "" {
		err := ioutil.WriteFile(*outputPath, []byte(result), 0644)
		if err != nil {
			fmt.Printf("写入输出文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("操作完成，结果已写入: %s\n", *outputPath)
	} else {
		fmt.Println("处理结果:")
		fmt.Println(result)
	}
}