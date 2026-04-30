package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

type State struct {
	History map[string]any
}

func newState(ctx context.Context) *State {
	return &State{
		History: make(map[string]any),
	}
}

func newCallbackHandler() callbacks.Handler {
	callbackHandler := callbacks.NewHandlerBuilder().
		OnStartFn(
			func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
				fmt.Printf("节点：%v，输入：%v\n", info.Component, input)
				return ctx
			}).
		OnEndFn(
			func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
				fmt.Printf("节点：%v，输出：%v\n", info.Component, output)
				return ctx
			}).
		Build()
	return callbackHandler
}

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("加载环境变量失败：%v", err)
		return
	}

	// 创建流程图
	g := compose.NewGraph[map[string]string, *schema.Message](
		compose.WithGenLocalState(newState))

	// 创建节点
	lambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (output map[string]string, err error) {
			// 节点内部创建State
			_ = compose.ProcessState[*State](ctx, func(ctx context.Context, state *State) error {
				state.History["tsundere_action"] = "我喜欢你"
				state.History["cute_action"] = "摸摸头"
				return nil
			})

			if input["role"] == "tsundere" {
				return map[string]string{"role": "tsundere", "content": input["content"]}, nil
			}
			if input["role"] == "cute" {
				return map[string]string{"role": "cute", "content": input["content"]}, nil
			}
			return map[string]string{"role": "user", "content": input["content"]}, nil
		})

	tsundereLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (out []*schema.Message, err error) {
			// 在内部加入State
			_ = compose.ProcessState[*State](ctx, func(ctx context.Context, state *State) error {
				input["content"] = input["content"] + state.History["cute_action"].(string)
				return nil
			})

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

	// cute的预处理器，在外部加入State
	cutePreHandler := func(ctx context.Context, input map[string]string, state *State) (map[string]string, error) {
		input["content"] = input["content"] + state.History["cute_action"].(string)
		return input, nil
	}

	cuteLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]string) (out []*schema.Message, err error) {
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

	model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		Model:   os.Getenv("OPENAI_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建模型失败：%v", err)
		return
	}

	// 添加节点
	if err = g.AddLambdaNode("lambda", lambda); err != nil {
		log.Fatalf("添加lambda节点失败：%v", err)
		return
	}

	// 已经通过内部加入State
	if err = g.AddLambdaNode("tsundere", tsundereLambda); err != nil {
		log.Fatalf("添加tsundereLambda节点失败：%v", err)
		return
	}

	// 通过外部加入State
	if err = g.AddLambdaNode("cute", cuteLambda, compose.WithStatePreHandler(cutePreHandler)); err != nil {
		log.Fatalf("添加cuteLambda节点失败：%v", err)
		return
	}

	if err = g.AddChatModelNode("model", model); err != nil {
		log.Fatalf("添加聊天节点失败：%v", err)
		return
	}

	// 创建并添加分支
	g.AddBranch("lambda", compose.NewGraphBranch(
		func(ctx context.Context, input map[string]string) (endNode string, err error) {
			if input["role"] == "tsundere" {
				return "tsundere", nil
			}
			if input["role"] == "cute" {
				return "cute", nil
			}
			return "tsundere", nil
		},
		map[string]bool{
			"tsundere": true,
			"cute":     true,
		}))

	// 连接节点
	if err = g.AddEdge(compose.START, "lambda"); err != nil {
		log.Fatalf("连接start->lambda失败：%v", err)
		return
	}

	if err = g.AddEdge("tsundere", "model"); err != nil {
		log.Fatalf("连接tsundere->model失败：%v", err)
		return
	}

	if err = g.AddEdge("cute", "model"); err != nil {
		log.Fatalf("连接cute->model失败：%v", err)
		return
	}

	if err = g.AddEdge("model", compose.END); err != nil {
		log.Fatalf("连接model->end失败：%v", err)
		return
	}

	// 编译流程图
	runner, err := g.Compile(ctx)
	if err != nil {
		log.Fatalf("流程图编译失败：%v", err)
		return
	}

	// 编译流程图
	input := map[string]string{
		"role":    "cute",
		"content": "你好啊",
	}

	// 运行流程图
	answer, err := runner.Invoke(
		ctx,
		input,
		compose.WithCallbacks(newCallbackHandler()),
	)
	if err != nil {
		log.Fatalf("流程图运行失败：%v", err)
		return
	}

	fmt.Println(answer.Content)
}
