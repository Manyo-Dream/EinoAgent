package config

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type ReActConfig struct {
	LLMConfig LLMConfig `mapstructure:"llmconfig" yaml:"llmconfig"`
}

type LLMConfig struct {
	BaseURL string `mapstructure:"base_url" yaml:"base_url"`
	APIKey  string `mapstructure:"api_key" yaml:"api_key"`
	Model   string `mapstructure:"model" yaml:"model"`
}

// NewConfig 加载完毕后直接把结构体返回
func NewConfig() (*ReActConfig, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")
	if err := v.ReadInConfig(); err != nil {
		zap.S().Errorw("Failed to read config file", "error", err.Error())
		return nil, err
	}

	// 直接分配一个实例
	tmp := new(ReActConfig)
	if err := v.Unmarshal(tmp); err != nil {
		zap.S().Errorw("Failed to unmarshal config", "error", err.Error())
		return nil, err
	}
	return tmp, nil
}
