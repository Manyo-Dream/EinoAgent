package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
	"github.com/milvus-io/milvus/client/v2/milvusclient"

	milvus2 "github.com/cloudwego/eino-ext/components/indexer/milvus2"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("获取环境变量失败：%v", err)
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

	// 创建索引器
	indexer, err := milvus2.NewIndexer(ctx, &milvus2.IndexerConfig{
		ClientConfig: &milvusclient.ClientConfig{
			Address:  os.Getenv("MILVUS_ADDR"),
			Username: os.Getenv("MILVUS_USERNAME"),
			Password: os.Getenv("MILVUS_PASSWORD"),
		},
		Collection: "test",

		Vector: &milvus2.VectorConfig{
			Dimension:    4096, // 与 embedding 模型维度匹配
			MetricType:   milvus2.COSINE,
			IndexBuilder: milvus2.NewHNSWIndexBuilder().WithM(16).WithEfConstruction(200),
		},
		Embedding: embedder,
	})
	if err != nil {
		log.Fatalf("创建索引器失败：%v", err)
		return
	}
	log.Printf("Indexer created successfully")

	// 存储文档
	docs := []*schema.Document{
		{
			ID:      "doc3",
			Content: "在雪山偶遇被皮箱传送的小洛克，并将他送回",
			MetaData: map[string]any{
				"category": "数据库",
				"year":     2026,
			},
		},
		{
			ID:      "doc4",
			Content: "小洛克应该是全游戏最可爱的人了，话说这封表白信看完不亚于吃了一发无量空处",
		},
	}

	// 储存文本向量
	ids, err := indexer.Store(ctx, docs)
	if err != nil {
		log.Fatalf("储存失败：%v", err)
		return
	}
	log.Printf("储存成功，索引: %v", ids)
}
