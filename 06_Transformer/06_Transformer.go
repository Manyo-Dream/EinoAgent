package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/semantic"
	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("加载环境变量失败：%v", err)
		return
	}

	// 创建嵌入器
	embedder, err := openai.NewEmbedder(ctx, &openai.EmbeddingConfig{
		APIKey:  os.Getenv("EMBEDDER_API_KEY"),
		BaseURL: os.Getenv("EMBEDDER_BASE_URL"),
		Model:   os.Getenv("EMBEDDER_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建嵌入器失败：%v", err)
		return
	}

	// 创建语义分割器
	splitter, err := semantic.NewSplitter(ctx, &semantic.Config{
		Embedding:    embedder,
		BufferSize:   10,
		MinChunkSize: 300,
		Percentile:   0.95,
		Separators:   []string{"\n\n", "\n", "。", "！", "？", ". ", "! ", "? "},
	})
	if err != nil {
		log.Fatalf("创建语义分割器失败：%v", err)
	}

	// 准备测试文档
	docs := []*schema.Document{
		{
			ID:      "doc5",
			Content: `李荣浩现身直播间钓鱼开播前调侃我一定要把手机固定好，我要靠它导航出去后手机不慎掉入水中，直播间10万网友呼吁救我……李荣浩钓鱼直播手机落水后续：人没事，手机捞回，平安到家4月21日晚，歌手李荣浩的一场户外钓鱼直播发生意外，直播过程中，架在岸边的手机不慎滑落水中，画面瞬间黑屏，直播就此中断，这一突发状况被众多在线观众全程围观。事发后，不少网友都在担心李荣浩的安全，以及他是否会为了捞手机发生意外。没过多久，李荣浩就在社交平台发布视频回应了此事，他语气轻松地表示：人没事，手机捞回来了，已经到家了，给关心此事的网友们报了平安。这场直播里，李荣浩原本是在户外进行钓鱼直播，和粉丝分享休闲时光（主包当时点进去以为是哪儿个高度模仿李荣浩的），没想到架在岸边的手机没能固定稳妥，最终滑落进水，导致直播突然终止。而手机成功捞回且无大碍的结果，不少人们调侃“这波是手机和人都平安”。`,
		},
	}

	// 执行分割
	splits, err := splitter.Transform(ctx, docs)
	if err != nil {
		log.Fatalf("分割文档失败：%v", err)
	}

	// 打印结果
	for i, split := range splits {
		log.Printf("[分割结果%d]：%v", i+1, split)
	}
}
