package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/compose"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatalf("加载环境变量失败：%v", err)
		return
	}

	// 新建流程图
	g := compose.NewGraph[string, string]()

	// 创建节点
	lambda0 := compose.InvokableLambda(
		func(ctx context.Context, input string) (output string, err error) {
			switch input {
			case "1":
				return "1+1是多少？", nil
			case "2":
				return "1+2是多少？", nil
			case "3":
				return "1+3是多少？", nil
			}
			return "", nil
		})

	lambda1 := compose.InvokableLambda(
		func(ctx context.Context, input string) (output string, err error) {
			return "2", nil
		})

	lambda2 := compose.InvokableLambda(
		func(ctx context.Context, input string) (output string, err error) {
			return "3", nil
		})

	lambda3 := compose.InvokableLambda(
		func(ctx context.Context, input string) (output string, err error) {
			return "4", nil
		})

	// 添加节点
	if err := g.AddLambdaNode("lambda0", lambda0); err != nil {
		log.Fatalf("添加节点lambda0失败：%v", err)
		return
	}

	if err := g.AddLambdaNode("lambda1", lambda1); err != nil {
		log.Fatalf("添加节点lambda1失败：%v", err)
		return
	}

	if err := g.AddLambdaNode("lambda2", lambda2); err != nil {
		log.Fatalf("添加节点lambda2失败：%v", err)
		return
	}

	if err := g.AddLambdaNode("lambda3", lambda3); err != nil {
		log.Fatalf("添加节点lambda3失败：%v", err)
		return
	}

	// 加入分支节点
	modelPostBranchCondition := func(ctx context.Context, input string) (output string, err error) {
		switch input {
		case "1+1是多少？":
			return "lambda1", nil
		case "1+2是多少？":
			return "lambda2", nil
		case "1+3是多少？":
			return "lambda3", nil
		}
		return compose.END, nil
	}

	err = g.AddBranch("lambda0", compose.NewGraphBranch(
		modelPostBranchCondition,
		map[string]bool{
			"lambda1":   true,
			"lambda2":   true,
			"lambda3":   true,
			compose.END: true,
		},
	))
	if err != nil {
		log.Fatalf("创建分支节点失败：%v", err)
		return
	}

	// 链接节点
	if err = g.AddEdge(compose.START, "lambda0"); err != nil {
		log.Fatalf("连接strat节点失败：%v", err)
		return
	}
	if err = g.AddEdge("lambda1", compose.END); err != nil {
		log.Fatalf("连接lambda1节点失败：%v", err)
		return
	}
	if err = g.AddEdge("lambda2", compose.END); err != nil {
		log.Fatalf("连接lambda2节点失败：%v", err)
		return
	}
	if err = g.AddEdge("lambda3", compose.END); err != nil {
		log.Fatalf("连接lambda3节点失败：%v", err)
		return
	}

	// 编译流程图
	runner, err := g.Compile(ctx)
	if err != nil {
		log.Fatalf("编译流程图失败：%v", err)
		return
	}

	// 运行
	answer, err := runner.Invoke(ctx, "3")
	if err != nil {
		log.Fatalf("流程图运行失败：%v", err)
		return
	}

	fmt.Println(answer)
}
