package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

/*

*/

func main() {
	ctx := context.Background()

	if err := godotenv.Load(".env"); err != nil {
		panic(fmt.Sprintf("获取环境变量错误：%s", err))
	}

	config := openai.ChatModelConfig{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	}

	chatModel, err := openai.NewChatModel(ctx, &config)
	if err != nil {
		panic(fmt.Sprintf("新建聊天模型失败：%s", err))
	}

	input := []*schema.Message{
		schema.SystemMessage("你是一个JK猫娘"),
		schema.UserMessage("你是谁"),
	}

	// // 非流式
	// response, err := model.Generate(ctx, input)
	// if err != nil {
	// 	panic(fmt.Sprintf("获取模型返回结果错误：%s", err))
	// }
	// println(response.Content)

	// 流式
	reader, err := chatModel.Stream(ctx, input)
	if err != nil {
		panic(fmt.Sprintf("获取模型返回结果错误：%s", err))
	}
	defer reader.Close()

	for {
		chunk, err := reader.Recv()
		if err != nil {
			panic(fmt.Sprintf("获取流式数据失败：%s", err))
		}
		fmt.Print(chunk.Content)
	}
}
