package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

// 查询参数定义
type NameQueryArgs struct {
	Name string `json:"name" jsonschema:"description=查询名称"`
}

// 实现查询逻辑
func getURL(ctx context.Context, args NameQueryArgs) (string, error) {
	GameSet := map[string]string{
		"百度": "wwww.baidu.com",
		"必应": "www.bing.com",
		"谷歌": "www.google.com",
	}
	if args.Name == "" {
		return "", fmt.Errorf("名称不能为空")
	}

	url, exists := GameSet[args.Name]
	if !exists {
		return "", fmt.Errorf("查询结果为空")
	}

	return url, nil
}

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("加载环境变量失败: %v", err)
		return
	}

	// 创建交流模型
	config := openai.ChatModelConfig{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	}

	chatModel, err := openai.NewChatModel(ctx, &config)
	if err != nil {
		log.Fatalf("新建聊天模型失败：%v", err)
		return
	}

	// 创建工具
	toolInfo := &schema.ToolInfo{
		Name: "get_url_byName",
		Desc: "通过名称查询对应的链接",
		ParamsOneOf: schema.NewParamsOneOfByParams(
			map[string]*schema.ParameterInfo{
				"name": {
					Type:     "string",
					Desc:     "需要查询的名称",
					Required: true,
				},
			}),
	}
	urlTool := utils.NewTool(toolInfo, getURL)

	// 模型绑定工具
	err = chatModel.BindTools([]*schema.ToolInfo{toolInfo})
	if err != nil {
		log.Fatalf("模型绑定工具失败：%v", err)
	}

	// 创建工具节点
	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: []tool.BaseTool{urlTool},
	})
	if err != nil {
		log.Fatalf("创建工具节点失败：%v", err)
		return
	}

	// 创建流程链
	chain := compose.NewChain[[]*schema.Message, []*schema.Message]()
	chain.
		AppendChatModel(chatModel, compose.WithNodeName("chat_model")).
		AppendToolsNode(toolsNode, compose.WithNodeName("tools"))

	// 编译流程链
	runner, err := chain.Compile(ctx)
	if err != nil {
		log.Fatalf("编译流程连失败：%v", err)
		return
	}

	// 执行调用
	messages := []*schema.Message{
		schema.UserMessage("请帮我搜索一下谷歌的网页链接"),
	}

	result, err := runner.Invoke(ctx, messages)
	if err != nil {
		log.Fatalf("执行失败：%v", err)
		return
	}

	for _, msg := range result {
		log.Println("AI：", msg.Content)
	}
}
