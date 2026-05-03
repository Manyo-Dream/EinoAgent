package main

import (
	"ReAct/config"
	"ReAct/internal/orches"
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	reActConfig, err := config.NewConfig()
	if err != nil {
		log.Fatalf("新建配置失败: %v", err)
	}

	reActRunner, err := orches.NewReActGraph(ctx, reActConfig)
	if err != nil {
		log.Fatalf("Agent构建失败: %v", err)
	}

	userMessage := []*schema.Message{
		{
			Role: schema.System,
			Content: "你是一个编程Agent，请使用PowerShell命令工具去解决问题",
		},
		{
			Role: schema.User,
			Content: "在当前文件夹新建txt文件",
		},
	}

	result, err := reActRunner.Invoke(ctx, userMessage)
	if err != nil {
		log.Fatalf("ReAct执行失败: %v", err)
	}

	fmt.Println(result.Content)
}
