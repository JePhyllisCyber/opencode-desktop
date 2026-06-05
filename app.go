package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/JePhyllisCyber/AutoAgent/internal/app"
	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/JePhyllisCyber/AutoAgent/internal/db"
	"github.com/JePhyllisCyber/AutoAgent/internal/history"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/agent"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/models"
	"github.com/JePhyllisCyber/AutoAgent/internal/logging"
	"github.com/JePhyllisCyber/AutoAgent/internal/lsp"
	"github.com/JePhyllisCyber/AutoAgent/internal/message"
	"github.com/JePhyllisCyber/AutoAgent/internal/permission"
	"github.com/JePhyllisCyber/AutoAgent/internal/session"
	"github.com/JePhyllisCyber/AutoAgent/internal/skill"
	"github.com/JePhyllisCyber/AutoAgent/internal/version"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const initMarkerFile = ".tianxuan_initialized"

// WailsApp is the binding struct exposed to the frontend via Wails IPC.
// All exported methods are auto-generated as JS bindings in wailsjs/go/main/WailsApp.js
type WailsApp struct {
	app           *app.App
	ctx           context.Context
	conn          *sql.DB
	pendingPerms  sync.Map // id → permission.PermissionRequest (for ID-based lookup from frontend)
}

// ---------- Lifecycle ----------

func (a *WailsApp) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *WailsApp) shutdown(_ context.Context) {
	if a.app != nil {
		a.app.Shutdown()
	}
}

// InitApp initializes the core application (called from frontend after Wails window loads).
// Returns a JSON object with status info. If no LLM provider is configured, the app
// still starts but the agent won't be available until the user configures one.
// Can be called multiple times — on subsequent calls it will try to upgrade from
// partial mode to full mode (e.g. after user saves an API key).
func (a *WailsApp) InitApp() string {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	result := map[string]interface{}{
		"ready":  false,
		"reason": "",
	}

	application, err := app.New(ctx, a.conn)
	if err != nil {
		// App can fail if no LLM provider is configured — this is OK,
		// the user will be guided to the settings/welcome page.
		logging.Warn("App initialization incomplete", "error", err)
		result["reason"] = "No LLM provider configured. Please configure an API key in Settings."

		// Only create partial app on first call; keep existing on subsequent calls
		if a.app == nil {
			q := db.New(a.conn)
			sessions := session.NewService(q)
			messages := message.NewService(q)
			files := history.NewService(q, a.conn)
			perms := permission.NewPermissionService()

			a.app = &app.App{
				Sessions:    sessions,
				Messages:    messages,
				History:     files,
				Permissions: perms,
				LSPClients:  make(map[string]*lsp.Client),
			}

			// Bridge events even in partial mode
			go a.bridgePubSubEvents(ctx)
		}

		data, _ := json.Marshal(result)
		return string(data)
	}

	// Success — replace the old app (partial or full) with the new one
	a.app = application
	result["ready"] = true

	// Initialize MCP tools in background
	go func() {
		defer logging.RecoverPanic("mcp-init", nil)
		ctxWithTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		agent.GetMcpTools(ctxWithTimeout, a.app.Permissions)
	}()

	// Bridge pubsub events to Wails frontend
	go a.bridgePubSubEvents(ctx)

	data, _ := json.Marshal(result)
	return string(data)
}

