package mypackage

import (
	"fmt"
	"time"
)

// DataProcessor 数据处理器
type DataProcessor struct {
	Name    string
	Version string
}

// NewDataProcessor 创建数据处理器实例
func NewDataProcessor(name, version string) *DataProcessor {
	return &DataProcessor{
		Name:    name,
		Version: version,
	}
}

// Process 处理数据
func (dp *DataProcessor) Process(data string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s] [%s v%s] Processing: %s", timestamp, dp.Name, dp.Version, data)
}

// Validate 验证数据
func (dp *DataProcessor) Validate(data string) bool {
	return len(data) > 0
}
