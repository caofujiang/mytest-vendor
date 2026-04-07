package main

import (
	"fmt"
	"mytest/pkg/myutil"

	testvendor "github.com/caofujiang/testvendor"
	"myprivaterepo.com/myorg/mypackage"
)

func main() {
	fmt.Println("=== 私有环境 Vendor 包本地运行示例 ===\n")

	fmt.Println("1. 使用本地 pkg 包:")
	formatter := myutil.NewFormatter("APP")
	greeting := formatter.Greet("World")
	fmt.Println(greeting)
	message := formatter.FormatMessage("This is a test message")
	fmt.Println(message)

	fmt.Println("\n 2. 使用私有 vendor 包 (mypackage):")
	processor := mypackage.NewDataProcessor("DataProcessor", "1.0.0")

	testData := "Sample data for processing"
	if processor.Validate(testData) {
		result := processor.Process(testData)
		fmt.Println(result)
	}

	fmt.Println("\n 3. 使用私有包的配置功能:")
	config := mypackage.NewConfig()
	config.SetSetting("database", "mysql")
	config.SetSetting("cache", "redis")
	config.Environment = "development"
	config.Debug = true

	fmt.Println("配置信息:")
	fmt.Println(config.String())

	fmt.Println("\n4. 完整流程示例:")
	fullProcess(config, processor, "Test data")

	fmt.Println("\n5. 测试 github.com/caofujiang/testvendor 包:")
	testVendorPackage()
}

func fullProcess(cfg *mypackage.Config, proc *mypackage.DataProcessor, data string) {
	fmt.Printf("环境: %s\n", cfg.Environment)
	fmt.Printf("调试模式: %v\n", cfg.Debug)

	if proc.Validate(data) {
		result := proc.Process(data)
		fmt.Println("处理结果:", result)
	}
}

func testVendorPackage() {
	// 测试 testvendor 包（包名实际是 mypackage2）
	fmt.Println("testvendor 包导入成功！")
	fmt.Println("包路径: github.com/caofujiang/testvendor")
	fmt.Println("包名: mypackage2")

	// 调用公有函数 MyFunc
	fmt.Println("\n调用 testvendor.MyFunc():")
	testvendor.MyFunc()
}
