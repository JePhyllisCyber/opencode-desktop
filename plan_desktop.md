# AutoAgent Desktop Client — Implementation Plan

## Context

AutoAgent 当前是一个纯终端 TUI 应用，基于 Bubble Tea 框架。用户需要操作终端快捷键、无法直观看到代码差异和文件变更、权限审批以纯文本呈现、只能使用单一模型。本计划设计一个桌面客户端，以图形界面解决以下四大痛点：

1. **文件操作可视化** — 文件树浏览、代码 diff 高亮、多文件编辑预览
2. **对话体验增强** — Markdown 渲染、代码高亮、图片支持、历史搜索、会话标签页
3. **权限与安全管理** — 图形化权限审批、操作审计日志、沙箱隔离可视化
4. **多模型对比** — 同时使用多个模型对比输出，自由切换 provider

同时支持**团队协作编码**场景。

---

## 1. Overall Architecture

```
┌─────────────────────────────────────────────────────────┐
│  Tauri v2 Desktop Shell (Rust)                          │
│  ┌─────────────────────────────────────────────────────┐ │
│  │  WebView (React + TypeScript)                       │ │
│  │  ┌──────────┐ ┌──────────┐ ┌─────────────────────┐ │ │
│  │  │ Chat     │ │ File     │ │ Model Compare       │ │ │
│  │  │ Panel    │ │ Explorer │ │ Panel               │ │ │
│  │  └──────────┘ └──────────┘ └─────────────────────┘ │ │
│  │  ┌──────────┐ ┌──────────┐ ┌─────────────────────┐ │ │
│  │  │ Diff     │ │ Permis-  │ │ Team Collab         │ │ │
│  │  │ Viewer   │ │ sion     │ │ Panel               │ │ │
│  │  └──────────┘ └──────────┘ └─────────────────────┘ │ │
│  └─────────────────────┬───────────────────────────────┘ │
│                        │ Tauri IPC (invoke commands)     │
│  ┌─────────────────────┴───────────────────────────────┐ │
│  │  Tauri Rust Layer                                    │ │
│  │  - WebSocket client to Go backend                    │ │
│  │  - File system access (native dialogs)               │ │
│  │  - System tray, window management                    │ │
│  └─────────────────────┬───────────────────────────────┘ │
└────────────────────────┼─────────────────────────────────┘
                         │ WebSocket (localhost:47891)
┌────────────────────────┴─────────────────────────────────┐
│  Go Backend Service (embedded from existing codebase)     │
│  ┌─────────────────────────────────────────────────────┐ │
│  │  internal/api/  ← NEW: API layer                    │
│  │  - server.go        HTTP + WebSocket server          │ │
│  │  - handlers.go      REST endpoints                   │ │
│  │  - ws.go            WebSocket event streaming        │ │
│  │  - subscriber.go    Bridge pubsub → WebSocket        │ │
│  │  - types.go         API request/response types       │ │
│  │  - collaboration.go Team session management          │ │
│  └─────────────────────────────────────────────────────┘ │
│  ┌─────────────────────────────────────────────────────┐ │
│  │  Existing packages (unchanged):                      │ │
│  │  app/, session/, message/, permission/, history/,    │ │
│  │  agent/, provider/, tools/, diff/, config/, ...      │ │
│  └─────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────┘
```

**Why Tauri v2**: 二进制体积小（~10MB vs Electron ~200MB）、内存占用低、原生系统对话框、系统托盘支持、Rust 安全性。

**Why Go backend via WebSocket**: OpenCode 核心全部是 Go 代码，直接复用。Go 进程作为 Tauri sidecar 启动，通过 localhost WebSocket 通信。不需要重写任何 LLM/Agent 逻辑。

---

## 2. Go Backend API Layer

### 2.1 New Package: `internal/api/`

#### `internal/api/server.go`
```go
type Server struct {
    app     *app.App
    hub     *WebSocketHub    // manages all connected clients
    router  *http.ServeMux
}

func NewServer(app *app.App, addr string) *Server
func (s *Server) Start() error    // starts HTTP + WS on addr
func (s *Server) Shutdown()
```

- 启动 HTTP 服务器（默认 `localhost:47891`）
- 注册 REST 路由和 WebSocket 路由
- 通过 `app.New()` 复用现有 App 初始化

#### `internal/api/ws.go` — WebSocket Hub & Client

