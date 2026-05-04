package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load("../.env"); err != nil {
		log.Fatalf("加载环境变量失败：%v", err)
		return
	}

	// ============================创建子图============================
	subGraph := compose.NewGraph[map[string]string, *schema.Message]()

	// 创建添加子图节点
	routerLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (output map[string]string, err error) {
			if input["role"] == "normal" {
				return map[string]string{"role": "normal", "content": input["content"]}, nil
			}
			if input["role"] == "sex" {
				return map[string]string{"role": "sex", "content": input["content"]}, nil
			}
			return map[string]string{"role": "normal", "content": input["content"]}, nil
		})
	if err := subGraph.AddLambdaNode("router", routerLambda); err != nil {
		log.Fatalf("创建router节点失败：%v", err)
		return
	}

	sexLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (output []*schema.Message, err error) {
			return []*schema.Message{
				{
					Role:    schema.System,
					Content: "你是一个高冷傲娇的大小姐，每次都会使用傲娇的语气来回答我的问题",
				},
				{
					Role:    schema.User,
					Content: input["content"],
				},
			}, nil
		})
	if err := subGraph.AddLambdaNode("sex", sexLambda); err != nil {
		log.Fatalf("添加sex节点失败：%v", err)
		return
	}

	normalLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (output []*schema.Message, err error) {
			return []*schema.Message{
				{
					Role:    schema.System,
					Content: "你是一个可爱的小姐，每次都会使用可爱的语气来回答我的问题",
				},
				{
					Role:    schema.User,
					Content: input["content"],
				},
			}, nil
		})
	if err := subGraph.AddLambdaNode("normal", normalLambda); err != nil {
		log.Fatalf("添加normal节点失败：%v", err)
		return
	}

	model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建模型失败：%v", err)
		return
	}
	if err := subGraph.AddChatModelNode("model", model); err != nil {
		log.Fatalf("添加model节点失败：%v", err)
		return
	}

	// 连接子图节点
	if err := subGraph.AddEdge(compose.START, "router"); err != nil {
		log.Fatalf("连接start->router失败：%v", err)
		return
	}
	if err := subGraph.AddEdge("sex", "model"); err != nil {
		log.Fatalf("连接sex->model失败：%v", err)
		return
	}
	if err := subGraph.AddEdge("normal", "model"); err != nil {
		log.Fatalf("连接normal->model失败：%v", err)
		return
	}
	if err := subGraph.AddEdge("model", compose.END); err != nil {
		log.Fatalf("连接model->end失败：%v", err)
		return
	}

	// 创建连接分支
	subGraph.AddBranch("router", compose.NewGraphBranch(
		func(ctx context.Context, input map[string]string) (endNode string, err error) {
			if input["role"] == "sex" {
				return "sex", nil
			}
			if input["role"] == "normal" {
				return "normal", nil
			}
			return "normal", nil
		},
		map[string]bool{
			"sex":    true,
			"normal": true,
		}),
	)

	// ============================创建主图============================
	mainGraph := compose.NewGraph[map[string]string, *schema.Message]()

	// 创建添加连接mainrouter节点
	mainRouterLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (output map[string]string, err error) {
			if input["role"] == "normal" {
				return map[string]string{"role": "normal", "content": input["content"]}, nil
			}
			if input["role"] == "sex" {
				return map[string]string{"role": "sex", "content": input["content"]}, nil
			}
			if input["role"] == "nochat" {
				return map[string]string{"role": "nochat", "content": input["content"]}, nil
			}
			return map[string]string{"role": "normal", "content": input["content"]}, nil
		})
	if err := mainGraph.AddLambdaNode("mainrouter", mainRouterLambda); err != nil {
		log.Fatalf("添加mainrouter节点失败：%v", err)
		return
	}

	// 创建nochat节点
	nochatLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (out *schema.Message, err error) {
			return &schema.Message{
				Role:    schema.Assistant,
				Content: input["content"],
			}, nil
		})
	if err := mainGraph.AddLambdaNode("nochat", nochatLambda); err != nil {
		log.Fatalf("添加nochat节点失败：%v", err)
		return
	}

	// 添加子图
	if err := mainGraph.AddGraphNode("subGraph", subGraph); err != nil {
		log.Fatalf("添加subGraph失败：%v", err)
		return
	}

	// 连接主图节点、子图
	if err := mainGraph.AddEdge(compose.START, "mainrouter"); err != nil {
		log.Fatalf("连接start->mainrouter失败：%v", err)
		return
	}
	if err := mainGraph.AddEdge("nochat", compose.END); err != nil {
		log.Fatalf("连接nochat->end失败：%v", err)
		return
	}
	if err := mainGraph.AddEdge("subGraph", compose.END); err != nil {
		log.Fatalf("连接subGraph->end失败：%v", err)
		return
	}

	// 创建添加连接branch分支
	mainGraph.AddBranch("mainrouter", compose.NewGraphBranch(
		func(ctx context.Context, input map[string]string) (endNode string, err error) {
			if input["role"] == "nochat" {
				return "nochat", nil
			}
			return "subGraph", nil
		},
		map[string]bool{
			"nochat":   true,
			"subGraph": true,
		}),
	)

	// 编译图
	runner, err := mainGraph.Compile(ctx)
	if err != nil {
		log.Fatalf("编译图失败：%v", err)
		return
	}

	// 运行
	result, err := runner.Invoke(ctx, map[string]string{
		"role":    "cute",
		"content": "妹妹好啊",
	})
	if err != nil {
		log.Fatalf("运行失败：%v", err)
		return
	}
	fmt.Println("结果:", result.Content)
}
