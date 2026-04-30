package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

type QueryUserArgs struct {
	Name string `json:"name" jsonschema:"description=用户姓名"`
}

// 实现工具逻辑
func queryUserEmail(ctx context.Context, args QueryUserArgs) (string, error) {
	return fmt.Sprintf(`{"user_id":"%s","company":"bytedance","position":"CEO"}`, args.Name), nil
}

func main() {
	ctx := context.Background()

	// 创建工具信息
	toolInfo := &schema.ToolInfo{
		Name: "query_user_email",
		Desc: "根据用户姓名查询用户邮箱信息",
		ParamsOneOf: schema.NewParamsOneOfByParams(
			map[string]*schema.ParameterInfo{
				"name": {
					Type:     "string",
					Desc:     "用户姓名",
					Required: true,
				},
			}),
	}

	// 使用工具构造器创建工具
	tool := utils.NewTool(toolInfo, queryUserEmail)
	fmt.Println(tool.Info(ctx))
}
