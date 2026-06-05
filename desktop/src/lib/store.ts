import { create } from 'zustand';
import type { Session, Message, Model, PermissionRequest, FileChange } from './types';
import { api } from './api';
import { wsClient } from './ws';

// ---- Session Store ----

interface SessionStore {
  sessions: Session[];
  activeSessionId: string | null;
  loading: boolean;
  error: string | null;

  load: () => Promise<void>;
  create: () => Promise<Session>;
  select: (id: string) => void;
  remove: (id: string) => Promise<void>;
  upsertSession: (session: Session) => void;
  removeSession: (id: string) => void;
}

export const useSessionStore = create<SessionStore>((set, get) => ({
  sessions: [],
  activeSessionId: null,
  loading: false,
  error: null,

  load: async () => {
    set({ loading: true, error: null });
    try {
      const sessions = await api.listSessions();
      set({ sessions, loading: false });
    } catch (err) {
      set({ error: String(err), loading: false });
    }
  },

  create: async () => {
    const session = await api.createSession();
    set((s) => ({ sessions: [session, ...s.sessions], activeSessionId: session.id }));
    wsClient.subscribe(session.id);
    return session;
  },

  select: (id) => {
    const prev = get().activeSessionId;
    if (prev && prev !== id) {
      wsClient.unsubscribe(prev);
    }
    set({ activeSessionId: id });
    wsClient.subscribe(id);
  },

  remove: async (id) => {
    await api.deleteSession(id);
    wsClient.unsubscribe(id);
    set((s) => ({
      sessions: s.sessions.filter((sess) => sess.id !== id),
      activeSessionId: s.activeSessionId === id ? null : s.activeSessionId,
    }));
  },

  upsertSession: (session) => {
    set((s) => {
      const exists = s.sessions.find((sess) => sess.id === session.id);
      if (exists) {
        return {
          sessions: s.sessions.map((sess) => (sess.id === session.id ? session : sess)),
        };
      }
      return { sessions: [session, ...s.sessions] };
    });
  },

  removeSession: (id) => {
    set((s) => ({
      sessions: s.sessions.filter((sess) => sess.id !== id),
      activeSessionId: s.activeSessionId === id ? null : s.activeSessionId,
    }));
  },
}));

// ---- Message Store ----

interface MessageStore {
  messages: Record<string, Message[]>;
  loading: boolean;
  lastUpdated: Record<string, number>; // sessionId → timestamp for scroll tracking

  load: (sessionId: string) => Promise<void>;
  upsertMessage: (message: Message) => void;
  clear: (sessionId: string) => void;
}

export const useMessageStore = create<MessageStore>((set) => ({
  messages: {},
  loading: false,
  lastUpdated: {},

  load: async (sessionId: string) => {
    set({ loading: true });
    try {
      const messages = await api.listMessages(sessionId);
      set((s) => ({
        messages: { ...s.messages, [sessionId]: messages },
        loading: false,
        lastUpdated: { ...s.lastUpdated, [sessionId]: Date.now() },
      }));
    } catch (err) {
      set({ loading: false });
    }
  },

  upsertMessage: (message) => {
    set((s) => {
      const sessionMessages = s.messages[message.session_id] || [];
      const exists = sessionMessages.find((m) => m.id === message.id);
      let updated: Message[];
      if (exists) {
        updated = sessionMessages.map((m) => (m.id === message.id ? message : m));
      } else {
        updated = [...sessionMessages, message];
      }
      return {
        messages: { ...s.messages, [message.session_id]: updated },
        lastUpdated: { ...s.lastUpdated, [message.session_id]: Date.now() },
      };
    });
  },

  clear: (sessionId: string) => {
    set((s) => {
      const msgs = { ...s.messages };
      delete msgs[sessionId];
      const ts = { ...s.lastUpdated };
      delete ts[sessionId];
      return { messages: msgs, lastUpdated: ts };
    });
  },
}));

// ---- Agent Store ----

interface AgentStore {
  busySessions: Set<string>;
  currentModel: Model | null;
  availableModels: Model[];
  error: string | null;

  setBusy: (sessionId: string, busy: boolean) => void;
  loadModels: () => Promise<void>;
  updateModel: (modelId: string) => Promise<void>;
}

export const useAgentStore = create<AgentStore>((set, get) => ({
  busySessions: new Set(),
  currentModel: null,
  availableModels: [],
  error: null,

  setBusy: (sessionId, busy) => {
    set((s) => {
      const next = new Set(s.busySessions);
      if (busy) next.add(sessionId);
      else next.delete(sessionId);
      return { busySessions: next };
    });
  },

  loadModels: async () => {
    try {
      const models = await api.listModels();
      set({ availableModels: models, error: null });
      // Default to first model if no current model set
      if (!get().currentModel && models.length > 0) {
        set({ currentModel: models[0] });
      }
    } catch (err) {
      set({ error: String(err) });
    }
  },

  updateModel: async (modelId: string) => {
    try {
      const model = await api.updateModel(modelId);
      set({ currentModel: model, error: null });
    } catch (err) {
      set({ error: String(err) });
    }
  },
}));

// ---- Permission Store ----

interface PermissionStore {
  pending: PermissionRequest[];
  history: PermissionRequest[];

  addPending: (req: PermissionRequest) => void;
  grant: (id: string) => Promise<void>;
  grantForSession: (id: string) => Promise<void>;
  deny: (id: string) => Promise<void>;
}

export const usePermissionStore = create<PermissionStore>((set) => ({
  pending: [],
  history: [],

  addPending: (req) => {
    set((s) => ({ pending: [...s.pending, req] }));
  },

  grant: async (id) => {
    await api.grantPermission(id);
    set((s) => {
      const resolved = s.pending.find((p) => p.id === id);
      return {
        pending: s.pending.filter((p) => p.id !== id),
        history: resolved ? [...s.history, resolved] : s.history,
      };
    });
  },

  grantForSession: async (id) => {
    await api.grantSessionPermission(id);
    set((s) => {
      const resolved = s.pending.find((p) => p.id === id);
      return {
        pending: s.pending.filter((p) => p.id !== id),
        history: resolved ? [...s.history, resolved] : s.history,
      };
    });
  },

  deny: async (id) => {
    await api.denyPermission(id);
    set((s) => {
      const resolved = s.pending.find((p) => p.id === id);
      return {
        pending: s.pending.filter((p) => p.id !== id),
        history: resolved ? [...s.history, resolved] : s.history,
      };
    });
  },
}));

// ---- File Store ----

interface FileStore {
  changedFiles: Record<string, FileChange[]>;

  setFiles: (sessionId: string, files: FileChange[]) => void;
  upsertFile: (file: FileChange) => void;
}

export const useFileStore = create<FileStore>((set) => ({
  changedFiles: {},

  setFiles: (sessionId, files) => {
    set((s) => ({ changedFiles: { ...s.changedFiles, [sessionId]: files } }));
  },

  upsertFile: (file) => {
    set((s) => {
      const files = s.changedFiles[file.session_id] || [];
      const exists = files.find((f) => f.id === file.id);
      if (exists) {
        return {
          changedFiles: {
            ...s.changedFiles,
            [file.session_id]: files.map((f) => (f.id === file.id ? file : f)),
          },
        };
      }
      return {
        changedFiles: {
          ...s.changedFiles,
          [file.session_id]: [...files, file],
        },
      };
    });
  },
}));
