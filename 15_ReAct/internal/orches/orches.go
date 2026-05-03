package orches

import (
	"ReAct/config"
	"ReAct/internal/lambdas"
	"ReAct/internal/models"
	"ReAct/internal/states"
	"ReAct/internal/tools"
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func NewReActGraph(ctx context.Context, config *config.ReActConfig) (compose.Runnable[[]*schema.Message, *schema.Message], error) {
	// 初始化模型
	chathModel, err := models.NewChatModel(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("初始化模型失败: %w", err)
	}

	// 传递工具信息
	pswhTool := tools.NewPwshTool(ctx)
	toolInfo, err := pswhTool.Info(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取工具信息失败: %w", err)
	}
	toolsInfo := []*schema.ToolInfo{toolInfo}
	chathModelWithTools, err := chathModel.WithTools(toolsInfo)
	if err != nil {
		return nil, fmt.Errorf("绑定工具失败: %v", err)
	}

	// 创建工具节点
	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: []tool.BaseTool{pswhTool},
	})
	if err != nil {
		return nil, fmt.Errorf("创建工具节点失败: %w", err)
	}

	// 创建Graph
	graph := compose.NewGraph[[]*schema.Message, *schema.Message](
		compose.WithGenLocalState(
			func(ctx context.Context) *states.State {
				return states.NewReActState(ctx, 10)
			}),
	)

	// 在图中添加节点
	// 添加chat
	err = graph.AddChatModelNode("chat_model", chathModelWithTools, compose.WithStatePreHandler(lambdas.ModelPreHandle))
	if err != nil {
		return nil, err
	}

	// 添加tool
	err = graph.AddToolsNode("tools", toolsNode, compose.WithStatePreHandler(lambdas.ToolPreHandle))
	if err != nil {
		return nil, err
	}

	// 编排
	// START -> ChatModel
	err = graph.AddEdge(compose.START, "chat_model")
	if err != nil {
		return nil, err
	}

	// ChatModel -> Branch
	// ChatModel -> tools
	//         └ -> END
	graph.AddBranch("chat_model", compose.NewGraphBranch(
		func(ctx context.Context, msg *schema.Message) (string, error) {
			if msg == nil {
				return compose.END, fmt.Errorf("received nil message")
			}
			if len(msg.ToolCalls) > 0 {
				return "tools", nil
			}
			return compose.END, nil
		},
		map[string]bool{
			"tools":     true,
			compose.END: true,
		},
	))

	// tools -> ChatModel
	err = graph.AddEdge("tools", "chat_model")
	if err != nil {
		return nil, err
	}

	runner, err := graph.Compile(ctx)
	if err != nil {
		return nil, fmt.Errorf("编译Graph失败: %w", err)
	}

	return runner, nil
}