```go
type WebSocketHub struct {
    clients    map[*WSClient]bool
    register   chan *WSClient
    unregister chan *WSClient
    broadcast  chan []byte
}

type WSClient struct {
    hub      *WebSocketHub
    conn     *websocket.Conn
    send     chan []byte
    sessions map[string]bool   // subscribed session IDs
}
```

**消息格式** (JSON):
```json
{
  "type": "event|request|response",
  "channel": "sessions|messages|agent|permissions|history",
  "action": "created|updated|deleted|stream_delta|permission_request|...",
  "payload": { ... },
  "request_id": "uuid"   // for request/response correlation
}
```

#### `internal/api/subscriber.go` — PubSub → WebSocket Bridge

```go
func BridgePubSub(ctx context.Context, app *app.App, hub *WebSocketHub)
```

订阅 5 个 Broker，将事件转发到 WebSocket Hub：
- `Broker[session.Session]` → `channel: "sessions"`
- `Broker[message.Message]` → `channel: "messages"`
- `Broker[history.File]` → `channel: "history"`
- `Broker[permission.PermissionRequest]` → `channel: "permissions"`
- `Broker[agent.AgentEvent]` → `channel: "agent"`

#### `internal/api/handlers.go` — REST Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/sessions` | List all sessions |
| POST | `/api/sessions` | Create session |
| GET | `/api/sessions/:id/messages` | Get session messages |
| POST | `/api/sessions/:id/chat` | Send message to agent (starts Run) |
| POST | `/api/sessions/:id/cancel` | Cancel agent |
| POST | `/api/sessions/:id/summarize` | Compact session |
| DELETE | `/api/sessions/:id` | Delete session |
| GET | `/api/sessions/:id/files` | List modified files (history) |
| GET | `/api/sessions/:id/files/:path/diff` | Get file diff (version compare) |
| GET | `/api/models` | List available models per provider |
| PUT | `/api/agents/coder/model` | Update coder agent model |
| GET | `/api/config` | Get current config |
| PUT | `/api/config` | Update config |
| POST | `/api/permissions/:id/grant` | Approve permission |
| POST | `/api/permissions/:id/grant-session` | Approve for session |
| POST | `/api/permissions/:id/deny` | Deny permission |
| GET | `/api/tools` | List available tools |
| GET | `/api/audit` | Get permission audit log |

#### `internal/api/permission_bridge.go` — Permission IPC Bridge

关键设计：`permission.Service.Request()` 是阻塞调用。Bridge 需要：

```go
// 当 permission.Request() 被调用时，subscriber 转发 PermissionRequest 到 WS
// 前端显示对话框 → 用户操作 → POST /api/permissions/:id/grant|deny
// handler 调用 app.Permissions.Grant()/Deny()，解除阻塞

// 新增：超时保护（防止客户端断连导致永久阻塞）
const permissionTimeout = 5 * time.Minute
```

#### `internal/api/types.go` — API Types

将 Go 内部类型转换为 JSON-friendly 的 API 响应类型：
- `APISession`, `APIMessage`, `APIContentPart`, `APIToolCall`, `APIToolResult`
- `APIModel`, `APIProvider`
- `APIPermissionRequest`, `APIFileDiff`

#### `internal/api/collaboration.go` — Team Collaboration

```go
type CollaborationManager struct {
    sessions   map[string]*SharedSession   // sessionID → shared session
    users      map[string]*User            // userID → user
}

type SharedSession struct {
    SessionID    string
    OwnerID      string
    Participants map[string]*Participant   // userID → role
    IsPublic     bool
}

type Participant struct {
    UserID string
    Role   string   // "owner" | "editor" | "viewer"
}
```

功能：
- 创建共享会话（owner 邀请其他人）
- 参与者角色：owner（完全控制）、editor（可发送消息）、viewer（只读）
- 会话消息和 agent 事件广播给所有参与者
- 权限审批只有 owner/editor 可以操作

### 2.2 App Entry Point Change

#### `internal/app/app.go` modification

```go
// 新增：Desktop 模式入口
func NewDesktop(ctx context.Context, conn *sql.DB, addr string) (*App, *api.Server, error) {
    app, err := New(ctx, conn)
    if err != nil {
        return nil, nil, err
    }
    srv := api.NewServer(app, addr)
    return app, srv, nil
}
```

#### `cmd/root.go` modification

新增 `--desktop` flag，启动 API server 而非 TUI：

