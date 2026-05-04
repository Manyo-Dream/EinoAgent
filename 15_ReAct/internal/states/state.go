package states

import (
	"context"

	"github.com/cloudwego/eino/schema"
)

type State struct {
	Messages        []*schema.Message
}

func NewReActState(ctx context.Context, maxSteps int) *State {
	return &State{
		Messages:        []*schema.Message{},
	}
}

func (s *State) AddMessage(msg *schema.Message) {
	s.Messages = append(s.Messages, msg)
}