// bridgePubSubEvents subscribes to all 5 pubsub brokers and forwards
// events to the frontend via Wails EventsEmit.
func (a *WailsApp) bridgePubSubEvents(ctx context.Context) {
	// Sessions
	go func() {
		defer logging.RecoverPanic("bridge-sessions", nil)
		ch := a.app.Sessions.Subscribe(ctx)
		for event := range ch {
			wailsRuntime.EventsEmit(a.ctx, "session:"+string(event.Type), sessionToMap(event.Payload))
		}
	}()

	// Messages
	go func() {
		defer logging.RecoverPanic("bridge-messages", nil)
		ch := a.app.Messages.Subscribe(ctx)
		for event := range ch {
			wailsRuntime.EventsEmit(a.ctx, "message:"+string(event.Type), messageToMap(event.Payload))
		}
	}()

	// Agent (only if CoderAgent is available - nil in partial mode)
	if a.app.CoderAgent != nil {
		go func() {
			defer logging.RecoverPanic("bridge-agent", nil)
			ch := a.app.CoderAgent.Subscribe(ctx)
			for event := range ch {
				wailsRuntime.EventsEmit(a.ctx, "agent", agentEventToMap(event.Payload))
			}
		}()
	}

	// Permissions — cache requests for ID-based lookup
	go func() {
		defer logging.RecoverPanic("bridge-permissions", nil)
		ch := a.app.Permissions.Subscribe(ctx)
		for event := range ch {
			if event.Type == "created" {
				a.pendingPerms.Store(event.Payload.ID, event.Payload)
			}
			wailsRuntime.EventsEmit(a.ctx, "permission:"+string(event.Type), event.Payload)
		}
	}()

	// History (file changes)
	go func() {
		defer logging.RecoverPanic("bridge-history", nil)
		ch := a.app.History.Subscribe(ctx)
		for event := range ch {
			wailsRuntime.EventsEmit(a.ctx, "history:"+string(event.Type), event.Payload)
		}
	}()
}

// ---------- Sessions ----------

func (a *WailsApp) ListSessions() ([]interface{}, error) {
	sessions, err := a.app.Sessions.List(a.ctx)
	if err != nil {
		return nil, err
	}
	result := make([]interface{}, len(sessions))
	for i, s := range sessions {
		result[i] = sessionToMap(s)
	}
	return result, nil
}

func (a *WailsApp) CreateSession(title string) (interface{}, error) {
	if title == "" {
		title = "New Session"
	}
	sess, err := a.app.Sessions.Create(a.ctx, title)
	if err != nil {
		return nil, err
	}
	return sessionToMap(sess), nil
}

func (a *WailsApp) DeleteSession(id string) error {
	return a.app.Sessions.Delete(a.ctx, id)
}

func (a *WailsApp) RenameSession(id string, title string) error {
	sess, err := a.app.Sessions.Get(a.ctx, id)
	if err != nil {
		return err
	}
	sess.Title = title
	_, err = a.app.Sessions.Save(a.ctx, sess)
	return err
}

// ---------- Messages ----------

func (a *WailsApp) GetSessionMessages(sessionID string) ([]interface{}, error) {
	msgs, err := a.app.Messages.List(a.ctx, sessionID)
	if err != nil {
		return nil, err
	}
	result := make([]interface{}, len(msgs))
	for i, m := range msgs {
		result[i] = messageToMap(m)
	}
	return result, nil
}

// messageToMap converts a Go Message struct to a snake_case map for the frontend.
// The Go struct uses PascalCase fields without JSON tags, so Wails would serialize
// them as PascalCase which doesn't match the TypeScript types.
func messageToMap(m message.Message) map[string]interface{} {
	parts := make([]interface{}, len(m.Parts))
	for i, p := range m.Parts {
		parts[i] = partToMap(p)
	}
	return map[string]interface{}{
		"id":         m.ID,
		"role":       string(m.Role),
		"session_id": m.SessionID,
		"parts":      parts,
		"model":      string(m.Model),
		"created_at": m.CreatedAt,
		"updated_at": m.UpdatedAt,
	}
}

func partToMap(p message.ContentPart) map[string]interface{} {
	switch v := p.(type) {
	case message.TextContent:
		return map[string]interface{}{"type": "text", "data": map[string]interface{}{"text": v.Text}}
	case message.ReasoningContent:
		return map[string]interface{}{"type": "reasoning", "data": map[string]interface{}{"thinking": v.Thinking}}
	case message.ImageURLContent:
		return map[string]interface{}{"type": "image_url", "data": map[string]interface{}{"url": v.URL, "detail": v.Detail}}
	case message.BinaryContent:
		return map[string]interface{}{"type": "binary", "data": map[string]interface{}{"path": v.Path, "mime_type": v.MIMEType}}
	case message.ToolCall:
		return map[string]interface{}{
			"type": "tool_call",
			"data": map[string]interface{}{
				"id": v.ID, "name": v.Name, "input": v.Input,
				"type": v.Type, "finished": v.Finished,
			},
		}
	case message.ToolResult:
		return map[string]interface{}{
			"type": "tool_result",
			"data": map[string]interface{}{
				"tool_call_id": v.ToolCallID, "name": v.Name,
				"content": v.Content, "metadata": v.Metadata, "is_error": v.IsError,
			},
		}
	case message.Finish:
		data := map[string]interface{}{"reason": string(v.Reason), "time": v.Time}
		if v.Error != "" {
			data["error"] = v.Error
		}
		return map[string]interface{}{"type": "finish", "data": data}
	default:
		return map[string]interface{}{"type": "unknown", "data": nil}
	}
}

