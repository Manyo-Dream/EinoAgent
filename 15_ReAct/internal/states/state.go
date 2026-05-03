package states

import (
	"context"

	"github.com/cloudwego/eino/schema"
)

type State struct {
	Messages        []*schema.Message
	MaxSteps        int
	CurrentStep     int
	ToolCallPending bool
	FinalAnswer     string
}

func NewReActState(ctx context.Context, maxSteps int) *State {
	return &State{
		Messages:        []*schema.Message{},
		MaxSteps:        maxSteps,
		CurrentStep:     0,
		ToolCallPending: false,
		FinalAnswer:     "",
	}
}

func (s *State) AddMessage(msg *schema.Message) {
	s.Messages = append(s.Messages, msg)
}

func (s *State) CanContinue() bool {
	return s.CurrentStep < s.MaxSteps
}

func (s *State) AddStep() {
	s.CurrentStep++
}

func (s *State)IsFinished() bool {
	return !s.ToolCallPending || !s.CanContinue()
}