package models

import (
	"ReAct/config"
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

func NewChatModel(ctx context.Context, Config *config.ReActConfig) (model.ToolCallingChatModel, error) {
	llmConfig := &openai.ChatModelConfig{
		BaseURL: Config.LLMConfig.BaseURL,
		APIKey:  Config.LLMConfig.APIKey,
		Model:   Config.LLMConfig.Model,
	}
	chatModel, err := openai.NewChatModel(ctx, llmConfig)
	if err != nil {
		return nil, err
	}
	return chatModel, nil
}
