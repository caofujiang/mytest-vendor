package mypackage

import (
	"encoding/json"
	"fmt"
)

// Config 配置结构体
type Config struct {
	Environment string            `json:"environment"`
	Debug       bool              `json:"debug"`
	Settings    map[string]string `json:"settings"`
}

// NewConfig 创建配置实例
func NewConfig() *Config {
	return &Config{
		Settings: make(map[string]string),
	}
}

// SetSetting 设置配置项
func (c *Config) SetSetting(key, value string) {
	c.Settings[key] = value
}

// GetSetting 获取配置项
func (c *Config) GetSetting(key string) (string, bool) {
	value, exists := c.Settings[key]
	return value, exists
}

// MarshalJSON 序列化配置
func (c *Config) MarshalJSON() ([]byte, error) {
	type Alias Config
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(c),
	})
}

// String 返回配置的字符串表示
func (c *Config) String() string {
	data, _ := json.MarshalIndent(c, "", "  ")
	return string(data)
}

// LoadConfig 从字符串加载配置
func LoadConfig(jsonData string) (*Config, error) {
	config := NewConfig()
	err := json.Unmarshal([]byte(jsonData), config)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return config, nil
}
