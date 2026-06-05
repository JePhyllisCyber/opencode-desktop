# 天璇AutoAgent桌面端改进方案

> 基于 AutoAgent 桌面端现有代码的深度改造计划，目标：单文件一键启动的原生桌面应用。

---

## 一、现状分析

| 维度 | 现状 | 问题 |
|------|------|------|
| **运行方式** | Go 后端（`autoagent --desktop`）+ React 前端（`npm run dev`）两个进程 | 用户需手动启动两个服务，开发体验 |
| **打包方式** | 无 Tauri 壳，前端仅浏览器访问 | 非原生应用，无桌面集成 |
| **品牌标识** | 标题为 "⌬ AutoAgent"，无欢迎页 | 无品牌化体验 |
| **模型配置** | 仅通过 `.autoagent.json` 文件手动编辑 | 非技术用户无法配置 |
| **本地模型** | 支持 LM Studio（需设 `LOCAL_ENDPOINT` 环境变量） | 配置不直观，无自动发现 |
| **代理接口** | 不支持 cc switch | 需新增 |
| **安装方式** | `go build` 或 `brew install` | 无安装向导、无环境初始化 |

---

## 二、技术方案选型

### 2.1 桌面壳方案：Wails v2（而非 Tauri）

**为什么选 Wails 而不是 Tauri：**

| 对比项 | Wails v2 | Tauri v2 |
|--------|----------|----------|
| 后端语言 | **Go（原生）** | Rust |
| 与现有 Go 代码集成 | **直接复用，零重写** | 需 sidecar 模式（进程间通信） |
| IPC 机制 | Go 函数直接绑定到 JS | Rust invoke → HTTP/WS |
| 打包产物 | 单二进制内嵌前端资源 | 需管理两个进程 |
| Windows 支持 | **一流支持** | 良好 |
| 前端框架 | React/Vue/Svelte 任选 | 同 |
| WebView | 系统自带（Win11 WebView2） | 同 |
| 二进制体积 | ~15-25MB | ~10MB |

**核心优势**：Wails 可以将 Go 后端和 React 前端编译进**单一可执行文件**，Go 代码直接调用、无需 WebSocket 中转。现有 `internal/` 全部代码原样复用。

### 2.2 安装包方案

| 平台 | 工具 | 产物 |
|------|------|------|
| Windows | **Inno Setup** / NSIS | `天璇AutoAgent-Setup-1.0.0.exe` |
| macOS | **create-dmg** | `天璇AutoAgent-1.0.0.dmg` |

### 2.3 整体架构

```
┌──────────────────────────────────────────────────────────┐
│  天璇AutoAgent.exe  （单一可执行文件，~25MB）               │
│                                                          │
│  ┌──────────────────────────────────────────────────────┐ │
│  │  Wails Runtime                                       │ │
│  │  ┌────────────────────┐  ┌─────────────────────────┐ │ │
│  │  │  WebView2 (Win)    │  │  Go Backend (嵌入)       │ │ │
│  │  │  / WKWebView (Mac) │  │                         │ │ │
│  │  │                    │  │  app.New()              │ │ │
│  │  │  React 18 前端      │  │  ├─ Sessions           │ │ │
│  │  │  ├─ 欢迎页          │◄─►│  ├─ Messages           │ │ │
│  │  │  ├─ 模型配置页       │  │  ├─ CoderAgent         │ │ │
│  │  │  ├─ 聊天页          │  │  ├─ Permissions        │ │ │
│  │  │  ├─ 文件管理        │  │  ├─ LSP Clients        │ │ │
│  │  │  └─ 设置页          │  │  └─ History            │ │ │
│  │  └────────────────────┘  └─────────────────────────┘ │ │
│  └──────────────────────────────────────────────────────┘ │
│                                                          │
│  内嵌资源：                                                │
│  ├─ 前端 HTML/JS/CSS（Vite 构建产物）                       │
│  ├─ 图标/Logo（logo/*.png）                                │
│  └─ SQLite 数据库（运行时创建）                              │
└──────────────────────────────────────────────────────────┘
```

---

## 三、改造需求详细设计

### 需求 1：原生桌面界面应用

#### 3.1.1 Wails 项目初始化

在项目根目录创建 Wails 壳：

```
autoagent-main/
├── main.go                    # 改造：Wails 入口
├── app.go                     # 新增：Wails App 绑定
├── wails.json                 # 新增：Wails 配置
├── build/                     # 新增：构建资源
│   ├── appicon.png            # 天璇 Logo
│   ├── windows/               # Windows 特有资源
│   │   ├── icon.ico
│   │   └── info.json
│   └── darwin/                # macOS 特有资源
│       ├── icon.icns
│       └── Info.plist
├── internal/                  # 现有 Go 代码（不改动）
├── desktop/                   # 现有 React 前端（改造）
└── frontend/                  # 新增：Wails 前端入口
    ├── index.html
    ├── src/
    │   ├── main.tsx           # Wails 前端入口
    │   ├── App.tsx            # 改造后的主应用
    │   └── ...
    └── dist/                  # Vite 构建产物（嵌入二进制）
```

#### 3.1.2 `main.go` 改造

```go
package main

import (
    "embed"
    "log"

    "github.com/autoagent-ai/autoagent/internal/app"
    "github.com/autoagent-ai/autoagent/internal/config"
    "github.com/autoagent-ai/autoagent/internal/db"
    "github.com/wailsapp/wails/v2"
    "github.com/wailsapp/wails/v2/pkg/options"
    "github.com/wailsapp/wails/v2/pkg/options/assetserver"
    "github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
    // 1. 加载配置
    cwd, _ := os.Getwd()
    config.Load(cwd, false)

    // 2. 连接数据库
    conn, err := db.Connect()
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    // 3. 创建应用核心
    ctx := context.Background()
    application, err := app.New(ctx, conn)
    if err != nil {
        log.Fatal(err)
    }

    // 4. 启动 LSP 和 MCP（后台）
    go application.InitBackground(ctx)

    // 5. 创建 Wails 应用
    wailsApp := &WailsApp{app: application}

    // 6. 启动 Wails
    err = wails.Run(&options.App{
        Title:     "天璇AutoAgent编程系统",
        Width:     1280,
        Height:    800,
        MinWidth:  960,
        MinHeight: 600,
        AssetServer: &assetserver.Options{
            Assets: assets,
        },
        OnStartup:  wailsApp.startup,
        OnShutdown: wailsApp.shutdown,
        Windows: &windows.Options{
            WebviewIsTransparent: false,
            WindowIsTranslucent:  false,
        },
        // 单实例锁
        SingleInstanceLock: &options.SingleInstanceLock{
            UniqueId: "tianxuan-autoagent-desktop",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

#### 3.1.3 `app.go` — Go → JS 绑定层

```go
type WailsApp struct {
    app    *app.App
    ctx    context.Context
    cancel context.CancelFunc
}

