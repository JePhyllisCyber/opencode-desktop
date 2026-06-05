package api

import (
	"github.com/JePhyllisCyber/AutoAgent/internal/history"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/agent"
	"github.com/JePhyllisCyber/AutoAgent/internal/llm/models"
	"github.com/JePhyllisCyber/AutoAgent/internal/message"
	"github.com/JePhyllisCyber/AutoAgent/internal/permission"
	"github.com/JePhyllisCyber/AutoAgent/internal/session"
)

// --- Request types ---

// CreateSessionRequest is the body for POST /api/sessions
type CreateSessionRequest struct {
	Title string `json:"title"`
}

// ChatRequest is the body for POST /api/sessions/:id/chat
type ChatRequest struct {
	Content     string              `json:"content"`
	Attachments []AttachmentRequest `json:"attachments,omitempty"`
}

// AttachmentRequest mirrors message.Attachment for JSON transport
type AttachmentRequest struct {
	FilePath string `json:"file_path"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	Content  []byte `json:"content"`
}

// UpdateModelRequest is the body for PUT /api/agents/coder/model
type UpdateModelRequest struct {
	ModelID models.ModelID `json:"model_id"`
}

// PermissionResponse is the body for POST /api/permissions/:id/{grant,deny}
type PermissionResponse struct {
	Action string `json:"action"` // "grant", "grant_session", "deny"
}

// --- Response types ---

// APISession is the JSON representation of session.Session
type APISession struct {
	ID               string  `json:"id"`
	ParentSessionID  string  `json:"parent_session_id,omitempty"`
	Title            string  `json:"title"`
	MessageCount     int64   `json:"message_count"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	SummaryMessageID string  `json:"summary_message_id,omitempty"`
	Cost             float64 `json:"cost"`
	CreatedAt        int64   `json:"created_at"`
	UpdatedAt        int64   `json:"updated_at"`
}

// APIMessage is the JSON representation of message.Message
type APIMessage struct {
	ID        string           `json:"id"`
	Role      string           `json:"role"`
	SessionID string           `json:"session_id"`
	Parts     []APIContentPart `json:"parts"`
	Model     string           `json:"model,omitempty"`
	CreatedAt int64            `json:"created_at"`
	UpdatedAt int64            `json:"updated_at"`
}

// APIContentPart is the discriminated JSON representation of message.ContentPart
type APIContentPart struct {
	Type string `json:"type"` // "text", "reasoning", "image_url", "binary", "tool_call", "tool_result", "finish"
	Data any    `json:"data"`
}

// APIModel represents a model available for use
type APIModel struct {
	ID                  string  `json:"id"`
	Name                string  `json:"name"`
	Provider            string  `json:"provider"`
	ContextWindow       int64   `json:"context_window"`
	DefaultMaxTokens    int64   `json:"default_max_tokens"`
	CanReason           bool    `json:"can_reason"`
	SupportsAttachments bool    `json:"supports_attachments"`
	CostPer1MIn         float64 `json:"cost_per_1m_in"`
	CostPer1MOut        float64 `json:"cost_per_1m_out"`
}

// APIPermissionRequest is the JSON representation of permission.PermissionRequest
type APIPermissionRequest struct {
	ID          string `json:"id"`
	SessionID   string `json:"session_id"`
	ToolName    string `json:"tool_name"`
	Description string `json:"description"`
	Action      string `json:"action"`
	Path        string `json:"path"`
	Params      any    `json:"params,omitempty"`
}

