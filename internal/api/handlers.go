package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/JePhyllisCyber/AutoAgent/internal/app"
	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/JePhyllisCyber/AutoAgent/internal/diff"
	"github.com/JePhyllisCyber/AutoAgent/internal/history"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/models"
	"github.com/JePhyllisCyber/AutoAgent/internal/message"
	"github.com/JePhyllisCyber/AutoAgent/internal/permission"
)

// Handlers holds all HTTP handler methods
type Handlers struct {
	app  *app.App
	hub  *WebSocketHub
	perm sync.Map // cached PermissionRequest by ID (populated from pubsub)
}

// NewHandlers creates a new Handlers instance
func NewHandlers(app *app.App, hub *WebSocketHub) *Handlers {
	h := &Handlers{app: app, hub: hub}

	// Subscribe to permission events to cache full request objects
	go h.cachePermissionRequests(app)

	return h
}

// cachePermissionRequests listens to permission pubsub and stores full requests
func (h *Handlers) cachePermissionRequests(app *app.App) {
	ctx := context.Background()
	sub := app.Permissions.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-sub:
			if !ok {
				return
			}
			if event.Type == "created" {
				h.perm.Store(event.Payload.ID, event.Payload)
			}
		}
	}
}

// RegisterRoutes registers all API routes on the given mux
func (h *Handlers) RegisterRoutes(mux *http.ServeMux) {
	// Session endpoints
	mux.HandleFunc("GET /api/sessions", h.handleListSessions)
	mux.HandleFunc("POST /api/sessions", h.handleCreateSession)
	mux.HandleFunc("GET /api/sessions/{id}/messages", h.handleListMessages)
	mux.HandleFunc("POST /api/sessions/{id}/chat", h.handleChat)
	mux.HandleFunc("POST /api/sessions/{id}/cancel", h.handleCancel)
	mux.HandleFunc("POST /api/sessions/{id}/summarize", h.handleSummarize)
	mux.HandleFunc("DELETE /api/sessions/{id}", h.handleDeleteSession)

	// File / history endpoints
	mux.HandleFunc("GET /api/sessions/{id}/files", h.handleListFiles)
	mux.HandleFunc("GET /api/sessions/{id}/files/diff", h.handleFileDiff)

	// Model endpoints
	mux.HandleFunc("GET /api/models", h.handleListModels)
	mux.HandleFunc("PUT /api/agents/coder/model", h.handleUpdateModel)

	// Permission endpoints
	mux.HandleFunc("POST /api/permissions/{id}/grant", h.handleGrantPermission)
	mux.HandleFunc("POST /api/permissions/{id}/grant-session", h.handleGrantSessionPermission)
	mux.HandleFunc("POST /api/permissions/{id}/deny", h.handleDenyPermission)

	// Config endpoint
	mux.HandleFunc("GET /api/config", h.handleGetConfig)

	// Tools endpoint
	mux.HandleFunc("GET /api/tools", h.handleListTools)

	// WebSocket endpoint
	mux.HandleFunc("/ws", h.handleWebSocket)
}

// --- Session handlers ---

func (h *Handlers) handleListSessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sessions, err := h.app.Sessions.List(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list sessions", err)
		return
	}
	writeJSON(w, http.StatusOK, ToAPISessions(sessions))
}

func (h *Handlers) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	ctx := r.Context()
	sess, err := h.app.Sessions.Create(ctx, req.Title)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create session", err)
		return
	}
	writeJSON(w, http.StatusCreated, ToAPISession(sess))
}

func (h *Handlers) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing session id", nil)
		return
	}

	ctx := r.Context()
	if err := h.app.Sessions.Delete(ctx, id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete session", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handlers) handleListMessages(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing session id", nil)
		return
	}

	ctx := r.Context()
	messages, err := h.app.Messages.List(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list messages", err)
		return
	}

	// Support ?since=<message_id> for incremental updates
	since := r.URL.Query().Get("since")
	if since != "" {
		messages = filterMessagesSince(messages, since)
	}

	writeJSON(w, http.StatusOK, ToAPIMessages(messages))
}

func (h *Handlers) handleChat(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing session id", nil)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if req.Content == "" {
		writeError(w, http.StatusBadRequest, "content is required", nil)
		return
	}

	// Check if session is busy
	if h.app.CoderAgent.IsSessionBusy(id) {
		writeError(w, http.StatusConflict, "session is currently processing another request", nil)
		return
	}

	// Convert attachments
	attachments := make([]message.Attachment, len(req.Attachments))
	for i, a := range req.Attachments {
		attachments[i] = ToAttachment(a)
	}

	// Start agent run
	ctx := r.Context()
	eventCh, err := h.app.CoderAgent.Run(ctx, id, req.Content, attachments...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start agent", err)
		return
	}

	// Return immediately. Actual streaming happens via WebSocket pubsub bridge.
	// The event channel must be drained to prevent blocking the agent.
	go func() {
		for range eventCh {
			// Events are forwarded to WebSocket via the pubsub bridge in subscriber.go.
			// The agent publishes to its pubsub Broker AND returns events on this channel.
			// We drain the channel here solely to prevent backpressure on the agent.
		}
	}()

	writeJSON(w, http.StatusAccepted, map[string]any{
		"status":     "started",
		"session_id": id,
	})
}