func (a *WailsApp) startup(ctx context.Context) {
    a.ctx = ctx
    a.cancel, _ = context.WithCancel(ctx)
}

func (a *WailsApp) shutdown(ctx context.Context) {
    a.cancel()
    a.app.Shutdown()
}

// ========== 以下方法直接暴露给前端 JS 调用 ==========

// --- 会话管理 ---
func (a *WailsApp) ListSessions() ([]api.APISession, error)
func (a *WailsApp) CreateSession(title string) (*api.APISession, error)
func (a *WailsApp) DeleteSession(id string) error
func (a *WailsApp) GetSessionMessages(sessionID string) ([]api.APIMessage, error)

// --- 聊天 ---
func (a *WailsApp) SendMessage(sessionID string, content string) error
func (a *WailsApp) CancelAgent(sessionID string) error

// --- 模型配置（需求 6）---
func (a *WailsApp) ListModels() ([]api.APIModel, error)
func (a *WailsApp) UpdateModel(modelID string) error
func (a *WailsApp) GetConfig() (*ConfigView, error)
func (a *WailsApp) SaveConfig(cfg *ConfigView) error

// --- 本地模型发现（需求 7）---
func (a *WailsApp) DiscoverLocalModels(endpoint string) ([]LocalModelInfo, error)
func (a *WailsApp) SetLocalEndpoint(endpoint string) error

// --- 权限 ---
func (a *WailsApp) GrantPermission(id string) error
func (a *WailsApp) GrantPermissionForSession(id string) error
func (a *WailsApp) DenyPermission(id string) error

// --- 文件 ---
func (a *WailsApp) ListChangedFiles(sessionID string) ([]api.APIFile, error)
func (a *WailsApp) GetFileDiff(sessionID string, path string) (*api.APIFileDiff, error)

// --- 系统信息 ---
func (a *WailsApp) GetSystemInfo() (*SystemInfo, error)
func (a *WailsApp) SelectDirectory() (string, error)  // 原生目录选择对话框
func (a *WailsApp) SelectFile() (string, error)        // 原生文件选择对话框
```

#### 3.1.4 事件流：Go → 前端（Wails Events）

现有的 `internal/pubsub/` 机制通过 Wails 的 `runtime.EventsEmit()` 桥接到前端：

```go
func (a *WailsApp) startup(ctx context.Context) {
    a.ctx = ctx

    // 桥接 5 个 pubsub 到 Wails 事件
    go a.bridgeEvents()
}

func (a *WailsApp) bridgeEvents() {
    // Sessions
    sub := a.app.Sessions.Subscribe(a.ctx)
    for event := range sub {
        runtime.EventsEmit(a.ctx, "session:"+string(event.Type), event.Data)
    }

    // Messages
    msgSub := a.app.Messages.Subscribe(a.ctx)
    for event := range msgSub {
        runtime.EventsEmit(a.ctx, "message:"+string(event.Type), event.Data)
    }

    // Agent
    agentSub := a.app.CoderAgent.Subscribe(a.ctx)
    for event := range agentSub {
        runtime.EventsEmit(a.ctx, "agent", event)
    }

    // Permissions
    permSub := a.app.Permissions.Subscribe(a.ctx)
    for event := range permSub {
        runtime.EventsEmit(a.ctx, "permission", event.Data)
    }
}
```

前端监听：

```typescript
import { EventsOn } from '../wailsjs/runtime/runtime'

EventsOn('message:created', (msg: Message) => {
    useMessageStore.getState().upsertMessage(msg)
})
EventsOn('agent', (event: AgentEvent) => {
    // 流式更新 UI
})
EventsOn('permission', (req: PermissionRequest) => {
    usePermissionStore.getState().addPending(req)
})
```

**关键优势**：不再需要 WebSocket、HTTP 代理、CORS 中间件。所有通信走 Wails 原生 IPC。

---

### 需求 2：合并前后端为单一可执行文件

#### 3.2.1 构建流程

```bash
# 1. 构建前端资源
cd frontend && npm run build    # → frontend/dist/

# 2. Wails 构建（自动嵌入 frontend/dist/）
wails build -clean              # → build/bin/天璇AutoAgent.exe
# 或 macOS:
wails build -clean -platform darwin/universal  # → build/bin/天璇AutoAgent.app
```

Wails 的 `//go:embed all:frontend/dist` 指令将前端静态资源直接编译进 Go 二进制。用户拿到一个 `.exe`（Windows）或 `.app`（macOS），双击即运行。

#### 3.2.2 无需 WebSocket/HTTP 服务

Wails 模式下，移除以下不再需要的组件：

| 移除的组件 | 原因 |
|------------|------|
| `internal/api/server.go` | 不再需要 HTTP 服务器 |
| `internal/api/ws.go` | 不再需要 WebSocket |
| `internal/api/subscriber.go` | 改用 Wails Events |
| `vite.config.ts` 中的 proxy 配置 | 不再需要开发代理 |
| CORS 中间件 | 同进程，无跨域问题 |

保留 `internal/api/types.go` 和 `internal/api/handlers.go` 中的类型转换逻辑（复用为 Wails 绑定层的输入输出类型）。

#### 3.2.3 跨平台构建矩阵

```json
// wails.json
{
  "$schema": "https://wails.io/schemas/config.v2.json",
  "name": "天璇AutoAgent",
  "outputfilename": "天璇AutoAgent",
  "frontend:install": "npm install",
  "frontend:build": "npm run build",
  "frontend:dev:watcher": "npm run dev",
  "frontend:dev:serverUrl": "auto",
  "author": {
    "name": "软通动力"
  },
  "info": {
    "companyName": "软通动力信息技术（集团）股份有限公司",
    "productName": "天璇AutoAgent编程系统",
    "productVersion": "1.0.0",
    "copyright": "Copyright © 2026",
    "comments": "低代码应用开发工具链"
  }
}
```

