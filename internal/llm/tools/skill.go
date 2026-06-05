package tools

import (
	"context"
	"encoding/json"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/JePhyllisCyber/AutoAgent/internal/skill"
)

type skillParams struct {
	Name string `json:"name"`
}

type skillTool struct{}

func NewSkillTool() BaseTool {
	return &skillTool{}
}

func (t *skillTool) Info() ToolInfo {
	return ToolInfo{
		Name:        "use_skill",
		Description: "Load a skill's full instruction set. Returns the SKILL.md content so you can follow its workflow.",
		Parameters: map[string]any{
			"name": map[string]any{
				"type":        "string",
				"description": "The exact name of the skill to load (e.g. brainstorming, systematic-debugging)",
			},
		},
		Required: []string{"name"},
	}
}

func (t *skillTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var params skillParams
	if err := json.Unmarshal([]byte(call.Input), &params); err != nil {
		return NewTextErrorResponse("invalid parameters: " + err.Error()), nil
	}
	if params.Name == "" {
		return NewTextErrorResponse("name is required"), nil
	}

	cfg := config.Get()
	content, err := skill.Content(cfg.Data.Directory, params.Name)
	if err != nil {
		return NewTextErrorResponse("skill not found: " + params.Name), nil
	}

	return NewTextResponse(content), nil
}
