# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

AutoAgent is a Go terminal-based AI coding assistant (TUI). It connects to multiple LLM providers, streams responses, and gives the AI agent tools (bash, file edit, grep, glob, etc.) to operate on the user's codebase. The project is archived upstream and has moved to [Charm's Crush](https://github.com/charmbracelet/crush).

## Commands

```bash
# Build CLI (original TUI)
go build -o autoagent
# or: make cli  → go build -o autoagent-cli ./cmd/cli/

# Desktop (Wails frontend + Go backend)
make dev          # hot reload (requires wails + npm)
make build-win    # Windows amd64
make build-mac    # macOS universal binary (requires macOS + Xcode)

# Run (interactive TUI)
./autoagent

# Run with debug logging
./autoagent -d

# Non-interactive single prompt (all permissions auto-approved)
./autoagent -p "explain main.go"
./autoagent -p "explain main.go" -f json   # JSON output
./autoagent -p "explain main.go" -q        # quiet (no spinner)

# Desktop app: built with Wails (see `make dev` / `make build-win`).
# The React/TypeScript frontend talks to the Go backend via Wails IPC bindings
# on the WailsApp struct in app.go — there is no separate HTTP/WebSocket server.

# Run with specific working directory
./autoagent -c /path/to/project

# Run tests (uses stretchr/testify)
go test ./...

# Run a single test
go test ./internal/llm/tools/ -run TestLs

# Go version: 1.24.0+
```

## Architecture: The Big Picture

### End-to-End Flow

```
User types in TUI → chatPage.sendMessage() → CoderAgent.Run(ctx, sessionID, text)
  → agent loop: provider.StreamResponse(history, tools) → event stream
    → on tool_use: execute each tool (sequential), create tool-result message, loop back
    → on end_turn: emit AgentEvent, TUI refreshes message list
```

### Core Dependency Wiring (`internal/app/app.go`)

`App` is the central container holding all services:
- `Sessions` (session.Service) — CRUD + pubsub for conversation sessions
- `Messages` (message.Service) — CRUD + pubsub for messages within sessions
- `History` (history.Service) — file version tracking per session
- `Permissions` (permission.Service) — approval gating for destructive tools
- `CoderAgent` (agent.Service) — the main LLM agent with full tool access

`app.New()` creates these services, starts LSP clients in background, and builds the coder agent with its tool set.

### Entry Point (`cmd/root.go`)

1. Loads config → connects SQLite (runs goose migrations) → creates App
2. Discovers MCP tools via `agent.GetMcpTools()` (30s timeout)
3. Interactive mode: creates Bubble Tea program, wires 5 pubsub subscriptions (logging, sessions, messages, permissions, agent events) into TUI via `program.Send()`
4. Non-interactive mode (`-p`): calls `app.RunNonInteractive()`, auto-approves all permissions
5. Desktop app: a Wails v2 window whose React/TypeScript frontend (`frontend/`) calls Go via Wails IPC bindings on the `WailsApp` struct in `app.go`. The same 5 pubsub brokers are bridged to the frontend via `wailsRuntime.EventsEmit` in `bridgePubSubEvents`. There is no separate HTTP/WebSocket server.

### Desktop Frontend Bridge (`app.go`)

The `WailsApp` struct exposes bound methods (`ListSessions`, `SendMessage`, `GetConfig`, `SaveProxyConfig`, `ListModels`, permission grant/deny, skills, etc.) auto-generated as JS bindings in `wailsjs/go/main/WailsApp.js`. Because Go domain structs use PascalCase without JSON tags, hand-rolled snake_case map converters (`sessionToMap`, `messageToMap`, `partToMap`, `fileToMap`, `agentEventToMap`) bridge them to the TypeScript types in `frontend/src/lib/types.ts`. `bridgePubSubEvents` subscribes to the session/message/agent/permission/history brokers and forwards each event to the frontend as a Wails event.

### Agent System (`internal/llm/agent/`)

The `agent.Service` interface: `Run()`, `Cancel()`, `IsBusy()`, `Update()` (hot-swap model), `ReloadProvider()` (rebuild provider from current config, e.g. after a proxy change), `Summarize()`.

The agent loop in `Run()`:
- First message triggers async title generation
- Loads message history; truncates before `SummaryMessageID` if compacted
- Auto-compact: when token usage ≥ 95% of context window, triggers summarization automatically
- Streams from provider, processes deltas (content, tool calls, thinking)
- On `tool_use` finish: executes tools **sequentially**, appends results, loops
- On `end_turn`: returns final response via event channel

**Sub-agent** (`agent-tool.go`): The `agent` tool spawns a task agent with read-only tools (`glob`, `grep`, `ls`, `sourcegraph`, `view`), running synchronously within the parent's tool execution. Cost is aggregated to the parent session.

**MCP tools** (`mcp-tools.go`): Discovered at startup from `config.MCPServers`. Each MCP tool wraps a `client.CallTool()` call. Named `{mcpName}_{toolName}`. Two transport types: `stdio` (command + args) and `sse` (URL + optional headers).

### Provider System (`internal/llm/provider/`)

`Provider` interface: `SendMessages()`, `StreamResponse()`, `Model()`.

Factory `NewProvider()` switches on provider name:
- `anthropic`, `openai`, `gemini`, `bedrock`, `copilot`, `azure`, `vertexai` — each has a dedicated client
- `groq`, `openrouter`, `xai`, `local` — reuse `OpenAIClient` with custom base URL/headers

All clients use a generic `baseProvider[C]` that wraps any `ProviderClient`.

Auto-detection priority: Copilot > Anthropic > OpenAI > Gemini > Groq > GLM (ZhipuAI) > OpenRouter > XAI > Bedrock > Azure > VertexAI.

### Message Content Model (`internal/message/content.go`)

`Message.Parts []ContentPart` — a sealed interface with variants:
- `TextContent`, `ReasoningContent`, `ImageURLContent`, `BinaryContent` — user/assistant content
- `ToolCall` — LLM requesting tool execution (id + name + input JSON)
- `ToolResult` — tool output (maps to tool_call_id)
- `Finish` — terminal state (reason + timestamp)

Parts are serialized to JSON with a `type` discriminator for SQLite storage. `FinishReason` enum: `end_turn`, `max_tokens`, `tool_use`, `canceled`, `error`, `permission_denied`.

### Tools (`internal/llm/tools/`)

`BaseTool` interface: `Info() ToolInfo`, `Run(ctx, ToolCall) (ToolResponse, error)`.

Coder agent gets: `bash`, `edit`, `write`, `patch`, `view`, `glob`, `grep`, `ls`, `fetch`, `sourcegraph`, `diagnostics` (if LSP), `agent` (sub-agent), plus MCP tools.

Task agent gets read-only subset: `glob`, `grep`, `ls`, `sourcegraph`, `view`.

Context values (`SessionIDContextKey`, `MessageIDContextKey`) are threaded through tool calls.

**Tool patterns:**
- Parse JSON params from `call.Input`, return `NewTextErrorResponse(msg)` for validation errors (no Go error)
- File-modifying tools (edit, write, patch) enforce read-before-write via `file.go`'s thread-safe `fileRecord` map
- File-modifying tools generate diffs and track history via `history.Service`
- Permission-gated tools call `permissions.Request()` and check boolean return

**Shell tool** (`internal/llm/tools/shell/shell.go`): `PersistentShell` maintains a long-running shell process. Commands are queued and serialized via a channel. Uses temp files for stdout/stderr/exitCode/cwd capture.

### Database (`internal/db/`)

SQLite (WAL mode) via `ncruces/go-sqlite3`. Migrations: **Goose**. Query code: **SQLC** (see `sqlc.yaml`).

Three tables: `sessions`, `messages` (parts as JSON string), `files`. Triggers maintain `message_count` and `updated_at`.

### TUI (`internal/tui/`)

Bubble Tea architecture. Root `appModel` manages pages (Chat, Logs) and dialog overlays. Chat page uses `layout.SplitPane` (messages top, editor bottom, optional sidebar for file changes).

Theme system (`internal/tui/theme/`): 11 themes (catppuccin, dracula, flexoki, gruvbox, monokai, onedark, autoagent default, tokyonight, tron) implementing a `Theme` interface with `AdaptiveColor` per UI element.

**Custom commands** (`internal/tui/components/dialog/custom_commands.go`): Loaded from `$XDG_CONFIG_HOME/autoagent/commands/` (user, prefixed `user:`) and `.autoagent/commands/` (project, prefixed `project:`). Each `.md` file becomes a command; supports `$NAME` argument placeholders. Subdirectories create namespaced IDs like `user:git:commit`.

### Config (`internal/config/`)

Loads from `$HOME/.autoagent.json`, `$XDG_CONFIG_HOME/autoagent/.autoagent.json`, and local `.autoagent.json` using Viper. JSON format only.

Four agent roles: `coder`, `task`, `title`, `summarizer` — each with configurable model, maxTokens, and reasoningEffort.

Config struct covers: data directory, providers, agents, MCP servers, LSP, shell path/args, context paths, TUI theme, autoCompact toggle.

**ProxyConfig** (`"proxy"` key): OpenRouter-style gateway — set `enabled`, `baseURL`, optional `headers`, and a `modelMapping` object to remap model names before sending.

**LSP config quirk**: `LSPConfig.Disabled` serializes as JSON key `"enabled"` (inverted naming — `"enabled": true` disables the LSP client).

### Service Pattern

Session and message services follow the same pattern: interface embedding `pubsub.Subscriber[T]`, struct embedding `*pubsub.Broker[T]`, all mutations publish events (Created/Updated/Deleted), database via `db.Querier` (sqlc-generated).

### PubSub (`internal/pubsub/`)

Generic `Broker[T]` with `Subscribe()` / `Publish()`. Every service (session, message, history, permission, agent) embeds a broker. The TUI and the desktop frontend bridge both subscribe to all brokers for reactive updates.

### Context Paths

Default files injected into prompts: `.github/copilot-instructions.md`, `.cursorrules`, `.cursor/rules/`, `CLAUDE.md`, `CLAUDE.local.md`, `autoagent.md`, `autoagent.local.md`, `AutoAgent.md`, `AutoAgent.local.md`, `AUTOAGENT.md`, `AUTOAGENT.local.md`.

### Version and Build

Version injected via `-ldflags` at build time (`internal/version/version.go`). Falls back to `debug.ReadBuildInfo()` for `go install` builds. GoReleaser builds for linux/darwin (amd64/arm64), CGO_ENABLED=0.

Release scripts: `scripts/release` (bump version + git tag), `scripts/snapshot` (local goreleaser snapshot build).

## Key Conventions

- **Go module**: `github.com/JePhyllisCyber/AutoAgent`
- **Test library**: `stretchr/testify` — use `require`/`assert` assertions
- **Test coverage**: ~15 test files covering tools, diff, format, content, pubsub, prompt, theme, custom commands, fileutil
- **No `.cursorrules` or `.github/copilot-instructions.md`** in this repo
- **Patch format** (`internal/diff/patch.go`): custom `*** Begin Patch` / `*** End Patch` format with context-based chunk matching, not standard unified diff
- **Tool permissions**: bash commands are classified as safe-read-only (auto-approved) or dangerous (requires user approval). See `internal/llm/tools/bash.go` for the classification lists.
- **SQLC code gen**: SQL queries in `internal/db/sql/*.sql` → generated Go in `internal/db/*.sql.go`. Run `sqlc generate` after modifying SQL queries.
- **LSP integration**: clients started in background by `app.New()`. Currently only diagnostics are exposed to AI tools. Configured per-language in `.autoagent.json` under `lsp`.
- **File utilities** (`internal/fileutil/`): uses `rg` (ripgrep) and `fzf` when available in `$PATH`, with Go fallback via `doublestar.GlobWalk`.
- **Image support**: messages can contain `ImageURLContent` and `BinaryContent` parts (processed via `disintegration/imaging`).

<!-- superpowers-zh:begin (do not edit between these markers) -->
# Superpowers-ZH 中文增强版

本项目已安装 superpowers-zh 技能框架（20 个 skills）。

## 核心规则

1. **收到任务时，先检查是否有匹配的 skill** — 哪怕只有 1% 的可能性也要检查
2. **设计先于编码** — 收到功能需求时，先用 brainstorming skill 做需求分析
3. **测试先于实现** — 写代码前先写测试（TDD）
4. **验证先于完成** — 声称完成前必须运行验证命令

## 可用 Skills

Skills 位于 `.claude/skills/` 目录，每个 skill 有独立的 `SKILL.md` 文件。

- **brainstorming**: 在任何创造性工作之前必须使用此技能——创建功能、构建组件、添加功能或修改行为。在实现之前先探索用户意图、需求和设计。
- **chinese-code-review**: 中文 review 沟通参考——话术模板、分级标注（必须修复/建议修改/仅供参考）、国内团队常见反模式应对。仅在用户显式 /chinese-code-review 时调用，不要根据上下文自动触发。
- **chinese-commit-conventions**: 中文 commit 与 changelog 配置参考——Conventional Commits 中文适配、commitlint/husky/commitizen 中文模板、conventional-changelog 中文配置。仅在用户显式 /chinese-commit-conventions 时调用，不要根据上下文自动触发。
- **chinese-documentation**: 中文文档排版参考——中英文空格、全半角标点、术语保留、链接格式、中文文案排版指北约定。仅在用户显式 /chinese-documentation 时调用，不要根据上下文自动触发。
- **chinese-git-workflow**: 国内 Git 平台配置参考——Gitee、Coding.net、极狐 GitLab、CNB 的 SSH/HTTPS/凭据/CI 接入差异与镜像同步配置。仅在用户显式 /chinese-git-workflow 时调用，不要根据上下文自动触发。
- **dispatching-parallel-agents**: 当面对 2 个以上可以独立进行、无共享状态或顺序依赖的任务时使用
- **executing-plans**: 当你有一份书面实现计划需要在单独的会话中执行，并设有审查检查点时使用
- **finishing-a-development-branch**: 当实现完成、所有测试通过、需要决定如何集成工作时使用——通过提供合并、PR 或清理等结构化选项来引导开发工作的收尾
- **mcp-builder**: MCP 服务器构建方法论 — 系统化构建生产级 MCP 工具，让 AI 助手连接外部能力
- **receiving-code-review**: 收到代码审查反馈后、实施建议之前使用，尤其当反馈不明确或技术上有疑问时——需要技术严谨性和验证，而非敷衍附和或盲目执行
- **requesting-code-review**: 完成任务、实现重要功能或合并前使用，用于验证工作成果是否符合要求
- **subagent-driven-development**: 当在当前会话中执行包含独立任务的实现计划时使用
- **systematic-debugging**: 遇到任何 bug、测试失败或异常行为时使用，在提出修复方案之前执行
- **test-driven-development**: 在实现任何功能或修复 bug 时使用，在编写实现代码之前
- **using-git-worktrees**: 当需要开始与当前工作区隔离的功能开发，或在执行实现计划之前使用——通过原生工具或 git worktree 回退机制确保隔离工作区存在
- **using-superpowers**: 在开始任何对话时使用——确立如何查找和使用技能，要求在任何响应（包括澄清性问题）之前调用 Skill 工具
- **verification-before-completion**: 在宣称工作完成、已修复或测试通过之前使用，在提交或创建 PR 之前——必须运行验证命令并确认输出后才能声称成功；始终用证据支撑断言
- **workflow-runner**: 在 Claude Code / OpenClaw / Cursor 中直接运行 agency-orchestrator YAML 工作流——无需 API key，使用当前会话的 LLM 作为执行引擎。当用户提供 .yaml 工作流文件或要求多角色协作完成任务时触发。
- **writing-plans**: 当你有规格说明或需求用于多步骤任务时使用，在动手写代码之前
- **writing-skills**: 当创建新技能、编辑现有技能或在部署前验证技能是否有效时使用

## 如何使用

当任务匹配某个 skill 时，使用 `Skill` 工具加载对应 skill 并严格遵循其流程。绝不要用 Read 工具读取 SKILL.md 文件。

如果你认为哪怕只有 1% 的可能性某个 skill 适用于你正在做的事情，你必须调用该 skill 检查。
<!-- superpowers-zh:end -->
