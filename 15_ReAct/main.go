package main

import (
	"ReActwithGraph/config"
	"ReActwithGraph/internal/models"
	"ReActwithGraph/internal/state"
	"ReActwithGraph/internal/tools"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	agentConfig, err := config.NewConfig()
	if err != nil {
		log.Fatalf("构建config失败: %v", err)
	}

	agentModel, err := models.NewChatModel(ctx, agentConfig)
	if err != nil {
		log.Fatalf("构建agentModel失败: %v", err)
	}

	pwshTool := tools.NewPwshTool()
	pwshToolInfo, err := pwshTool.Info(ctx)
	if err != nil {
		log.Fatalf("获取tool info失败: %v", err)
	}

	agentModel, err = agentModel.WithTools([]*schema.ToolInfo{pwshToolInfo})
	if err != nil {
		log.Fatalf("绑定工具失败: %v", err)
	}

	agentState := state.NewAgentState("你是一个助手，可以使用pwsh命令来执行任务。输出请用中文。", 10)

	var userInput string
	if len(os.Args) > 1 {
		userInput = os.Args[1]
	} else {
		fmt.Print("You: ")
		fmt.Scanln(&userInput)
	}

	agentState.Messages = append(agentState.Messages, schema.UserMessage(userInput))

	for agentState.CurrentStep < agentState.MaxSteps {
		agentState.CurrentStep++
		log.Printf("[Step %d/%d] 调用模型...", agentState.CurrentStep, agentState.MaxSteps)

		resp, err := agentModel.Generate(ctx, agentState.Messages)
		if err != nil {
			log.Fatalf("模型调用失败: %v", err)
		}

		agentState.Messages = append(agentState.Messages, resp)

		if len(resp.ToolCalls) == 0 {
			fmt.Println(resp.Content)
			return
		}

		log.Printf("[Step %d/%d] 模型请求调用 %d 个工具", agentState.CurrentStep, agentState.MaxSteps, len(resp.ToolCalls))
		for _, tc := range resp.ToolCalls {
			log.Printf("调用工具: %s(%s)", tc.Function.Name, tc.Function.Arguments)
			result, err := pwshTool.InvokableRun(ctx, tc.Function.Arguments)
			toolResult := result
			if err != nil {
				toolResult = fmt.Sprintf("错误: %v\n输出: %s", err, result)
			}
			agentState.Messages = append(agentState.Messages,
				schema.ToolMessage(toolResult, tc.ID, schema.WithToolName(tc.Function.Name)))
		}
	}

	log.Fatalf("达到最大步数限制 (%d)", agentState.MaxSteps)
}
