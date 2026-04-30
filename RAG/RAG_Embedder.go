package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
)

func NewOpenaiEmbedder(ctx context.Context) *openai.Embedder {
	embedder, err := openai.NewEmbedder(ctx, &openai.EmbeddingConfig{
		APIKey:  os.Getenv("EMBEDDER_API_KEY"),
		BaseURL: os.Getenv("EMBEDDER_BASE_URL"),
		Model:   os.Getenv("EMBEDDER_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建嵌入器失败：%v", err)
		return nil
	}
	log.Print("创建嵌入器成功")
	return embedder
}
