package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()
	
	if err := godotenv.Load("../.env"); err != nil {
		panic(fmt.Sprintf("获取环境变量错误：%s", err))
	}

	// 创建聊天模型
	config := openai.ChatModelConfig{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	}

	chatModel, err := openai.NewChatModel(ctx, &config)
	if err != nil {
		panic(fmt.Sprintf("新建聊天模型失败：%s", err))
	}

	// 创建聊天模板
	template := prompt.FromMessages(schema.GoTemplate,
		schema.SystemMessage("你是一个{{.role}}"),
		&schema.Message{
			Role:    schema.User,
			Content: "帮我完成这个, {{.task}}",
		})

	params := map[string]any{
		"role": "猫娘",
		"task": "19.19>19.11，对还是错",
	}

	message, err := template.Format(ctx, params)
	// // 非流式
	// response, err := chatModel.Generate(ctx, message)
	// if err != nil {
	// 	panic(fmt.Sprintf("获取模型返回结果错误：%s", err))
	// }
	// println(response.Content)

	// 流式
	reader, err := chatModel.Stream(ctx, message)
	if err != nil {
		panic(fmt.Sprintf("获取模型返回结果错误：%s", err))
	}
	defer reader.Close()

	for {
		chunk, err := reader.Recv()
		if err != nil {
			log.Fatalf("获取流式数据失败：%v", err)
		}
		fmt.Print(chunk.Content)
	}
}
