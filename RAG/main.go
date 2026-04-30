package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("获取环境变量失败：%v", err)
		return
	}

	embedder := NewOpenaiEmbedder(ctx)
	// indexer := NewOpenaiIndexer(ctx, embedder)
	retriever := NewOpenaiRetriever(ctx, embedder)
	splitter := NewOpenaiTransformer(ctx, embedder)

	// 准备文档
	content, err := os.ReadFile("./content.txt")
	if err != nil {
		log.Fatalf("读取文档失败：%v", err)
	}

	docs := []*schema.Document{
		{
			ID:      "doc6",
			Content: string(content),
		},
	}

	// 进行语义分词
	splits, err := splitter.Transform(ctx, docs)
	if err != nil {
		log.Fatal(err)
	}

	for i, reslut := range splits {
		reslut.ID = docs[0].ID + "_" + strconv.Itoa(i)
	}

	// // 进行嵌入
	// idxs, err := indexer.Store(ctx, splits)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// log.Println(idxs)

	// 进行召回
	results, err := retriever.Retrieve(ctx, "该实习生的身份和当前状态是什么？")
	if err != nil {
		log.Fatal(err)
	}
	for i, result := range results {
		log.Printf("结果%v：%v，得分%v", i+1, result.Content, result.Score())
	}
}