```go
// desktop mode: start API server, no TUI
if desktopMode {
    _, srv, err := app.NewDesktop(ctx, conn, ":47891")
    // srv.Start() blocks until shutdown
}
```

---

## 3. Frontend Architecture (React + TypeScript)

### 3.1 Technology Stack

| Layer | Technology | Rationale |
|-------|-----------|-----------|
| Framework | React 18 + Vite | 快速 HMR，生态成熟 |
| State | Zustand | 轻量，支持 WebSocket 订阅 |
| UI Components | Radix UI + Tailwind CSS | 无样式基础组件 + 原子化样式 |
| Code Display | Monaco Editor (read-only) + Shiki | 复用 VS Code 渲染引擎 |
| Diff Viewer | react-diff-view + unidiff | 专业 diff 渲染 |
| Markdown | react-markdown + rehype | Markdown 内容渲染 |
| Icons | Lucide React | 统一图标 |
| WebSocket | native WebSocket + reconnect wrapper | 实时事件流 |

### 3.2 Project Structure

```
desktop/
├── src-tauri/            # Rust sidecar config
│   ├── Cargo.toml
│   ├── src/
│   │   └── main.rs       # Tauri app entry, window, tray, IPC
│   └── tauri.conf.json
├── src/                  # React frontend
│   ├── main.tsx
│   ├── App.tsx           # Root layout
│   ├── lib/
│   │   ├── ws.ts         # WebSocket client + reconnect
│   │   ├── api.ts        # REST API client
│   │   ├── store.ts      # Zustand stores
│   │   └── types.ts      # TypeScript type definitions (mirror Go types)
│   ├── hooks/
│   │   ├── useWebSocket.ts
│   │   ├── useSession.ts
│   │   ├── useAgent.ts
│   │   ├── usePermissions.ts
│   │   └── useCollaboration.ts
│   ├── components/
│   │   ├── layout/
│   │   │   ├── AppShell.tsx          # Main 3-column layout
│   │   │   ├── Sidebar.tsx           # Session list + file tree
│   │   │   └── StatusBar.tsx         # Bottom status bar
│   │   ├── chat/
│   │   │   ├── ChatPanel.tsx         # Message thread
│   │   │   ├── MessageBubble.tsx     # Single message (user/assistant/tool)
│   │   │   ├── MarkdownRenderer.tsx  # Markdown + code highlighting
│   │   │   ├── ToolCallCard.tsx      # Tool execution display
│   │   │   ├── DiffInline.tsx        # Inline diff in chat
│   │   │   ├── ThinkingBlock.tsx     # Collapsible reasoning display
│   │   │   ├── ChatInput.tsx         # Message editor with @mentions
│   │   │   └── AttachmentPicker.tsx  # File attachment UI
│   │   ├── files/
│   │   │   ├── FileTree.tsx          # Project file tree
│   │   │   ├── FileViewer.tsx        # Code viewer (Monaco read-only)
│   │   │   ├── DiffViewer.tsx        # Side-by-side diff panel
│   │   │   └── FileChangeList.tsx    # Changed files sidebar
│   │   ├── models/
│   │   │   ├── ModelSelector.tsx     # Provider/model dropdown
│   │   │   ├── ComparePanel.tsx      # Side-by-side model comparison
│   │   │   └── CompareSlider.tsx     # Slider comparison view
│   │   ├── permissions/
│   │   │   ├── PermissionDialog.tsx  # Graphical approval dialog
│   │   │   ├── PermissionHistory.tsx # Audit log view
│   │   │   └── SandboxIndicator.tsx  # Sandbox status display
│   │   ├── collaboration/
│   │   │   ├── TeamPanel.tsx         # Team members list
│   │   │   ├── ShareDialog.tsx       # Share session dialog
│   │   │   ├── UserPresence.tsx      # Online indicators
│   │   │   └── RoleManager.tsx       # Role assignment
│   │   └── common/
│   │       ├── ThemeProvider.tsx
│   │       ├── CommandPalette.tsx
│   │       ├── SearchBar.tsx
│   │       └── Notification.tsx
│   └── styles/
│       ├── globals.css
│       └── themes/                   # Mirror 9 OpenCode themes
│           ├── catppuccin.css
│           ├── dracula.css
│           └── ...
├── package.json
├── tsconfig.json
├── vite.config.ts
└── tailwind.config.ts
```