// ---------- Chat ----------

func (a *WailsApp) SendMessage(sessionID string, content string) (string, error) {
	if a.app.CoderAgent == nil {
		return "", fmt.Errorf("AI agent not available — please configure an API key in Settings first")
	}

	if sessionID == "" {
		sess, err := a.app.Sessions.Create(a.ctx, "New Session")
		if err != nil {
			return "", err
		}
		sessionID = sess.ID
	}

	done, err := a.app.CoderAgent.Run(a.ctx, sessionID, content)
	if err != nil {
		return "", err
	}

	// Wait for completion (the agent events stream through the pubsub bridge)
	go func() {
		result := <-done
		if result.Error != nil {
			logging.Error("Agent error", "error", result.Error, "session_id", sessionID)
		}
	}()

	return sessionID, nil
}

func (a *WailsApp) CancelAgent(sessionID string) {
	if a.app.CoderAgent != nil {
		a.app.CoderAgent.Cancel(sessionID)
	}
}

// ---------- Models ----------

func (a *WailsApp) ListModels() ([]interface{}, error) {
	cfg := config.Get()
	var result []interface{}
	for id, m := range models.SupportedModels {
		p, ok := cfg.Providers[m.Provider]
		if ok && p.Disabled {
			continue
		}
		// Only show models whose provider has an API key configured
		if !ok || p.APIKey == "" {
			continue
		}
		result = append(result, map[string]interface{}{
			"id":                  string(id),
			"name":                m.Name,
			"provider":            string(m.Provider),
			"contextWindow":       m.ContextWindow,
			"defaultMaxTokens":    m.DefaultMaxTokens,
			"canReason":           m.CanReason,
			"supportsAttachments": m.SupportsAttachments,
		})
	}
	return result, nil
}

func (a *WailsApp) UpdateModel(modelID string) error {
	// Persist model selection to config file so it survives restarts
	if err := config.UpdateAgentModel(config.AgentCoder, models.ModelID(modelID)); err != nil {
		return fmt.Errorf("failed to persist model selection: %w", err)
	}
	// Also update the running agent (if initialized — may be nil in partial mode)
	if a.app.CoderAgent != nil {
		a.app.CoderAgent.Update(config.AgentCoder, models.ModelID(modelID))
	}
	return nil
}

// ---------- Configuration ----------

func (a *WailsApp) GetConfig() (map[string]interface{}, error) {
	cfg := config.Get()
	if cfg == nil {
		return nil, fmt.Errorf("config not loaded")
	}

	providers := make(map[string]interface{})
	for name, p := range cfg.Providers {
		providerModels := []interface{}{}
		for id, m := range models.SupportedModels {
			if m.Provider == name {
				providerModels = append(providerModels, map[string]interface{}{
					"id":       string(id),
					"name":     m.Name,
					"provider": string(m.Provider),
				})
			}
		}
		providers[string(name)] = map[string]interface{}{
			"name":     string(name),
			"hasKey":   p.APIKey != "",
			"disabled": p.Disabled,
			"models":   providerModels,
		}
	}

	agents := make(map[string]interface{})
	for name, ag := range cfg.Agents {
		agents[string(name)] = map[string]interface{}{
			"model":           string(ag.Model),
			"maxTokens":       ag.MaxTokens,
			"reasoningEffort": ag.ReasoningEffort,
		}
	}

	view := map[string]interface{}{
		"providers":   providers,
		"agents":      agents,
		"autoCompact": cfg.AutoCompact,
		"shell": map[string]interface{}{
			"path": cfg.Shell.Path,
			"args": cfg.Shell.Args,
		},
	}

	if ep := os.Getenv("LOCAL_ENDPOINT"); ep != "" {
		view["localEndpoint"] = ep
	}

	return view, nil
}

