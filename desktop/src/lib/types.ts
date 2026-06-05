// ---- API types mirroring Go backend ----

export interface Session {
  id: string;
  parent_session_id?: string;
  title: string;
  message_count: number;
  prompt_tokens: number;
  completion_tokens: number;
  summary_message_id?: string;
  cost: number;
  created_at: number;
  updated_at: number;
}

export interface Message {
  id: string;
  role: 'user' | 'assistant' | 'system' | 'tool';
  session_id: string;
  parts: ContentPart[];
  model?: string;
  created_at: number;
  updated_at: number;
}

export type ContentPart =
  | { type: 'text'; data: { text: string } }
  | { type: 'reasoning'; data: { thinking: string } }
  | { type: 'image_url'; data: { url: string; detail?: string } }
  | { type: 'binary'; data: { path: string; mime_type: string } }
  | { type: 'tool_call'; data: ToolCallData }
  | { type: 'tool_result'; data: ToolResultData }
  | { type: 'finish'; data: { reason: string; time: number } };

export interface ToolCallData {
  id: string;
  name: string;
  input: string;
  type: string;
  finished: boolean;
}

export interface ToolResultData {
  tool_call_id: string;
  name: string;
  content: string;
  metadata: string;
  is_error: boolean;
}

export interface Model {
  id: string;
  name: string;
  provider: string;
  context_window: number;
  default_max_tokens: number;
  can_reason: boolean;
  supports_attachments: boolean;
  cost_per_1m_in: number;
  cost_per_1m_out: number;
}

export interface PermissionRequest {
  id: string;
  session_id: string;
  tool_name: string;
  description: string;
  action: string;
  path: string;
  params?: unknown;
}

export interface FileChange {
  id: string;
  session_id: string;
  path: string;
  version: string;
  additions?: number;
  removals?: number;
  created_at: number;
  updated_at: number;
}

export interface FileDiff {
  file_path: string;
  old_version: string;
  new_version: string;
  diff: string;
  additions: number;
  removals: number;
}

// ---- WebSocket event types ----

export interface WSEvent<T = unknown> {
  type: 'event' | 'response';
  channel: 'system' | 'sessions' | 'messages' | 'agent' | 'permissions' | 'history';
  action: string;
  payload: T;
  request_id?: string;
}

// ---- Chat request ----

export interface ChatRequest {
  content: string;
  attachments?: Array<{
    file_path: string;
    file_name: string;
    mime_type: string;
    content?: string;
  }>;
}

// ---- API error ----

export interface APIError {
  error: string;
  message: string;
}