### 3.3 Main Layout (AppShell)

```
┌──────────────────────────────────────────────────────────────────┐
│  Menu Bar: [Sessions ▾] [Models ▾] [Theme ▾] [Team ▾] [⚙️]     │
├────────────┬─────────────────────────────┬───────────────────────┤
│            │                             │                       │
│  Session   │     Chat / Code Panel       │    Context Panel      │
│  List      │                             │  (tabbed)             │
│            │  ┌───────────────────────┐  │                       │
│ ┌────────┐ │  │ AI: I'll implement    │  │  [Files] [Diff]       │
│ │Sess 1  │ │  │ the user API...       │  │  [Audit] [Team]       │
│ │Sess 2 ◄│ │  │                       │  │                       │
│ │Sess 3  │ │  │ 📄 +handlers/user.go  │  │  ┌─ Changed Files ──┐ │
│ │        │ │  │    +15 -3 lines       │  │  │ handlers/user.go  │ │
│ │        │ │  │                       │  │  │ models/user.go    │ │
│ │        │ │  │ 🔧 Run go test ./...  │  │  │ routes.go         │ │
│ │        │ │  │    ✓ All tests pass   │  │  └───────────────────┘ │
│ │        │ │  │                       │  │                       │
│ │        │ │  └───────────────────────┘  │                       │
│ │        │ │                             │                       │
│ │        │ │  ┌───────────────────────┐  │                       │
│ │        │ │  │ > Type message...  @  │  │                       │
│ │        │ │  │   [📎] [Send]         │  │                       │
│ │        │ │  └───────────────────────┘  │                       │
│ ├────────┤ ├─────────────────────────────┤                       │
│  File     │  Status: tokens 12K/200K  $0.03  gpt-4.1  LSP: ✓   │
│  Tree     │                             │                       │
└────────────┴─────────────────────────────┴───────────────────────┘
```

### 3.4 Zustand Stores

```typescript
// store.ts

interface SessionStore {
  sessions: Session[]
  activeSessionId: string | null
  createSession: () => Promise<void>
  switchSession: (id: string) => void
  deleteSession: (id: string) => void
}

interface MessageStore {
  messages: Map<string, Message[]>        // sessionId → messages
  streamingParts: Map<string, ContentPart[]> // live streaming state
  appendDelta: (sessionId: string, part: ContentPart) => void
}

interface AgentStore {
  busySessions: Set<string>
  model: ModelInfo
  updateModel: (modelId: string) => Promise<void>
  cancel: (sessionId: string) => void
}

interface PermissionStore {
  pending: PermissionRequest[]
  history: PermissionRecord[]             // audit log
  respond: (id: string, action: 'grant' | 'grant-session' | 'deny') => Promise<void>
}

interface FileStore {
  changedFiles: Map<string, FileInfo[]>   // sessionId → files
  selectedFile: string | null
  fileDiffs: Map<string, DiffResult>
}

interface CompareStore {
  models: ModelInfo[]                     // models being compared
  responses: Map<string, Message>         // modelId → response
  isLoading: Map<string, boolean>
  startComparison: (prompt: string, models: string[]) => void
}

interface CollaborationStore {
  participants: Participant[]
  currentUser: User
  sharedSessionId: string | null
  shareSession: (sessionId: string, userIds: string[]) => Promise<void>
}
```

---

## 4. Pain Point Solutions — Detailed Design

### 4.1 File Operation Visualization

**FileTree** (`components/files/FileTree.tsx`):
- 使用 Tauri 原生文件系统 API 扫描项目目录
- 显示文件树，变更文件用颜色标记（绿=新增、黄=修改、红=删除）
- 点击文件 → 右侧 Context Panel 显示代码内容

**DiffViewer** (`components/files/DiffViewer.tsx`):
- 使用 `react-diff-view` 渲染 unified diff
- 支持并排 (side-by-side) 和内联 (inline) 两种视图模式
- 行内字符级差异高亮（复用 OpenCode 的 diff Segments 逻辑）
- 语法高亮使用 Shiki（复用 VS Code TextMate 语法）

**ToolCallCard** — 内嵌 diff 预览:
```
┌─ ✏️ Edit: src/handlers/user.go ─────────────────────────┐
│  -  func (h *Handler) GetUser(w http.ResponseWriter,     │
│  +  func (h *Handler) GetUserByEmail(w http.ResponseWriter,│
│                         ↑ character-level highlight       │
│  [View Full Diff] [Open in Editor]                        │
└──────────────────────────────────────────────────────────┘
```