func (a *WailsApp) SaveProviderAPIKey(providerName string, apiKey string) error {
	cfg := config.Get()
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	provider := models.ModelProvider(providerName)
	if apiKey == "" {
		delete(cfg.Providers, provider)
	} else {
		cfg.Providers[provider] = config.Provider{APIKey: apiKey}
	}
	if err := saveConfig(); err != nil {
		return err
	}
	// Re-apply provider defaults so agent models get assigned for the new provider
	// This also syncs the key to Viper so setProviderDefaults() can find it.
	config.ReapplyProviderDefaults(providerName, apiKey)
	return nil
}

func (a *WailsApp) UpdateAgentConfig(agentName string, modelID string) error {
	return config.UpdateAgentModel(config.AgentName(agentName), models.ModelID(modelID))
}

// ---------- Local Models ----------

func (a *WailsApp) DiscoverLocalModels(endpoint string) ([]interface{}, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("endpoint is required")
	}

	localModels := models.DiscoverFromEndpoint(endpoint)
	result := make([]interface{}, len(localModels))
	for i, m := range localModels {
		result[i] = map[string]interface{}{
			"id":            m.ID,
			"name":          models.FriendlyModelName(m.ID),
			"contextLength": m.ContextLength,
			"state":         m.State,
		}
	}
	return result, nil
}

func (a *WailsApp) SetLocalEndpoint(endpoint string) error {
	os.Setenv("LOCAL_ENDPOINT", endpoint)
	return saveConfig()
}

// ---------- Proxy ----------

func (a *WailsApp) SaveProxyConfig(enabled bool, proxyType string, baseURL string, apiKey string, modelMapJSON string) error {
	cfg := config.Get()
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}

	var modelMap map[string]string
	if modelMapJSON != "" {
		if err := json.Unmarshal([]byte(modelMapJSON), &modelMap); err != nil {
			return fmt.Errorf("invalid model map JSON: %w", err)
		}
	}

	// Store proxy config in the config file
	return updateConfig(func(c map[string]interface{}) {
		proxy := map[string]interface{}{
			"enabled": enabled,
			"type":    proxyType,
			"baseURL": baseURL,
			"apiKey":  apiKey,
		}
		if modelMap != nil {
			proxy["modelMap"] = modelMap
		}
		c["proxy"] = proxy
	})
}

func (a *WailsApp) TestProxyConnection(baseURL string, apiKey string) (map[string]interface{}, error) {
	start := time.Now()

	url := baseURL + "/v1/models"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}, nil
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return map[string]interface{}{"success": false, "error": err.Error()}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return map[string]interface{}{
			"success":   false,
			"error":     fmt.Sprintf("HTTP %d", resp.StatusCode),
			"latencyMs": time.Since(start).Milliseconds(),
		}, nil
	}

	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return map[string]interface{}{
			"success":   false,
			"error":     "failed to decode response",
			"latencyMs": time.Since(start).Milliseconds(),
		}, nil
	}

	return map[string]interface{}{
		"success":    true,
		"latencyMs":  time.Since(start).Milliseconds(),
		"modelCount": len(list.Data),
	}, nil
}

// ---------- Permissions ----------

func (a *WailsApp) GrantPermission(id string) error {
	if req, ok := a.pendingPerms.LoadAndDelete(id); ok {
		a.app.Permissions.Grant(req.(permission.PermissionRequest))
		return nil
	}
	return fmt.Errorf("permission request not found: %s", id)
}

func (a *WailsApp) GrantPermissionForSession(id string) error {
	if req, ok := a.pendingPerms.LoadAndDelete(id); ok {
		a.app.Permissions.GrantPersistant(req.(permission.PermissionRequest))
		return nil
	}
	return fmt.Errorf("permission request not found: %s", id)
}

func (a *WailsApp) DenyPermission(id string) error {
	if req, ok := a.pendingPerms.LoadAndDelete(id); ok {
		a.app.Permissions.Deny(req.(permission.PermissionRequest))
		return nil
	}
	return fmt.Errorf("permission request not found: %s", id)
}

