package tools

import (
	"context"
	"encoding/json"
	"os/exec"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type PwshTool struct {
}

type PwshParams struct {
	Command string `json:"command"`
	WorkDir string `json:"work_dir"`
}

func NewPwshTool() tool.InvokableTool {
	return &PwshTool{}
}

func (pwsh *PwshTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "pwsh",
		Desc: "执行pwsh命令",
		ParamsOneOf: schema.NewParamsOneOfByParams(
			map[string]*schema.ParameterInfo{
				"command": {
					Type:     "string",
					Desc:     "要执行的pwsh命令",
					Required: true,
				},
				"workDir": {
					Type:     "string",
					Desc:     "当前所在目录",
					Required: false,
				},
			}),
	}, nil
}

func (pwsh *PwshTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params PwshParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, "pwsh", "-NoProfile", "-Command", params.Command)
	if params.WorkDir != "" {
		cmd.Dir = params.WorkDir
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), err
	}
	return string(output), nil
}
