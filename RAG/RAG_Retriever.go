package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino-ext/components/retriever/milvus2"
	"github.com/cloudwego/eino-ext/components/retriever/milvus2/search_mode"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

func NewOpenaiRetriever(ctx context.Context, embedder *openai.Embedder) *milvus2.Retriever {
	retriever, err := milvus2.NewRetriever(ctx, &milvus2.RetrieverConfig{
		ClientConfig: &milvusclient.ClientConfig{
			Address:  os.Getenv("MILVUS_ADDR"),
			Username: os.Getenv("MILVUS_USERNAME"),
			Password: os.Getenv("MILVUS_PASSWORD"),
		},
		Collection:  "test",
		VectorField: "vector",
		TopK:        3,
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
		return nil
	}
	log.Print("创建召回器成功")
	return retriever
}