// APIFile represents a tracked file from history.Service
type APIFile struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Path      string `json:"path"`
	Version   string `json:"version"`
	Additions int    `json:"additions,omitempty"`
	Removals  int    `json:"removals,omitempty"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// APIFileDiff represents a diff between two file versions
type APIFileDiff struct {
	FilePath  string `json:"file_path"`
	OldVersion string `json:"old_version"`
	NewVersion string `json:"new_version"`
	Diff       string `json:"diff"`
	Additions  int    `json:"additions"`
	Removals   int    `json:"removals"`
}

// --- WebSocket event types ---

// WSEvent is the envelope for all WebSocket messages
type WSEvent struct {
	Type      string `json:"type"`       // "event" | "response"
	Channel   string `json:"channel"`    // "sessions" | "messages" | "agent" | "permissions" | "history"
	Action    string `json:"action"`     // "created" | "updated" | "deleted" | "stream_delta" | ...
	Payload   any    `json:"payload"`    // The event data
	RequestID string `json:"request_id,omitempty"` // For request/response correlation
}

// APIError is a standard error response
type APIError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// --- Converter functions ---

func ToAPISession(s session.Session) APISession {
	return APISession{
		ID:               s.ID,
		ParentSessionID:  s.ParentSessionID,
		Title:            s.Title,
		MessageCount:     s.MessageCount,
		PromptTokens:     s.PromptTokens,
		CompletionTokens: s.CompletionTokens,
		SummaryMessageID: s.SummaryMessageID,
		Cost:             s.Cost,
		CreatedAt:        s.CreatedAt,
		UpdatedAt:        s.UpdatedAt,
	}
}

func ToAPISessions(sessions []session.Session) []APISession {
	result := make([]APISession, len(sessions))
	for i, s := range sessions {
		result[i] = ToAPISession(s)
	}
	return result
}

func ToAPIMessage(m message.Message) APIMessage {
	return APIMessage{
		ID:        m.ID,
		Role:      string(m.Role),
		SessionID: m.SessionID,
		Parts:     ToAPIContentParts(m.Parts),
		Model:     string(m.Model),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func ToAPIMessages(messages []message.Message) []APIMessage {
	result := make([]APIMessage, len(messages))
	for i, m := range messages {
		result[i] = ToAPIMessage(m)
	}
	return result
}

func ToAPIContentParts(parts []message.ContentPart) []APIContentPart {
	result := make([]APIContentPart, len(parts))
	for i, part := range parts {
		switch p := part.(type) {
		case message.TextContent:
			result[i] = APIContentPart{Type: "text", Data: p}
		case message.ReasoningContent:
			result[i] = APIContentPart{Type: "reasoning", Data: p}
		case message.ImageURLContent:
			result[i] = APIContentPart{Type: "image_url", Data: p}
		case message.BinaryContent:
			result[i] = APIContentPart{Type: "binary", Data: map[string]any{
				"path":      p.Path,
				"mime_type": p.MIMEType,
			}}
		case message.ToolCall:
			result[i] = APIContentPart{Type: "tool_call", Data: p}
		case message.ToolResult:
			result[i] = APIContentPart{Type: "tool_result", Data: p}
		case message.Finish:
			result[i] = APIContentPart{Type: "finish", Data: p}
		default:
			result[i] = APIContentPart{Type: "unknown", Data: nil}
		}
	}
	return result
}

func ToAPIPermissionRequest(p permission.PermissionRequest) APIPermissionRequest {
	return APIPermissionRequest{
		ID:          p.ID,
		SessionID:   p.SessionID,
		ToolName:    p.ToolName,
		Description: p.Description,
		Action:      p.Action,
		Path:        p.Path,
		Params:      p.Params,
	}
}

func ToAPIFile(f history.File) APIFile {
	return APIFile{
		ID:        f.ID,
		SessionID: f.SessionID,
		Path:      f.Path,
		Version:   f.Version,
		CreatedAt: f.CreatedAt,
		UpdatedAt: f.UpdatedAt,
	}
}

func ToAPIFiles(files []history.File) []APIFile {
	result := make([]APIFile, len(files))
	for i, f := range files {
		result[i] = ToAPIFile(f)
	}
	return result
}

func ToAPIModel(m models.Model) APIModel {
	return APIModel{
		ID:                  string(m.ID),
		Name:                m.Name,
		Provider:            string(m.Provider),
		ContextWindow:       m.ContextWindow,
		DefaultMaxTokens:    m.DefaultMaxTokens,
		CanReason:           m.CanReason,
		SupportsAttachments: m.SupportsAttachments,
		CostPer1MIn:         m.CostPer1MIn,
		CostPer1MOut:        m.CostPer1MOut,
	}
}

func ToAttachment(req AttachmentRequest) message.Attachment {
	return message.Attachment{
		FilePath: req.FilePath,
		FileName: req.FileName,
		MimeType: req.MimeType,
		Content:  req.Content,
	}
}

// agentEventToAPIEvent converts an agent.AgentEvent to a WebSocket-friendly map
func agentEventToAPIPayload(e agent.AgentEvent) map[string]any {
	payload := map[string]any{
		"type":       string(e.Type),
		"session_id": e.SessionID,
		"done":       e.Done,
		"progress":   e.Progress,
	}
	if e.Error != nil {
		payload["error"] = e.Error.Error()
	}
	if e.Message.ID != "" {
		payload["message"] = ToAPIMessage(e.Message)
	}
	return payload
}
