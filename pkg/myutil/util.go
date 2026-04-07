package myutil

import (
	"fmt"
	"time"
)

// Formatter 提供格式化功能
type Formatter struct {
	Prefix string
}

// NewFormatter 创建一个新的 Formatter 实例
func NewFormatter(prefix string) *Formatter {
	return &Formatter{
		Prefix: prefix,
	}
}

// FormatMessage 格式化消息,添加前缀和时间戳
func (f *Formatter) FormatMessage(message string) string {
	now := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s] [%s] %s", f.Prefix, now, message)
}

// Greet 生成问候语
func (f *Formatter) Greet(name string) string {
	return f.FormatMessage(fmt.Sprintf("Hello, %s!", name))
}
