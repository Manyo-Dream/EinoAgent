package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	cozeloopext "github.com/cloudwego/eino-ext/callbacks/cozeloop"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/coze-dev/cozeloop-go"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load("../.env"); err != nil {
		log.Fatalf("加载环境变量失败：%v", err)
	}

	client, err := cozeloop.NewClient()
	if err != nil {
		panic(err)
	}
	defer client.Close(ctx)

	handler := cozeloopext.NewLoopHandler(client)
	callbacks.AppendGlobalHandlers(handler)

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建聊天模型失败：%v", err)
	}

	pwsTool := NewPwshTool()

	raAgent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools:               []tool.BaseTool{pwsTool},
			ExecuteSequentially: false,
		},
	})
	if err != nil {
		log.Fatalf("创建Agent失败：%v", err)
	}

	// 创建控制台输入读取器
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("请输入您的问题（输入 'exit' 或 'quit' 退出）：")

	for {
		// 读取用户输入
		fmt.Print("You: ")
		userInput, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("读取输入失败：%v", err)
			continue
		}

		// 去除换行符和首尾空格
		userInput = strings.TrimSpace(userInput)

		// 检查退出命令
		if userInput == "exit" || userInput == "quit" {
			fmt.Println("再见！")
			break
		}

		// 跳过空输入
		if userInput == "" {
			continue
		}

		// 调用Agent
		fmt.Print("Agent: ")
		result, err := raAgent.Generate(ctx, []*schema.Message{
			{
				Role:    schema.System,
				Content: "你是一个编程Agent，请使用PowerShell命令工具去解决问题，不需要解释。",
			},
			{
				Role: schema.User,
				Content: userInput,
			},
		})
		if err != nil {
			log.Printf("模型生成结果失败：%v", err)
			continue
		}

		// 输出结果
		fmt.Println(result.Content)
	}
}