### 4.2 Enhanced Chat Experience

**MessageBubble** — 增强的消息渲染:
- 用户消息：支持 Markdown + 图片附件预览（点击放大）
- AI 消息：Markdown + 代码块（带复制按钮 + 语言标签）+ 折叠思考过程
- 工具消息：卡片式渲染，按工具类型显示不同 UI（bash 输出终端样式、edit 显示 diff、glob/grep 显示列表）
- 流式输出：打字机效果 + 实时光标

**ChatInput** — 富文本输入:
- `@` 触发文件/文件夹自动补全（调用 `/api/tools/glob`）
- 拖拽上传文件附件（图片预览、代码文件显示文件名）
- Ctrl+Enter 发送，Enter 换行
- 消息模板（复用 OpenCode 自定义命令）

**SessionTabs** — 标签页式会话管理:
- 顶部标签页，可关闭、可拖拽排序
- 标签显示会话标题 + 生成状态指示器（thinking/generating/idle）
- Ctrl+Tab 切换标签

**SearchBar** — 全文搜索:
- 搜索所有会话的消息内容
- 高亮匹配结果，点击跳转到对应消息

### 4.3 Security & Permissions Management

**PermissionDialog** — 图形化权限审批:
```
┌─ ⚠️ Permission Required ──────────────────────────────┐
│                                                        │
│  🔧 Bash Tool                                         │
│                                                        │
│  ┌─ Command ─────────────────────────────────────┐     │
│  │ go test ./internal/... -run TestHandler       │     │
│  └───────────────────────────────────────────────┘     │
│                                                        │
│  Classification: READ-ONLY ✓ (auto-approved next time) │
│  Duration estimate: ~10s                               │
│                                                        │
│  [✓ Allow]  [Allow All Session]  [✗ Deny]             │
└────────────────────────────────────────────────────────┘
```

对于文件编辑操作，显示 diff 预览：
```
┌─ ⚠️ Permission: Edit File ────────────────────────────┐
│                                                        │
│  📄 src/handlers/user.go                               │
│  +15 additions, -3 removals                            │
│                                                        │
│  ┌─ Diff Preview ────────────────────────────────┐     │
│  │  42 | func GetUser(...)    func GetUserByEmail│     │
│  │  43 |   r *http.Request     r *http.Request   │     │
│  │     + |                        email := r.URL.│     │
│  └───────────────────────────────────────────────┘     │
│                                                        │
│  [✓ Allow]  [Allow All Session]  [✗ Deny]             │
└────────────────────────────────────────────────────────┘
```

**PermissionHistory** — 操作审计日志:
- 时间线视图，记录所有权限请求和响应
- 按工具类型/会话/时间筛选
- 导出 CSV

**SandboxIndicator** — 沙箱状态:
- 显示当前 shell 环境（bash/zsh）
- 显示工作目录
- 显示 LSP 连接状态和诊断摘要

### 4.4 Multi-Model Comparison

**ComparePanel** — 多模型并行对比:
```
┌─ Model Comparison ─────────────────────────────────────┐
│  Prompt: "实现用户注册 REST API"                          │
│  ┌─────────────────────┬─────────────────────┐          │
│  │ Claude 4 Sonnet     │ GPT-4.1             │          │
│  │ ● Generating...     │ ● Generating...     │          │
│  │                     │                     │          │
│  │ AI: 我将为你实现...   │ AI: Here's the...  │          │
│  │                     │                     │          │
│  │ 📄 +3 files changed │ 📄 +2 files changed │          │
│  │ ⏱ 12s | $0.04      │ ⏱ 8s | $0.02       │          │
│  └─────────────────────┴─────────────────────┘          │
│  [Adopt Left ▼] [Adopt Right ▼] [Merge Both]           │
└────────────────────────────────────────────────────────┘
```

**后端支持** — 需要修改 `internal/llm/agent/`:

```go
// internal/api/compare.go
type CompareSession struct {
    ID       string
    Prompt   string
    Models   []models.ModelID
    Agents   map[string]agent.Service   // modelID → agent instance
    Results  map[string]*CompareResult
}

// POST /api/compare
// Body: { "prompt": "...", "models": ["claude-4-sonnet", "gpt-4.1"] }
// 为每个 model 创建独立 agent，并行 Run()
// 通过 WebSocket 广播每个 agent 的流式事件
```