---

### 需求 3：安装包 + 环境初始化

#### 3.3.1 Windows 安装包（Inno Setup）

创建 `installer/windows/setup.iss`：

```ini
[Setup]
AppName=天璇AutoAgent编程系统
AppVersion=1.0.0
AppPublisher=软通动力信息技术（集团）股份有限公司
DefaultDirName={pf}\天璇AutoAgent
DefaultGroupName=天璇AutoAgent编程系统
OutputBaseFilename=天璇AutoAgent-Setup-1.0.0
Compression=lzma2/ultra64
SolidCompression=yes
PrivilegesRequired=admin
SetupIconFile=..\..\build\appicon.png
UninstallDisplayIcon={app}\天璇AutoAgent.exe

[Languages]
Name: "chinesesimplified"; MessagesFile: "compiler:Languages\ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加图标:"

[Files]
Source: "..\..\build\bin\天璇AutoAgent.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\build\appicon.png"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\天璇AutoAgent"; Filename: "{app}\天璇AutoAgent.exe"
Name: "{commondesktop}\天璇AutoAgent"; Filename: "{app}\天璇AutoAgent.exe"

[Run]
Filename: "{app}\天璇AutoAgent.exe"; Description: "启动天璇AutoAgent"; Flags: nowait postinstall skipifsilent

[Code]
// 检查并安装 WebView2（Windows 10 需要）
function InitializeSetup: Boolean;
var
  ResultCode: Integer;
begin
  Result := True;
  // Windows 11 自带 WebView2，无需安装
  // Windows 10 需检查
  if not RegValueExists(HKEY_LOCAL_MACHINE,
    'SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BEB-22B831E2E8E8}',
    'pv') then
  begin
    // 下载并静默安装 WebView2 Bootstrapper
    ExtractTemporaryFile('MicrosoftEdgeWebview2Setup.exe');
    Exec(ExpandConstant('{tmp}\MicrosoftEdgeWebview2Setup.exe'),
      '/silent /install', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  end;
end;
```

#### 3.3.2 macOS 安装包

```bash
#!/bin/bash
# installer/macos/create-dmg.sh

APP_NAME="天璇AutoAgent"
APP_PATH="build/bin/${APP_NAME}.app"
DMG_NAME="${APP_NAME}-1.0.0.dmg"

create-dmg \
  --volname "${APP_NAME} 安装" \
  --volicon "build/appicon.icns" \
  --window-pos 200 120 \
  --window-size 600 400 \
  --icon-size 100 \
  --icon "${APP_NAME}.app" 175 190 \
  --app-drop-link 425 190 \
  "${DMG_NAME}" \
  "${APP_PATH}"
```

#### 3.3.3 首次启动环境初始化

在 `app.go` 的 `startup` 方法中加入首次启动检测：

```go
const initMarkerFile = ".tianxuan_initialized"

func (a *WailsApp) startup(ctx context.Context) {
    a.ctx = ctx

    // 首次启动：初始化环境
    if !a.isInitialized() {
        a.runFirstTimeSetup()
    }

    // 启动后台服务
    go a.app.InitBackground(ctx)
    go a.bridgeEvents()
}

func (a *WailsApp) isInitialized() bool {
    configDir := config.GetConfigDir()
    marker := filepath.Join(configDir, initMarkerFile)
    _, err := os.Stat(marker)
    return err == nil
}

func (a *WailsApp) runFirstTimeSetup() {
    configDir := config.GetConfigDir()

    // 1. 创建配置目录
    os.MkdirAll(configDir, 0755)
    os.MkdirAll(filepath.Join(configDir, "data"), 0755)
    os.MkdirAll(filepath.Join(configDir, "commands"), 0755)

    // 2. 生成默认配置文件
    defaultCfg := config.DefaultConfig()
    config.Save(defaultCfg)

    // 3. 标记已初始化
    marker := filepath.Join(configDir, initMarkerFile)
    os.WriteFile(marker, []byte(time.Now().Format(time.RFC3339)), 0644)

    // 4. 前端将显示欢迎页（由前端路由控制）
}
```

前端判断首次启动：

```typescript
// frontend/src/App.tsx
import { IsFirstLaunch } from '../wailsjs/go/main/WailsApp'

export default function App() {
    const [isFirstLaunch, setIsFirstLaunch] = useState(false)

    useEffect(() => {
        IsFirstLaunch().then(setIsFirstLaunch)
    }, [])

    if (isFirstLaunch) {
        return <WelcomePage onComplete={() => setIsFirstLaunch(false)} />
    }

    return <MainApp />
}
```

---

### 需求 4：欢迎页 "欢迎使用天璇AutoAgent编程系统!"

#### 3.4.1 欢迎页组件

