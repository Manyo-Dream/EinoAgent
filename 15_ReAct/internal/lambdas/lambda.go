package lambdas

import (
	"ReAct/internal/states"
	"context"

	"github.com/cloudwego/eino/schema"
)

func ModelPreHandle(ctx context.Context, input []*schema.Message, state *states.State) ([]*schema.Message, error) {
	state.Messages = append(state.Messages, input...)
	return state.Messages, nil
}

func ModelPostHandle(ctx context.Context, output *schema.Message, state *states.State) (*schema.Message, error) {
	state.Messages = append(state.Messages, output)
	return output, nil
}
