package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino-ext/components/retriever/milvus2"
	"github.com/cloudwego/eino-ext/components/retriever/milvus2/search_mode"
	"github.com/joho/godotenv"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("加载环境变量失败：%v", err)
		return
	}

	// 创建 embedding 模型
	embedder, err := openai.NewEmbedder(ctx, &openai.EmbeddingConfig{
		APIKey:  os.Getenv("EMBEDDER_API_KEY"),
		BaseURL: os.Getenv("EMBEDDER_BASE_URL"),
		Model:   os.Getenv("EMBEDDER_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建嵌入器失败：%v", err)
		return
	}

	// 创建召回器
	retriever, err := milvus2.NewRetriever(ctx, &milvus2.RetrieverConfig{
		ClientConfig: &milvusclient.ClientConfig{
			Address:  os.Getenv("MILVUS_ADDR"),
			Username: os.Getenv("MILVUS_USERNAME"),
			Password: os.Getenv("MILVUS_PASSWORD"),
		},
		Collection:  "test",
		VectorField: "vector",
		TopK:        4,
		Embedding:   embedder,
		SearchMode:  search_mode.NewApproximate(milvus2.COSINE),
		OutputFields: []string{
			"id",
			"content",
			"metadata",
		},
	})
	if err != nil {
		log.Fatalf("创建召回器失败：%v", err)
		return
	}

	// 获取召回结果
	results, err := retriever.Retrieve(ctx, "eino库是什么")
	if err != nil {
		log.Fatalf("召回结果失败：%v", err)
	}
	for i, result := range results {
		log.Printf("结果%d：%s。向量相似度：%v", i+1, result.Content, result.Score())
	}
}