```tsx
// frontend/src/components/welcome/WelcomePage.tsx

import { useState } from 'react'
import { CheckCircle, ArrowRight, Globe, Bot, Settings } from 'lucide-react'
import tianxuanLogo from '@/assets/logo.png'

interface WelcomePageProps {
    onComplete: () => void
}

type Step = 'welcome' | 'config-model' | 'config-api' | 'ready'

export function WelcomePage({ onComplete }: WelcomePageProps) {
    const [step, setStep] = useState<Step>('welcome')
    const [skipSetup, setSkipSetup] = useState(false)

    return (
        <div className="h-screen w-screen flex items-center justify-center bg-gradient-to-br from-slate-900 via-blue-950 to-slate-900">
            <div className="w-full max-w-lg">
                {step === 'welcome' && (
                    <div className="text-center space-y-8 animate-fade-in">
                        {/* Logo */}
                        <div className="flex justify-center">
                            <img
                                src={tianxuanLogo}
                                alt="天璇AutoAgent"
                                className="w-32 h-32 rounded-2xl shadow-2xl shadow-blue-500/20"
                            />
                        </div>

                        {/* 欢迎标题 */}
                        <div>
                            <h1 className="text-4xl font-bold text-white mb-3">
                                欢迎使用天璇AutoAgent编程系统!
                            </h1>
                            <p className="text-lg text-slate-400">
                                AI 驱动的低代码应用开发工具链
                            </p>
                        </div>

                        {/* 功能亮点 */}
                        <div className="grid grid-cols-3 gap-4 text-center">
                            <div className="p-4 rounded-xl bg-white/5 backdrop-blur">
                                <Bot className="w-8 h-8 mx-auto mb-2 text-blue-400" />
                                <p className="text-sm text-slate-300">多模型 AI 助手</p>
                            </div>
                            <div className="p-4 rounded-xl bg-white/5 backdrop-blur">
                                <Globe className="w-8 h-8 mx-auto mb-2 text-green-400" />
                                <p className="text-sm text-slate-300">支持本地模型</p>
                            </div>
                            <div className="p-4 rounded-xl bg-white/5 backdrop-blur">
                                <Settings className="w-8 h-8 mx-auto mb-2 text-purple-400" />
                                <p className="text-sm text-slate-300">可视化配置</p>
                            </div>
                        </div>

                        {/* 操作按钮 */}
                        <div className="space-y-3">
                            <button
                                onClick={() => setStep('config-model')}
                                className="w-full py-3 px-6 bg-blue-600 hover:bg-blue-500 text-white rounded-lg
                                           font-medium transition-colors flex items-center justify-center gap-2"
                            >
                                开始配置
                                <ArrowRight className="w-4 h-4" />
                            </button>
                            <button
                                onClick={onComplete}
                                className="w-full py-3 px-6 bg-transparent hover:bg-white/10 text-slate-400
                                           rounded-lg font-medium transition-colors"
                            >
                                跳过，稍后配置
                            </button>
                        </div>
                    </div>
                )}

                {step === 'config-model' && (
                    <ModelConfigStep
                        onNext={() => setStep('config-api')}
                        onBack={() => setStep('welcome')}
                    />
                )}

                {step === 'config-api' && (
                    <APIKeyConfigStep
                        onNext={() => setStep('ready')}
                        onBack={() => setStep('config-model')}
                    />
                )}

                {step === 'ready' && (
                    <div className="text-center space-y-6 animate-fade-in">
                        <CheckCircle className="w-20 h-20 mx-auto text-green-400" />
                        <h2 className="text-2xl font-bold text-white">配置完成!</h2>
                        <p className="text-slate-400">一切就绪，开始你的 AI 编程之旅</p>
                        <button
                            onClick={onComplete}
                            className="w-full py-3 px-6 bg-blue-600 hover:bg-blue-500 text-white
                                       rounded-lg font-medium transition-colors"
                        >
                            开始使用
                        </button>
                    </div>
                )}
            </div>
        </div>
    )
}
```

---

### 需求 5：Logo 替换

#### 3.5.1 Logo 资源处理

源文件：`logo/f807c0ca594d05530594b1fcdf7e36c7.png`

```bash
# 构建脚本中自动处理
# 1. 复制到前端资源目录
cp logo/f807c0ca594d05530594b1fcdf7e36c7.png frontend/src/assets/logo.png

# 2. 生成 Windows ICO
magick convert logo/f807c0ca594d05530594b1fcdf7e36c7.png \
    -define icon:auto-resize=256,128,96,64,48,32,16 \
    build/windows/icon.ico

# 3. 生成 macOS ICNS
mkdir -p build/darwin/icon.iconset
# ... 生成各尺寸 PNG
png2icns build/darwin/icon.icns build/darwin/icon.iconset/*.png

# 4. 生成应用图标（Wails）
cp logo/f807c0ca594d05530594b1fcdf7e36c7.png build/appicon.png
```

#### 3.5.2 前端替换点位

需要修改的所有位置：

| 文件 | 修改内容 |
|------|----------|
| `AppShell.tsx` 第 19 行 | `<span>⌬</span> OpenCode` → `<img src={logo} />` 天璇AutoAgent |
| `index.html` | `<title>OpenCode</title>` → `<title>天璇AutoAgent编程系统</title>` |
| `wails.json` | `"name": "天璇AutoAgent"` |
| `main.go` | `Title: "天璇AutoAgent编程系统"` |
| 任务栏/Dock 图标 | `build/appicon.png` |
| 安装包图标 | `build/windows/icon.ico` / `build/darwin/icon.icns` |
| 欢迎页 | `<img src={tianxuanLogo} />` |

---

### 需求 6：前端可视化模型和 API 配置

#### 3.6.1 设置页面

新增 `SettingsPage` 组件，包含三个选项卡：

```
┌─────────────────────────────────────────────────────────────┐
│  ⚙️ 设置                                                     │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  [模型配置]  [API 密钥]  [代理接口]  [通用设置]               │
│                                                             │
│  ── 模型配置 ──────────────────────────────────────────────  │
│                                                             │
│  AI 编码助手模型                                             │
│  ┌─────────────────────────────────────────────────────┐    │
│  │ Provider:  [Anthropic ▾]                             │    │
│  │ Model:     [Claude 4 Sonnet ▾]                       │    │
│  │ Max Tokens: [5000]  Reasoning: [medium ▾]            │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                             │
│  摘要/标题/任务模型                                           │
│  ┌─────────────────────────────────────────────────────┐    │
│  │ Summarizer: [Claude 4 Sonnet ▾]                      │    │
│  │ Title:      [Claude 4 Sonnet ▾]                      │    │
│  │ Task:       [Claude 4 Sonnet ▾]                      │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                             │
│  ── 本地模型（LM Studio / Ollama 等）─────────────────────   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐    │
│  │ 端点地址: [http://localhost:1234/v1          ] [扫描]  │    │
│  │                                                     │    │
│  │ 发现 3 个模型：                                      │    │
│  │ ┌───────────────────────────────────────┐            │    │
│  │ │ ○ Qwen/Qwen3-8B (8192 context)       │            │    │
│  │ │ ● deepseek-r1:14b (4096 context)  ✓  │  ← 当前    │    │
│  │ │ ○ llama3:8b (8192 context)            │            │    │
│  │ └───────────────────────────────────────┘            │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                             │
│                              [取消]  [保存配置]               │
└─────────────────────────────────────────────────────────────┘
```

