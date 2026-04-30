package state

import "github.com/cloudwego/eino/schema"

type AgentState struct {
	Messages    []*schema.Message
	MaxSteps    int
	CurrentStep int
}

func NewAgentState(systemPrompt string, maxSteps int) *AgentState {
	return &AgentState{
		Messages:    []*schema.Message{schema.SystemMessage(systemPrompt)},
		MaxSteps:    maxSteps,
		CurrentStep: 0,
	}
}