// ---------- System ----------

func (a *WailsApp) IsFirstLaunch() bool {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	marker := filepath.Join(homeDir, ".config", "tianxuan", initMarkerFile)
	_, err = os.Stat(marker)
	return os.IsNotExist(err)
}

func (a *WailsApp) MarkInitialized() {
	homeDir, _ := os.UserHomeDir()
	configDir := filepath.Join(homeDir, ".config", "tianxuan")
	os.MkdirAll(configDir, 0755)
	marker := filepath.Join(configDir, initMarkerFile)
	os.WriteFile(marker, []byte(time.Now().Format(time.RFC3339)), 0644)
}

func (a *WailsApp) GetSystemInfo() (map[string]interface{}, error) {
	cfg := config.Get()
	info := map[string]interface{}{
		"version":   version.Version,
		"platform":  fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
		"goVersion": runtime.Version(),
	}
	if cfg != nil {
		info["workingDir"] = cfg.WorkingDir
	}
	return info, nil
}

func (a *WailsApp) SelectDirectory() (string, error) {
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择项目目录",
	})
}

// ---------- Helpers ----------

// saveConfig writes the current in-memory config to the config file.
func saveConfig() error {
	cfg := config.Get()
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}

	// Find the config file
	configFile := filepath.Join(os.Getenv("HOME"), ".autoagent.json")
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		homeDir, _ := os.UserHomeDir()
		configFile = filepath.Join(homeDir, ".autoagent.json")
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, data, 0644)
}

// updateConfig reads, modifies, and writes the config file.
func updateConfig(update func(map[string]interface{})) error {
	configFile := filepath.Join(os.Getenv("HOME"), ".autoagent.json")
	homeDir, _ := os.UserHomeDir()
	configFile = filepath.Join(homeDir, ".autoagent.json")

	var cfgMap map[string]interface{}
	data, err := os.ReadFile(configFile)
	if err != nil {
		data = []byte("{}")
	}
	json.Unmarshal(data, &cfgMap)
	if cfgMap == nil {
		cfgMap = make(map[string]interface{})
	}

	update(cfgMap)

	updatedData, err := json.MarshalIndent(cfgMap, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, updatedData, 0644)
}

// ---------- Skills ----------

// ListSkills returns all skills found in the project's .autoagent/skills/ directory.
func (a *WailsApp) ListSkills() (any, error) {
	cfg := config.Get()
	if cfg == nil {
		return nil, fmt.Errorf("config not loaded")
	}
	return skill.List(cfg.Data.Directory)
}

// DeleteSkill removes the named skill directory permanently.
func (a *WailsApp) DeleteSkill(name string) error {
	cfg := config.Get()
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	return skill.Delete(cfg.Data.Directory, name)
}

// ImportSkill creates or overwrites a skill with the given name and SKILL.md content.
func (a *WailsApp) ImportSkill(name, content string) error {
	cfg := config.Get()
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	return skill.Import(cfg.Data.Directory, name, content)
}

// ---------- Serialization Helpers ----------
// Go structs use PascalCase without JSON tags, but the TypeScript frontend
// expects snake_case. These helpers convert for Wails IPC compatibility.

func sessionToMap(s session.Session) map[string]interface{} {
	return map[string]interface{}{
		"id":                 s.ID,
		"parent_session_id":  s.ParentSessionID,
		"title":              s.Title,
		"message_count":      s.MessageCount,
		"prompt_tokens":      s.PromptTokens,
		"completion_tokens":  s.CompletionTokens,
		"summary_message_id": s.SummaryMessageID,
		"cost":               s.Cost,
		"created_at":         s.CreatedAt,
		"updated_at":         s.UpdatedAt,
	}
}

func agentEventToMap(event agent.AgentEvent) map[string]interface{} {
	result := map[string]interface{}{
		"type":       string(event.Type),
		"session_id": event.SessionID,
		"progress":   event.Progress,
		"done":       event.Done,
	}
	if event.Error != nil {
		result["error"] = event.Error.Error()
	}
	return result
}
