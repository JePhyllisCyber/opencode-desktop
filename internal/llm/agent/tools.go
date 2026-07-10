package agent

import (
	"context"

	"github.com/JePhyllisCyber/AutoAgent/internal/history"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/tools"
	"github.com/JePhyllisCyber/AutoAgent/internal/lsp"
	"github.com/JePhyllisCyber/AutoAgent/internal/message"
	"github.com/JePhyllisCyber/AutoAgent/internal/permission"
	"github.com/JePhyllisCyber/AutoAgent/internal/session"
)

func CoderAgentTools(
	permissions permission.Service,
	sessions session.Service,
	messages message.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
) []tools.BaseTool {
	ctx := context.Background()
	otherTools := GetMcpTools(ctx, permissions)
	if len(lspClients) > 0 {
		otherTools = append(otherTools, tools.NewDiagnosticsTool(lspClients))
	}
	return append(
		[]tools.BaseTool{
			tools.NewBashTool(permissions),
			tools.NewEditTool(lspClients, permissions, history),
			tools.NewFetchTool(permissions),
			tools.NewGlobTool(permissions),
			tools.NewGrepTool(permissions),
			tools.NewLsTool(permissions),
			tools.NewSourcegraphTool(),
			tools.NewViewTool(lspClients, permissions),
			tools.NewPatchTool(lspClients, permissions, history),
			tools.NewWriteTool(lspClients, permissions, history),
			NewAgentTool(sessions, messages, lspClients, permissions),
			tools.NewSkillTool(),
		}, otherTools...,
	)
}

func TaskAgentTools(lspClients map[string]*lsp.Client, permissions permission.Service) []tools.BaseTool {
	return []tools.BaseTool{
		tools.NewGlobTool(permissions),
		tools.NewGrepTool(permissions),
		tools.NewLsTool(permissions),
		tools.NewSourcegraphTool(),
		tools.NewViewTool(lspClients, permissions),
	}
}
