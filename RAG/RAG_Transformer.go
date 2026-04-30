package main

import (
	"context"
	"log"

	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/semantic"
	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino/components/document"
)

func NewOpenaiTransformer(ctx context.Context, embedder *openai.Embedder) document.Transformer {
	splitter, err := semantic.NewSplitter(ctx, &semantic.Config{
		Embedding:    embedder,
		BufferSize:   10,
		MinChunkSize: 300,
		Percentile:   0.95,
		Separators:   []string{"\n\n", "\n", "。", "！", "？", ". ", "! ", "? "},
	})
	if err != nil {
		log.Fatalf("创建语义分割器失败：%v", err)
		return nil
	}
	log.Print("创建语义分割器成功")
	return splitter
}