#### 3.6.2 Go 后端绑定

```go
// app.go — 模型配置相关方法

// ConfigView 对前端暴露的配置视图
type ConfigView struct {
    Providers       map[string]ProviderView `json:"providers"`
    Agents          map[string]AgentView    `json:"agents"`
    LocalEndpoint   string                  `json:"localEndpoint"`
    DiscoveredLocal []LocalModelInfo         `json:"discoveredLocal"`
    ProxySettings   *ProxySettings           `json:"proxySettings"`
    Shell           ShellView                `json:"shell"`
    AutoCompact     bool                     `json:"autoCompact"`
}

type ProviderView struct {
    Name     string `json:"name"`
    HasKey   bool   `json:"hasKey"`   // 不返回实际 key，只返回是否已配置
    Disabled bool   `json:"disabled"`
    Models   []ModelView `json:"models"`
}

type LocalModelInfo struct {
    ID            string `json:"id"`
    Name          string `json:"name"`
    ContextLength int64  `json:"contextLength"`
    State         string `json:"state"`  // "loaded", "not-loaded"
}

// GetConfig 返回当前配置（隐藏敏感信息）
func (a *WailsApp) GetConfig() (*ConfigView, error) {
    cfg := config.Get()
    view := &ConfigView{}

    // 遍历所有 provider
    for name, p := range cfg.Providers {
        view.Providers[string(name)] = ProviderView{
            HasKey:   p.APIKey != "",
            Disabled: p.Disabled,
            Models:   getProviderModels(name),
        }
    }

    // 本地模型
    if cfg.LocalEndpoint != "" {
        view.LocalEndpoint = cfg.LocalEndpoint
        view.DiscoveredLocal = discoverLocalModels(cfg.LocalEndpoint)
    }

    return view, nil
}

// SaveProviderAPIKey 保存某个 provider 的 API key
func (a *WailsApp) SaveProviderAPIKey(provider string, apiKey string) error {
    return config.UpdateProvider(models.ModelProvider(provider), apiKey)
}

// UpdateAgentModel 更新某个 agent 角色的模型
func (a *WailsApp) UpdateAgentModel(agentName string, modelID string) error {
    return config.UpdateAgent(config.AgentName(agentName), models.ModelID(modelID))
}

// DiscoverLocalModels 扫描本地端点发现可用模型
func (a *WailsApp) DiscoverLocalModels(endpoint string) ([]LocalModelInfo, error) {
    models := discoverLocalModels(endpoint)
    return models, nil
}

// SetLocalEndpoint 设置本地模型端点并重载模型
func (a *WailsApp) SetLocalEndpoint(endpoint string) error {
    os.Setenv("LOCAL_ENDPOINT", endpoint)
    models.ReloadLocalModels(endpoint)
    return nil
}
```

#### 3.6.3 前端设置组件

```tsx
// frontend/src/components/settings/SettingsPage.tsx

import { useState, useEffect } from 'react'
import {
    GetConfig, SaveProviderAPIKey, UpdateAgentModel,
    DiscoverLocalModels, SetLocalEndpoint, SaveConfig
} from '../../wailsjs/go/main/WailsApp'

export function SettingsPage({ onClose }: { onClose: () => void }) {
    const [tab, setTab] = useState<'model' | 'api' | 'proxy' | 'general'>('model')
    const [config, setConfig] = useState<ConfigView | null>(null)

    useEffect(() => { GetConfig().then(setConfig) }, [])

    return (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
            <div className="bg-card w-[700px] max-h-[80vh] rounded-xl shadow-2xl border border-border overflow-hidden">
                {/* Tab bar */}
                <div className="flex border-b border-border">
                    {(['model', 'api', 'proxy', 'general'] as const).map(t => (
                        <button key={t} onClick={() => setTab(t)}
                            className={`flex-1 py-3 text-sm font-medium transition-colors
                                ${tab === t ? 'text-primary border-b-2 border-primary' : 'text-muted-foreground'}`}
                        >
                            {tabLabels[t]}
                        </button>
                    ))}
                </div>

                {/* Tab content */}
                <div className="p-6 overflow-y-auto max-h-[60vh]">
                    {tab === 'model' && <ModelConfigTab config={config} />}
                    {tab === 'api' && <APIKeyConfigTab config={config} />}
                    {tab === 'proxy' && <ProxyConfigTab config={config} />}
                    {tab === 'general' && <GeneralConfigTab config={config} />}
                </div>

                {/* Footer */}
                <div className="flex justify-end gap-3 p-4 border-t border-border">
                    <button onClick={onClose} className="px-4 py-2 rounded-lg text-muted-foreground hover:bg-muted">
                        取消
                    </button>
                    <button onClick={handleSave} className="px-4 py-2 rounded-lg bg-primary text-white hover:opacity-90">
                        保存配置
                    </button>
                </div>
            </div>
        </div>
    )
}
```

---

### 需求 7：支持 LM Studio 等本地化部署模型

#### 3.7.1 现有支持分析

代码库已具备 LM Studio 支持（`internal/llm/models/local.go`）：

```go
// 已实现：
// 1. 读取 LOCAL_ENDPOINT 环境变量
// 2. 尝试 LM Studio Beta API: /api/v0/models
// 3. 回退到 OpenAI 兼容: /v1/models
// 4. 自动注册模型（前缀 "local."）
```

**不足之处**：
- 仅通过环境变量配置，无 UI
- 启动时一次性扫描，不支持运行时刷新
- 不支持 Ollama 等其他本地服务

#### 3.7.2 增强：统一本地模型发现

