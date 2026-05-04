package main

import (
	"ReAct/config"
	"ReAct/internal/orches"
	"ReAct/internal/states"
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 获取配置
	reActConfig, err := config.NewConfig()
	if err != nil {
		log.Fatalf("新建配置失败: %v", err)
	}

	// 新建State
	state := states.NewReActState(ctx, 10)

	// 定义系统提示词
	systemPrompt := schema.Message{
		Role:    schema.System,
		Content: "你是一个编程Agent，请使用PowerShell命令工具去解决问题",
	}
	state.AddMessage(&systemPrompt)

	// 新建ReAct
	reActRunner, err := orches.NewReAct(ctx, reActConfig, state)
	if err != nil {
		log.Fatalf("Agent构建失败: %v", err)
	}

	var inputMessage string
	for {
		reader := bufio.NewReader(os.Stdin)
		inputMessage, _ = reader.ReadString('\n')
		inputMessage = strings.TrimSpace(inputMessage)

		userMessage := []*schema.Message{
			{
				Role:    schema.User,
				Content: inputMessage,
			},
		}

		result, err := reActRunner.Invoke(ctx, userMessage)
		if err != nil {
			log.Fatalf("ReAct执行失败: %v", err)
		}

		fmt.Println(result.Content)
	}
}
