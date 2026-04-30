package models

import (
	"ReActwithGraph/config"
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

func NewChatModel(ctx context.Context, agentConfig *config.AgentConfig) (model.ToolCallingChatModel, error) {
	llmConfig := &openai.ChatModelConfig{
		BaseURL: agentConfig.LLMConfig.BaseURL,
		APIKey:  agentConfig.LLMConfig.APIKey,
		Model:   agentConfig.LLMConfig.Model,
	}
	chatModel, err := openai.NewChatModel(ctx, llmConfig)
	if err != nil {
		return nil, err
	}
	return chatModel, nil
}
