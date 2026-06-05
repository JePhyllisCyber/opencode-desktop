import type {
  Session,
  Message,
  Model,
  PermissionRequest,
  FileChange,
  FileDiff,
  ChatRequest,
  APIError,
} from './types';

const BASE_URL = '/api';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });

  if (!res.ok) {
    const err: APIError = await res.json().catch(() => ({
      error: 'Unknown',
      message: res.statusText,
    }));
    throw new Error(err.message || err.error);
  }

  return res.json();
}

// ---- Sessions ----

export const api = {
  // Sessions
  listSessions: () => request<Session[]>('/sessions'),

  createSession: (title: string = 'New Session') =>
    request<Session>('/sessions', {
      method: 'POST',
      body: JSON.stringify({ title }),
    }),

  deleteSession: (id: string) =>
    request<{ status: string }>(`/sessions/${id}`, { method: 'DELETE' }),

  // Messages
  listMessages: (sessionId: string, since?: string) => {
    const params = since ? `?since=${since}` : '';
    return request<Message[]>(`/sessions/${sessionId}/messages${params}`);
  },

  // Chat
  sendChat: (sessionId: string, req: ChatRequest) =>
    request<{ status: string; session_id: string }>(`/sessions/${sessionId}/chat`, {
      method: 'POST',
      body: JSON.stringify(req),
    }),

  cancelAgent: (sessionId: string) =>
    request<{ status: string }>(`/sessions/${sessionId}/cancel`, { method: 'POST' }),

  summarizeSession: (sessionId: string) =>
    request<{ status: string }>(`/sessions/${sessionId}/summarize`, { method: 'POST' }),

  // Files
  listFiles: (sessionId: string) =>
    request<FileChange[]>(`/sessions/${sessionId}/files`),

  getFileDiff: (sessionId: string, path: string) =>
    request<FileDiff>(`/sessions/${sessionId}/files/diff?path=${encodeURIComponent(path)}`),

  // Models
  listModels: () => request<Model[]>('/models'),

  updateModel: (modelId: string) =>
    request<Model>('/agents/coder/model', {
      method: 'PUT',
      body: JSON.stringify({ model_id: modelId }),
    }),

  // Permissions
  grantPermission: (id: string) =>
    request<{ status: string }>(`/permissions/${id}/grant`, { method: 'POST' }),

  grantSessionPermission: (id: string) =>
    request<{ status: string }>(`/permissions/${id}/grant-session`, { method: 'POST' }),

  denyPermission: (id: string) =>
    request<{ status: string }>(`/permissions/${id}/deny`, { method: 'POST' }),

  // Config
  getConfig: () => request<Record<string, unknown>>('/config'),

  // Tools
  listTools: () => request<Array<{ name: string; description: string }>>('/tools'),

  // Health
  health: () => request<{ status: string }>('/health'),
};