```go
// internal/llm/models/local.go — 增强

type LocalProvider string

const (
    LocalProviderLMStudio LocalProvider = "lmstudio"
    LocalProviderOllama   LocalProvider = "ollama"
    LocalProviderCustom   LocalProvider = "custom"
)

type LocalEndpoint struct {
    URL      string
    Provider LocalProvider
    APIPath  string
}

// 预定义端点模板
var presetEndpoints = []LocalEndpoint{
    {URL: "http://localhost:1234/v1", Provider: LocalProviderLMStudio, APIPath: "api/v0/models"},
    {URL: "http://localhost:11434/v1", Provider: LocalProviderOllama, APIPath: "v1/models"},
    {URL: "http://localhost:8080/v1", Provider: LocalProviderCustom, APIPath: "v1/models"},
}

// DiscoverAllLocalModels 扫描所有预定义端点
func DiscoverAllLocalModels() []LocalModelInfo {
    var all []LocalModelInfo
    for _, ep := range presetEndpoints {
        models := discoverFromEndpoint(ep)
        all = append(all, models...)
    }
    return all
}

// DiscoverFromEndpoint 扫描指定端点
func DiscoverFromEndpoint(url string) ([]LocalModelInfo, error) {
    // 尝试 LM Studio 格式
    models := listLocalModels(url + "/api/v0/models")
    if len(models) > 0 {
        return convertLocalModels(models), nil
    }

    // 尝试 OpenAI 兼容格式
    models = listLocalModels(url + "/v1/models")
    if len(models) > 0 {
        return convertLocalModels(models), nil
    }

    return nil, fmt.Errorf("未发现可用模型")
}
```

#### 3.7.3 前端：本地模型配置 Tab

```tsx
// frontend/src/components/settings/LocalModelTab.tsx

export function LocalModelTab() {
    const [endpoint, setEndpoint] = useState('http://localhost:1234/v1')
    const [scanning, setScanning] = useState(false)
    const [models, setModels] = useState<LocalModelInfo[]>([])

    async function scan() {
        setScanning(true)
        try {
            const found = await DiscoverLocalModels(endpoint)
            setModels(found)
        } catch (err) {
            // 显示错误
        } finally {
            setScanning(false)
        }
    }

    // 快捷预设按钮
    const presets = [
        { name: 'LM Studio', url: 'http://localhost:1234/v1' },
        { name: 'Ollama', url: 'http://localhost:11434/v1' },
        { name: '自定义', url: '' },
    ]

    return (
        <div className="space-y-4">
            <h3 className="text-sm font-medium">本地模型服务</h3>

            {/* 预设快捷按钮 */}
            <div className="flex gap-2">
                {presets.map(p => (
                    <button key={p.name} onClick={() => { setEndpoint(p.url); scan() }}
                        className="px-3 py-1.5 text-xs rounded-lg border border-border hover:bg-muted">
                        {p.name}
                    </button>
                ))}
            </div>

            {/* 端点输入 + 扫描 */}
            <div className="flex gap-2">
                <input value={endpoint} onChange={e => setEndpoint(e.target.value)}
                    className="flex-1 px-3 py-2 rounded-lg bg-muted text-sm font-mono" />
                <button onClick={scan} disabled={scanning}
                    className="px-4 py-2 rounded-lg bg-primary text-white text-sm">
                    {scanning ? '扫描中...' : '扫描'}
                </button>
            </div>

            {/* 发现的模型列表 */}
            {models.length > 0 && (
                <div className="space-y-2">
                    {models.map(m => (
                        <div key={m.id}
                            className="flex items-center justify-between p-3 rounded-lg border border-border">
                            <div>
                                <p className="text-sm font-medium">{m.name}</p>
                                <p className="text-xs text-muted-foreground">
                                    {m.contextLength.toLocaleString()} tokens 上下文
                                    {m.state === 'loaded' && <span className="ml-2 text-green-400">● 已加载</span>}
                                </p>
                            </div>
                            <button onClick={() => selectLocalModel(m.id)}
                                className="px-3 py-1 text-xs rounded-lg bg-blue-600 text-white">
                                选择
                            </button>
                        </div>
                    ))}
                </div>
            )}
        </div>
    )
}
```

---

### 需求 8：支持 cc switch 接入代理模型接口

#### 3.8.1 cc switch 协议分析

cc switch 是一种模型代理切换机制，通常指：
- 通过统一的代理网关转发请求到不同 LLM provider
- 支持动态切换目标模型，无需修改客户端 API key
- 代理端处理认证、计费、限流

#### 3.8.2 代理配置模型

在 `internal/config/` 中新增代理配置：

```go
// internal/config/config.go — 新增

type ProxyConfig struct {
    Enabled    bool              `json:"enabled"`
    Type       string            `json:"type"`       // "ccswitch", "openai-compatible", "custom"
    BaseURL    string            `json:"baseURL"`    // 代理网关地址
    APIKey     string            `json:"apiKey"`     // 代理认证密钥
    Headers    map[string]string `json:"headers"`    // 自定义请求头
    ModelMap   map[string]string `json:"modelMap"`   // 模型名映射: 本地ID → 代理端ID
}
```

配置示例（`.autoagent.json`）：

```json
{
  "proxy": {
    "enabled": true,
    "type": "ccswitch",
    "baseURL": "https://proxy.example.com/v1",
    "apiKey": "sk-proxy-xxx",
    "modelMap": {
      "anthropic.claude-4-sonnet": "claude-4-sonnet",
      "openai.gpt-4.1": "gpt-4.1"
    }
  }
}
```

#### 3.8.3 代理 Provider 实现

```go
// internal/llm/provider/proxy.go — 新增

type proxyClient struct {
    providerOptions providerClientOptions
    options         proxyOptions
    client          openai.Client  // 复用 OpenAI 兼容协议
}

type proxyOptions struct {
    baseURL  string
    apiKey   string
    headers  map[string]string
    modelMap map[string]string
}

func newProxyClient(opts providerClientOptions) ProxyClient {
    cfg := config.Get()
    proxyOpts := proxyOptions{
        baseURL:  cfg.Proxy.BaseURL,
        apiKey:   cfg.Proxy.APIKey,
        headers:  cfg.Proxy.Headers,
        modelMap: cfg.Proxy.ModelMap,
    }

    clientOpts := []option.RequestOption{
        option.WithBaseURL(proxyOpts.baseURL),
    }
    if proxyOpts.apiKey != "" {
        clientOpts = append(clientOpts, option.WithAPIKey(proxyOpts.apiKey))
    }
    for k, v := range proxyOpts.headers {
        clientOpts = append(clientOpts, option.WithHeader(k, v))
    }

    return &proxyClient{
        providerOptions: opts,
        options:         proxyOpts,
        client:          openai.NewClient(clientOpts...),
    }
}

// resolveModel 将本地模型 ID 映射到代理端模型 ID
func (p *proxyClient) resolveModel(modelID models.ModelID) string {
    if mapped, ok := p.options.modelMap[string(modelID)]; ok {
        return mapped
    }
    // 尝试去掉 provider 前缀
    parts := strings.SplitN(string(modelID), ".", 2)
    if len(parts) == 2 {
        return parts[1]
    }
    return string(modelID)
}
```

