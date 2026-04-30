package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino-ext/components/indexer/milvus2"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

func NewOpenaiIndexer(ctx context.Context, embedder *openai.Embedder) *milvus2.Indexer {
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
		return nil
	}
	log.Print("创建索引器成功")
	return indexer
}
