package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("获取环境变量失败：%v", err)
		return
	}

	embedder, err := openai.NewEmbedder(ctx, &openai.EmbeddingConfig{
		APIKey:  os.Getenv("EMBEDDER_API_KEY"),
		BaseURL: os.Getenv("EMBEDDER_BASE_URL"),
		Model:   os.Getenv("EMBEDDER_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建嵌入器失败：%v", err)
		return
	}

	texts := []string{
		"今天武汉的天气怎么样",
		"今天晚上吃什么",
	}

	embeddings, err := embedder.EmbedStrings(ctx, texts)
	if err != nil {
		log.Fatalf("文本嵌入过程失败：%v", err)
		return
	}

	for i, embedding := range embeddings {
		log.Printf("文本%v的向量维度为%d", i+1, len(embedding))
	}
}