#### 3.8.4 Provider 工厂集成

```go
// internal/llm/provider/provider.go — 修改

func NewProvider(agentName config.AgentName, modelID models.ModelID, tools []tools.BaseTool) (Service, error) {
    cfg := config.Get()
    model, ok := models.SupportedModels[modelID]
    if !ok {
        return nil, fmt.Errorf("unsupported model: %s", modelID)
    }

    // 优先检查代理配置
    if cfg.Proxy != nil && cfg.Proxy.Enabled {
        return newProxyProvider(agentName, model, tools), nil
    }

    // 正常 provider 选择逻辑
    switch model.Provider {
    case models.ProviderAnthropic:
        // ... 现有逻辑
    }
}
```

#### 3.8.5 前端代理配置 Tab

```
┌─ 代理接口配置 ──────────────────────────────────────────────┐
│                                                             │
│  ☑ 启用模型代理                                             │
│                                                             │
│  代理类型:  [cc switch ▾]                                   │
│                                                             │
│  网关地址:  [https://proxy.example.com/v1           ]       │
│  认证密钥:  [••••••••••••••••••••••••]  [显示]  [测试连接]    │
│                                                             │
│  ── 模型映射 ─────────────────────────────────────────────  │
│                                                             │
│  本地模型                    代理端模型                       │
│  [claude-4-sonnet     ▾] →  [claude-4-sonnet        ]      │
│  [gpt-4.1             ▾] →  [gpt-4.1                ]      │
│  [gemini-2.5-pro      ▾] →  [gemini-2.5-pro         ]      │
│                                                             │
│  [+ 添加映射]                                                │
│                                                             │
│  ── 连接测试 ─────────────────────────────────────────────  │
│                                                             │
│  状态: ✓ 连接成功  延迟: 45ms  可用模型: 12 个               │
│                                                             │
│  [取消]  [保存配置]                                          │
└─────────────────────────────────────────────────────────────┘
```

```go
// Wails 绑定方法
func (a *WailsApp) TestProxyConnection(baseURL, apiKey string) (*ProxyTestResult, error) {
    // 发送一个简单的 models list 请求验证连通性
    client := openai.NewClient(
        option.WithBaseURL(baseURL),
        option.WithAPIKey(apiKey),
    )

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    start := time.Now()
    models, err := client.Models.List(ctx)
    if err != nil {
        return &ProxyTestResult{Success: false, Error: err.Error()}, nil
    }

    return &ProxyTestResult{
        Success:    true,
        LatencyMs:  time.Since(start).Milliseconds(),
        ModelCount: len(models.Data),
    }, nil
}

type ProxyTestResult struct {
    Success    bool   `json:"success"`
    Error      string `json:"error,omitempty"`
    LatencyMs  int64  `json:"latencyMs"`
    ModelCount int    `json:"modelCount"`
}
```

---

## 四、前端整体页面路由

```
┌───────────────────────────────────────────────────────────┐
│                        App.tsx                             │
│                                                           │
│  isFirstLaunch?                                           │
│  ├── YES → WelcomePage（欢迎页 + 引导配置）                 │
│  └── NO  → MainLayout                                     │
│           ├── Sidebar（Logo + 会话列表 + 设置入口）          │
│           ├── ChatPanel（消息列表 + 输入框）                 │
│           ├── ContextPanel（文件变更 + Diff）               │
│           ├── StatusBar（模型 + Token + 状态）              │
│           └── Overlays                                    │
│               ├── SettingsPage（设置弹窗）                  │
│               ├── PermissionDialog（权限审批）              │
│               └── ModelSelector（模型快速切换）             │
└───────────────────────────────────────────────────────────┘
```

---

## 五、目录结构变化总览

```
autoagent-main/
├── main.go                      # 改造：Wails 入口
├── app.go                       # 新增：Wails Go↔JS 绑定层
├── wails.json                   # 新增：Wails 配置
├── logo/
│   └── f807c0ca594d05530594b1fcdf7e36c7.png
├── build/                       # 新增：Wails 构建资源
│   ├── appicon.png              # 从 logo/ 复制
│   ├── windows/
│   │   ├── icon.ico
│   │   └── info.json
│   └── darwin/
│       ├── icon.icns
│       └── Info.plist
├── installer/                   # 新增：安装包脚本
│   ├── windows/
│   │   └── setup.iss            # Inno Setup 脚本
│   └── macos/
│       └── create-dmg.sh
├── frontend/                    # 新增/改造：Wails 前端
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts           # 简化：移除 proxy 配置
│   ├── wailsjs/                 # 自动生成：Go 绑定 JS 桥接
│   │   ├── go/main/
│   │   │   └── WailsApp.js      # 自动生成的调用桩
│   │   └── runtime/
│   │       └── runtime.js       # Wails 运行时
│   └── src/
│       ├── main.tsx
│       ├── App.tsx              # 改造：加入路由、首次启动检测
│       ├── assets/
│       │   └── logo.png         # 天璇 Logo
│       ├── components/
│       │   ├── welcome/         # 新增
│       │   │   └── WelcomePage.tsx
│       │   ├── settings/        # 新增
│       │   │   ├── SettingsPage.tsx
│       │   │   ├── ModelConfigTab.tsx
│       │   │   ├── APIKeyConfigTab.tsx
│       │   │   ├── ProxyConfigTab.tsx
│       │   │   ├── LocalModelTab.tsx
│       │   │   └── GeneralConfigTab.tsx
│       │   ├── layout/          # 改造
│       │   │   ├── AppShell.tsx  # Logo 替换
│       │   │   ├── Sidebar.tsx   # 加入设置入口
│       │   │   └── StatusBar.tsx
│       │   └── chat/            # 保留
│       │       ├── ChatPanel.tsx
│       │       ├── ChatInput.tsx
│       │       ├── MessageBubble.tsx
│       │       └── PermissionDialog.tsx
│       ├── lib/
│       │   ├── types.ts         # 扩展：新增配置类型
│       │   └── store.ts         # 改造：Wails 调用替代 fetch
│       └── styles/
│           └── globals.css
├── internal/                    # 现有 Go 代码
│   ├── config/
│   │   └── config.go            # 修改：新增 ProxyConfig
│   ├── llm/
│   │   ├── models/
│   │   │   └── local.go         # 修改：增强本地模型发现
│   │   └── provider/
│   │       ├── proxy.go         # 新增：代理 Provider
│   │       └── provider.go      # 修改：工厂支持代理
│   ├── api/                     # 保留 types.go，其余可选
│   └── (其余不变)
├── desktop/                     # 可选保留，用于浏览器开发模式
└── Makefile                     # 新增：统一构建脚本
```