func (h *Handlers) handleCancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing session id", nil)
		return
	}

	h.app.CoderAgent.Cancel(id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

func (h *Handlers) handleSummarize(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing session id", nil)
		return
	}

	ctx := r.Context()
	if err := h.app.CoderAgent.Summarize(ctx, id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to summarize session", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "summarized"})
}

// --- File / History handlers ---

func (h *Handlers) handleListFiles(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing session id", nil)
		return
	}

	ctx := r.Context()
	files, err := h.app.History.ListLatestSessionFiles(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list files", err)
		return
	}

	// Compute diff stats for each file
	result := make([]APIFile, len(files))
	for i, f := range files {
		apiFile := ToAPIFile(f)

		// Get all versions to find initial
		allVersions, err := h.app.History.ListBySession(ctx, id)
		if err == nil {
			for _, v := range allVersions {
				if v.Path == f.Path && v.Version == history.InitialVersion {
					_, additions, removals := diff.GenerateDiff(v.Content, f.Content, f.Path)
					apiFile.Additions = additions
					apiFile.Removals = removals
					break
				}
			}
		}

		result[i] = apiFile
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handlers) handleFileDiff(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	filePath := r.URL.Query().Get("path")
	if id == "" || filePath == "" {
		writeError(w, http.StatusBadRequest, "missing session id or file path", nil)
		return
	}

	ctx := r.Context()

	currentFile, err := h.app.History.GetByPathAndSession(ctx, filePath, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "file not found in session history", err)
		return
	}

	allVersions, err := h.app.History.ListBySession(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list file versions", err)
		return
	}

	var initialContent string
	for _, f := range allVersions {
		if f.Path == filePath && f.Version == history.InitialVersion {
			initialContent = f.Content
			break
		}
	}

	unifiedDiff, additions, removals := diff.GenerateDiff(initialContent, currentFile.Content, filePath)

	writeJSON(w, http.StatusOK, APIFileDiff{
		FilePath:   filePath,
		OldVersion: history.InitialVersion,
		NewVersion: currentFile.Version,
		Diff:       unifiedDiff,
		Additions:  additions,
		Removals:   removals,
	})
}

// --- Model handlers ---

func (h *Handlers) handleListModels(w http.ResponseWriter, r *http.Request) {
	result := make([]APIModel, 0, len(models.SupportedModels))
	for _, m := range models.SupportedModels {
		result = append(result, ToAPIModel(m))
	}
	// Sort by name for deterministic ordering
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	writeJSON(w, http.StatusOK, result)
}

func (h *Handlers) handleUpdateModel(w http.ResponseWriter, r *http.Request) {
	var req UpdateModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	model, err := h.app.CoderAgent.Update(config.AgentCoder, req.ModelID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to update model", err)
		return
	}
	writeJSON(w, http.StatusOK, ToAPIModel(model))
}

// --- Permission handlers ---

func (h *Handlers) handleGrantPermission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	perm := h.lookupPermission(id)
	if perm == nil {
		writeError(w, http.StatusNotFound, "permission request not found or expired", nil)
		return
	}
	h.app.Permissions.Grant(*perm)
	h.perm.Delete(id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "granted"})
}

func (h *Handlers) handleGrantSessionPermission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	perm := h.lookupPermission(id)
	if perm == nil {
		writeError(w, http.StatusNotFound, "permission request not found or expired", nil)
		return
	}
	h.app.Permissions.GrantPersistant(*perm)
	h.perm.Delete(id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "granted_for_session"})
}

func (h *Handlers) handleDenyPermission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	perm := h.lookupPermission(id)
	if perm == nil {
		writeError(w, http.StatusNotFound, "permission request not found or expired", nil)
		return
	}
	h.app.Permissions.Deny(*perm)
	h.perm.Delete(id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "denied"})
}

// lookupPermission retrieves a cached PermissionRequest by ID
func (h *Handlers) lookupPermission(id string) *permission.PermissionRequest {
	val, ok := h.perm.Load(id)
	if !ok {
		return nil
	}
	p := val.(permission.PermissionRequest)
	return &p
}

// --- Config handler ---

func (h *Handlers) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	cfg := config.Get()
	if cfg == nil {
		writeError(w, http.StatusInternalServerError, "config not loaded", nil)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

// --- Tools handler ---

func (h *Handlers) handleListTools(w http.ResponseWriter, r *http.Request) {
	tools := []map[string]string{
		{"name": "bash", "description": "Execute shell commands"},
		{"name": "edit", "description": "Find and replace text in files"},
		{"name": "write", "description": "Write content to files"},
		{"name": "patch", "description": "Apply multi-file patches"},
		{"name": "view", "description": "View file contents"},
		{"name": "glob", "description": "Find files by pattern"},
		{"name": "grep", "description": "Search file contents"},
		{"name": "ls", "description": "List directory contents"},
		{"name": "fetch", "description": "Fetch URL content"},
		{"name": "sourcegraph", "description": "Search Sourcegraph"},
		{"name": "diagnostics", "description": "Get LSP diagnostics"},
		{"name": "agent", "description": "Spawn sub-agent for search tasks"},
	}
	writeJSON(w, http.StatusOK, tools)
}

// --- WebSocket handler ---

func (h *Handlers) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	ServeWS(h.hub, w, r)
}

// --- Helper functions ---

func filterMessagesSince(messages []message.Message, sinceID string) []message.Message {
	for i, m := range messages {
		if m.ID == sinceID {
			if i+1 < len(messages) {
				return messages[i+1:]
			}
			return []message.Message{}
		}
	}
	return messages
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("Failed to encode JSON response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	apiErr := APIError{Error: http.StatusText(status), Message: msg}
	if err != nil {
		apiErr.Message = fmt.Sprintf("%s: %v", msg, err)
	}
	json.NewEncoder(w).Encode(apiErr)
}

// Ensure time import is used (for future audit log timestamps)
var _ = time.Second