---

## 5. Team Collaboration Features

### 5.1 Architecture

```
┌──────────┐  ┌──────────┐  ┌──────────┐
│ User A   │  │ User B   │  │ User C   │
│ (owner)  │  │ (editor) │  │ (viewer) │
└────┬─────┘  └────┬─────┘  └────┬─────┘
     │ WS          │ WS          │ WS
     └─────────────┼─────────────┘
                   │
         ┌─────────┴─────────┐
         │  Go Backend       │
         │  CollaborationMgr │
         │  - Room management│
         │  - Event fanout   │
         │  - Role gating    │
         └───────────────────┘
```

### 5.2 API

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/collab/sessions/:id/share` | Create share link |
| POST | `/api/collab/sessions/:id/join` | Join shared session |
| GET | `/api/collab/sessions/:id/participants` | List participants |
| PUT | `/api/collab/participants/:id/role` | Change role |
| DELETE | `/api/collab/participants/:id` | Remove participant |

### 5.3 Event Fanout

当 owner/editor 发送消息时：
1. 消息创建事件广播给所有参与者
2. Agent 响应流式广播
3. 权限请求只发给 owner/editor（viewer 看不到）
4. 文件变更同步广播

### 5.4 Persistence

- 共享会话的 SQLite 数据库存储在服务端
- 参与者连接时同步历史消息
- 离线参与者重新上线时获取增量更新

---

## 6. Directory Structure — New Files

```
autoagent-main/
├── cmd/root.go                          # MODIFY: add --desktop flag
├── internal/
│   ├── app/app.go                       # MODIFY: add NewDesktop()
│   ├── api/                             # NEW PACKAGE
│   │   ├── server.go                    # HTTP + WS server
│   │   ├── handlers.go                  # REST handlers
│   │   ├── ws.go                        # WebSocket hub & client
│   │   ├── subscriber.go               # PubSub → WS bridge
│   │   ├── permission_bridge.go         # Permission IPC bridge
│   │   ├── types.go                     # API types
│   │   ├── compare.go                   # Multi-model comparison
│   │   ├── collaboration.go             # Team session management
│   │   └── audit.go                     # Permission audit logging
│   └── (existing packages unchanged)
├── desktop/                             # NEW: Tauri + React app
│   ├── src-tauri/
│   │   ├── Cargo.toml
│   │   ├── src/main.rs
│   │   └── tauri.conf.json
│   ├── src/
│   │   ├── main.tsx
│   │   ├── App.tsx
│   │   ├── lib/                         # WS, API, stores, types
│   │   ├── hooks/                       # React hooks
│   │   ├── components/                  # UI components (per §3.2)
│   │   └── styles/
│   ├── package.json
│   ├── vite.config.ts
│   └── tailwind.config.ts
└── Makefile                             # NEW: build targets
```

---

## 7. Phased Implementation

### Phase 1: Minimal Viable Desktop Client (2 weeks)

**Goal**: 能用 GUI 聊天、看消息流、审批权限。

Go Backend:
- [ ] `internal/api/server.go` — HTTP + WebSocket server
- [ ] `internal/api/handlers.go` — Session CRUD + Chat + Cancel endpoints
- [ ] `internal/api/ws.go` — WebSocket hub with broadcast
- [ ] `internal/api/subscriber.go` — Bridge message + agent + permission events to WS
- [ ] `internal/api/permission_bridge.go` — Permission request/response flow
- [ ] `internal/api/types.go` — API types
- [ ] `cmd/root.go` — Add `--desktop` flag
- [ ] `internal/app/app.go` — Add `NewDesktop()`

Frontend:
- [ ] Tauri project scaffolding
- [ ] WebSocket client + reconnect (`lib/ws.ts`)
- [ ] REST API client (`lib/api.ts`)
- [ ] Zustand stores (SessionStore, MessageStore, AgentStore, PermissionStore)
- [ ] AppShell layout (3-column)
- [ ] ChatPanel + MessageBubble (text only)
- [ ] ChatInput (basic text input)
- [ ] PermissionDialog (basic Allow/Deny)
- [ ] SessionList sidebar
- [ ] StatusBar

**Verification**: 启动 `autoagent --desktop`，Tauri 窗口打开，能创建会话、发送消息、看到流式响应、审批权限。

### Phase 2: File Visualization + Diff (1.5 weeks)

**Goal**: 直观查看文件变更和代码差异。

Go Backend:
- [ ] `internal/api/handlers.go` — Add file history + diff endpoints

Frontend:
- [ ] FileTree component (Tauri native FS API)
- [ ] FileChangeList (in Context Panel)
- [ ] DiffViewer (side-by-side + inline)
- [ ] ToolCallCard — enhanced tool display (bash terminal, edit diff, glob/grep lists)
- [ ] FileViewer (Monaco read-only)
- [ ] Click file in chat → open in FileViewer

**Verification**: 编辑文件后，FileChangeList 实时更新，点击文件显示 diff 视图。

### Phase 3: Enhanced Chat + Multi-Model (2 weeks)

**Goal**: 完整的聊天体验 + 多模型对比。

Go Backend:
- [ ] `internal/api/compare.go` — Parallel agent spawning + result collection

Frontend:
- [ ] MarkdownRenderer (rehype + code highlighting)
- [ ] ThinkingBlock (collapsible reasoning)
- [ ] AttachmentPicker (drag-drop + image preview)
- [ ] @mention file autocomplete
- [ ] SessionTabs (tabbed session management)
- [ ] SearchBar (full-text message search)
- [ ] ModelSelector dropdown
- [ ] ComparePanel (side-by-side model output)
- [ ] Custom command palette

**Verification**: 同时向两个模型发送相同提示，看到并排流式输出。Markdown 代码高亮正常。文件附件可预览。

### Phase 4: Team Collaboration (2 weeks)

**Goal**: 多人共享会话。

Go Backend:
- [ ] `internal/api/collaboration.go` — Room management, role gating, event fanout

Frontend:
- [ ] TeamPanel — member list + online status
- [ ] ShareDialog — invite by link
- [ ] RoleManager — role assignment
- [ ] UserPresence indicators (avatars in chat)
- [ ] PermissionHistory — audit log view
- [ ] SandboxIndicator — environment status

**Verification**: 两个浏览器窗口连接同一会话，一个发送消息，另一个实时看到响应。

### Phase 5: Polish & Themes (1 week)

**Goal**: 生产级体验。

- [ ] 9 themes (matching OpenCode TUI themes)
- [ ] Dark/light mode toggle
- [ ] Keyboard shortcuts (matching TUI as much as possible)
- [ ] Responsive layout (resize panels)
- [ ] Auto-compact indicator
- [ ] System tray (minimize to tray)
- [ ] Native notifications (permission requests)
- [ ] Autoupdate (Tauri built-in)

---

## 8. Key Technical Decisions

### IPC: Go ↔ Tauri

Go 进程作为 **Tauri sidecar** 启动。Tauri Rust 层通过 localhost WebSocket 连接 Go backend。前端通过 Tauri `invoke` 命令触发 Rust 发起 HTTP 请求，或直接从 WebView 连接 WebSocket。

```
React → (WebSocket) → Go Backend   [实时事件: messages, agent, permissions]
React → (Tauri invoke → HTTP) → Go Backend  [REST: CRUD operations]
React → (Tauri invoke → native)   [文件对话框、系统托盘]
```

### WebSocket Reconnection

前端 WebSocket 客户端使用指数退避重连。重连后自动：
1. 重新订阅当前活跃会话的事件
2. 请求增量消息（`GET /api/sessions/:id/messages?since=<last_msg_id>`）
3. 恢复权限监听

### Permission Flow (Critical Path)

```
Agent 调用 permission.Request() → Go 阻塞
  → subscriber 检测到 PermissionRequest event
  → 通过 WebSocket 发送到前端
  → 前端显示 PermissionDialog
  → 用户点击 Allow/Deny
  → POST /api/permissions/:id/grant
  → handler 调用 app.Permissions.Grant()
  → Go 阻塞解除，agent 继续
```

超时保护：如果 WebSocket 断连，5 分钟后自动 deny（防止永久阻塞）。

### Multi-Model Comparison

`POST /api/compare` 为每个选择的 model 创建独立的 `agent.Service` 实例，每个实例有自己的 session。前端通过 WebSocket 接收多个 agent 的流式事件（用 `compare_id` 前缀区分）。对比完成后用户可以选择采纳某个模型的输出（将其 session 提升为主 session）。