---

## 六、Makefile 构建

```makefile
.PHONY: all dev build build-win build-mac installer clean

# 前端依赖
frontend-deps:
	cd frontend && npm install

# 开发模式（热重载）
dev: frontend-deps
	wails dev

# 构建 Windows
build-win: frontend-deps
	wails build -clean -platform windows/amd64
	cp logo/f807c0ca594d05530594b1fcdf7e36c7.png build/appicon.png

# 构建 macOS
build-mac: frontend-deps
	wails build -clean -platform darwin/universal

# Windows 安装包
installer-win: build-win
	iscc installer/windows/setup.iss

# macOS 安装包
installer-mac: build-mac
	bash installer/macos/create-dmg.sh

# 全部构建
all: build-win build-mac

clean:
	rm -rf build/bin frontend/dist
```

---

## 七、实施阶段

### Phase 1：Wails 壳 + 品牌化（1 周）

| 任务 | 涉及文件 |
|------|----------|
| 初始化 Wails 项目 | `wails.json`, `main.go`, `app.go` |
| 移植现有前端到 Wails | `frontend/` |
| Logo 替换（所有位置） | `AppShell.tsx`, `index.html`, `build/` |
| 欢迎页实现 | `WelcomePage.tsx` |
| 移除 WebSocket/HTTP 依赖 | `frontend/src/lib/ws.ts` → Wails Events |

**验收**：`wails dev` 启动后显示欢迎页，Logo 为天璇图标，关闭欢迎页后进入聊天界面。

### Phase 2：可视化模型配置（1 周）

| 任务 | 涉及文件 |
|------|----------|
| Go 端：ConfigView + 绑定方法 | `app.go` |
| 设置页框架 + Tab 切换 | `SettingsPage.tsx` |
| API Key 配置 Tab | `APIKeyConfigTab.tsx` |
| 模型选择 Tab | `ModelConfigTab.tsx` |
| 通用设置 Tab | `GeneralConfigTab.tsx` |

**验收**：在前端 UI 配置 API Key 后，可正常对话。切换模型后立即生效。

### Phase 3：本地模型 + 代理接口（1 周）

| 任务 | 涉及文件 |
|------|----------|
| Go 端：增强本地模型发现 | `internal/llm/models/local.go` |
| Go 端：ProxyConfig + proxy Provider | `internal/config/config.go`, `internal/llm/provider/proxy.go` |
| 前端：本地模型配置 Tab | `LocalModelTab.tsx` |
| 前端：代理配置 Tab | `ProxyConfigTab.tsx` |
| 连接测试功能 | `app.go` (TestProxyConnection) |

**验收**：扫描 LM Studio → 发现模型 → 选择使用。配置 cc switch 代理 → 测试连通 → 切换使用。

### Phase 4：安装包 + 首次启动（3 天）

| 任务 | 涉及文件 |
|------|----------|
| Inno Setup 脚本 | `installer/windows/setup.iss` |
| macOS DMG 脚本 | `installer/macos/create-dmg.sh` |
| WebView2 引导安装 | Inno Setup [Code] 段 |
| 首次启动环境初始化 | `app.go` (runFirstTimeSetup) |
| Makefile 统一构建 | `Makefile` |

**验收**：双击安装包 → 安装完成 → 桌面出现图标 → 双击启动 → 显示欢迎页。

### Phase 5：测试与打磨（3 天）

| 任务 | 描述 |
|------|------|
| Windows 10/11 兼容性测试 | WebView2、文件路径、权限 |
| macOS 12+ 兼容性测试 | Apple Silicon + Intel |
| 中文 UI 全面检查 | 所有文案、错误信息 |
| 性能优化 | 启动时间 < 3s、内存 < 200MB |
| 边界测试 | 无 API Key 时降级、网络断开时提示 |

---

## 八、依赖变更

### Go 依赖（新增）

```
github.com/wailsapp/wails/v2  v2.10
```

### 前端依赖（变更）

```diff
  "dependencies": {
    "react": "^18.3.1",
    "react-dom": "^18.3.1",
    "zustand": "^5.0.2",
    "lucide-react": "^0.468.0",
    "react-markdown": "^9.0.3",
    "rehype-highlight": "^7.0.2",
    "remark-gfm": "^4.0.0",
    "highlight.js": "^11.11.1",
-   // 移除 WebSocket 相关（不再需要）
  }
```

### 移除的依赖

- `gorilla/websocket` — Wails 内部处理
- CORS 中间件代码

### 构建工具（新增）

```
Wails CLI v2.10+
Inno Setup 6.x (Windows)
create-dmg (macOS)
ImageMagick (图标转换)
```

---

## 九、风险与缓解

| 风险 | 概率 | 缓解措施 |
|------|------|----------|
| Wails WebView2 在 Win10 缺失 | 中 | 安装包内嵌 WebView2 Bootstrapper 自动安装 |
| Wails v2 与 Go 1.24 兼容性 | 低 | Wails v2 已支持 Go 1.24 |
| 二进制体积过大 | 低 | Go 编译 + UPX 压缩，预计 25-35MB |
| 本地模型 API 格式不统一 | 中 | 预置 LM Studio / Ollama / OpenAI 兼容三种探测 |
| cc switch 协议私有化 | 中 | 实现为 OpenAI 兼容代理 + 自定义 Header，覆盖大多数场景 |
| macOS 签名公证 | 高 | 测试阶段可用 `xattr -cr` 绕过；发布阶段需 Apple Developer 账号 |
