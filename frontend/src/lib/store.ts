import { create } from 'zustand';
import type { Session, Message, Model, PermissionRequest, FileChange, AgentPhase, AgentPhaseType, Skill } from './types';
import * as wails from '../../wailsjs/go/main/WailsApp';

// ---- Session Store ----

interface SessionStore {
  sessions: Session[];
  activeSessionId: string | null;
  loading: boolean;
  error: string | null;
  isCreatingNew: boolean;

  load: () => Promise<void>;
  create: (title?: string) => Promise<string>;
  select: (id: string) => void;
  refreshSession: (id: string) => Promise<void>;
  remove: (id: string) => Promise<void>;
  rename: (id: string, title: string) => Promise<void>;
  upsertSession: (session: Session) => void;
  removeSession: (id: string) => void;
}

export const useSessionStore = create<SessionStore>((set, get) => ({
  sessions: [],
  activeSessionId: null,
  loading: false,
  error: null,
  isCreatingNew: false,

  load: async () => {
    set({ loading: true, error: null });
    try {
      const sessions = await wails.ListSessions() as Session[];
      set({ sessions: sessions || [], loading: false });
    } catch (err) {
      set({ error: String(err), loading: false });
    }
  },

  create: async (title?: string) => {
    try {
      const session = await wails.CreateSession(title || 'New Session') as any;
      const newSession: Session = {
        id: session.id,
        title: session.title || 'New Session',
        message_count: session.message_count || 0,
        prompt_tokens: session.prompt_tokens || 0,
        completion_tokens: session.completion_tokens || 0,
        cost: session.cost || 0,
        created_at: session.created_at || 0,
        updated_at: session.updated_at || 0,
      };
      set((s) => ({
        sessions: [newSession, ...s.sessions],
        activeSessionId: newSession.id,
        isCreatingNew: true,
      }));
      return newSession.id;
    } catch (err) {
      console.error('Failed to create session:', err);
      set({ isCreatingNew: false });
      return '';
    }
  },

  select: (id) => {
    set({ activeSessionId: id, isCreatingNew: false });
  },

  refreshSession: async (_id: string) => {
    // Re-fetch all sessions to get latest token/cost data.
    try {
      const sessions = await wails.ListSessions() as Session[]
      set((s) => ({ sessions: sessions || s.sessions }))
    } catch {
      // Fail silently — stale data is acceptable over a broken UX
    }
  },

  remove: async (id) => {
    await wails.DeleteSession(id);
    set((s) => ({
      sessions: s.sessions.filter((sess) => sess.id !== id),
      activeSessionId: s.activeSessionId === id ? null : s.activeSessionId,
    }));
  },

  rename: async (id, title) => {
    await wails.RenameSession(id, title);
    set((s) => ({
      sessions: s.sessions.map((sess) => sess.id === id ? { ...sess, title } : sess),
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

  load: (sessionId: string) => Promise<void>;
  upsertMessage: (message: Message) => void;
  clear: (sessionId: string) => void;
}

export const useMessageStore = create<MessageStore>((set) => ({
  messages: {},
  loading: false,

  load: async (sessionId: string) => {
    set({ loading: true });
    try {
      const messages = await wails.GetSessionMessages(sessionId) as Message[];
      set((s) => ({
        messages: { ...s.messages, [sessionId]: messages || [] },
        loading: false,
      }));
    } catch (err) {
      set({ loading: false });
    }
  },

  upsertMessage: (message) => {
    const sessionId = message.session_id;
    set((s) => {
      const sessionMessages = s.messages[sessionId] || [];
      const exists = sessionMessages.find((m) => m.id === message.id);
      let updated: Message[];
      if (exists) {
        updated = sessionMessages.map((m) => (m.id === message.id ? message : m));
      } else {
        updated = [...sessionMessages, message];
      }
      return { messages: { ...s.messages, [sessionId]: updated } };
    });
  },

  clear: (sessionId: string) => {
    set((s) => {
      const msgs = { ...s.messages };
      delete msgs[sessionId];
      return { messages: msgs };
    });
  },
}));

// ---- Agent Store ----

interface AgentStore {
  busySessions: Set<string>;
  currentModel: Model | null;
  availableModels: Model[];
  error: string | null;
  agentPhases: Record<string, AgentPhase>;
  messageQueue: Record<string, string[]>;

  setBusy: (sessionId: string, busy: boolean) => void;
  loadModels: () => Promise<void>;
  updateModel: (modelId: string) => Promise<void>;
  updateAgentState: (sessionId: string, event: { type: string; progress?: string; error?: string; done: boolean }) => void;
  setExplicitPhase: (sessionId: string, phase: AgentPhaseType) => void;
  setActiveTools: (sessionId: string, tools: string[]) => void;
  resetAgentPhase: (sessionId: string) => void;
  enqueueMessage: (sessionId: string, content: string) => void;
  dequeueMessage: (sessionId: string) => string | undefined;
  migrateQueue: (fromKey: string, toKey: string) => void;
}

export const useAgentStore = create<AgentStore>((set, get) => ({
  busySessions: new Set(),
  currentModel: null,
  availableModels: [],
  error: null,
  agentPhases: {},
  messageQueue: {},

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
      const models = await wails.ListModels() as Model[];
      set({ availableModels: models || [], error: null });
      if (!get().currentModel && models && models.length > 0) {
        set({ currentModel: models[0] });
      }
    } catch (err) {
      set({ error: String(err) });
    }
  },

  updateModel: async (modelId: string) => {
    try {
      await wails.UpdateModel(modelId);
      const models = get().availableModels;
      const model = models.find((m) => m.id === modelId);
      if (model) set({ currentModel: model, error: null });
    } catch (err) {
      set({ error: String(err) });
    }
  },

  updateAgentState: (sessionId, event) => {
    if (!sessionId) return;
    set((s) => {
      const current = s.agentPhases[sessionId];
      let phase: AgentPhaseType = 'generating';
      if (event.done) {
        phase = event.error ? 'error' : 'complete';
      } else if (event.type === 'summarize') {
        phase = 'summarizing';
      } else if (event.type === 'error') {
        phase = 'error';
      }
      return {
        agentPhases: {
          ...s.agentPhases,
          [sessionId]: {
            type: phase,
            progress: event.progress,
            activeTools: current?.activeTools || [],
            error: event.error,
            startedAt: current?.startedAt || Date.now(),
          },
        },
      };
    });
  },

  setExplicitPhase: (sessionId, phase) => {
    if (!sessionId) return;
    set((s) => {
      const current = s.agentPhases[sessionId] || { activeTools: [], startedAt: Date.now() };
      return {
        agentPhases: {
          ...s.agentPhases,
          [sessionId]: { ...current, type: phase, startedAt: current.startedAt || Date.now() },
        },
      };
    });
  },

  setActiveTools: (sessionId, tools) => {
    if (!sessionId) return;
    set((s) => {
      const current = s.agentPhases[sessionId] || { activeTools: [], startedAt: Date.now() };
      return {
        agentPhases: {
          ...s.agentPhases,
          [sessionId]: { ...current, activeTools: tools, type: 'tool_execution' },
        },
      };
    });
  },

  resetAgentPhase: (sessionId) => {
    if (!sessionId) return;
    set((s) => {
      const phases = { ...s.agentPhases };
      delete phases[sessionId];
      return { agentPhases: phases };
    });
  },

  enqueueMessage: (sessionId, content) => {
    set((s) => {
      const q = s.messageQueue[sessionId] || [];
      return { messageQueue: { ...s.messageQueue, [sessionId]: [...q, content] } };
    });
  },

  dequeueMessage: (sessionId) => {
    const q = get().messageQueue[sessionId] || [];
    if (q.length === 0) return undefined;
    const [next, ...rest] = q;
    set((s) => ({ messageQueue: { ...s.messageQueue, [sessionId]: rest } }));
    return next;
  },

  migrateQueue: (fromKey, toKey) => {
    if (!fromKey || fromKey === toKey) return;
    set((s) => {
      const src = s.messageQueue[fromKey];
      if (!src || src.length === 0) return s;
      // Preserve order: pending messages were queued before any that may have
      // been added directly under the real session id.
      const dest = s.messageQueue[toKey] || [];
      const next = { ...s.messageQueue, [toKey]: [...src, ...dest] };
      delete next[fromKey];
      return { messageQueue: next };
    });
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
  removePending: (id: string) => void;
}

export const usePermissionStore = create<PermissionStore>((set) => ({
  pending: [],
  history: [],

  addPending: (req) => {
    set((s) => ({ pending: [...s.pending, req] }));
  },

  removePending: (id) => {
    set((s) => ({
      pending: s.pending.filter((p) => p.id !== id),
    }));
  },

  grant: async (id) => {
    await wails.GrantPermission(id);
    set((s) => {
      const resolved = s.pending.find((p) => p.id === id);
      return {
        pending: s.pending.filter((p) => p.id !== id),
        history: resolved ? [...s.history, resolved] : s.history,
      };
    });
  },

  grantForSession: async (id) => {
    await wails.GrantPermissionForSession(id);
    set((s) => {
      const resolved = s.pending.find((p) => p.id === id);
      return {
        pending: s.pending.filter((p) => p.id !== id),
        history: resolved ? [...s.history, resolved] : s.history,
      };
    });
  },

  deny: async (id) => {
    await wails.DenyPermission(id);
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

// ---- Settings Store ----

type ConfigChangeCallback = () => void;

interface SettingsStore {
  showSettings: boolean;
  onConfigChanged: ConfigChangeCallback | null;
  openSettings: () => void;
  closeSettings: () => void;
  registerConfigChangeCallback: (cb: ConfigChangeCallback) => void;
  notifyConfigChanged: () => void;
}

export const useSettingsStore = create<SettingsStore>((set, get) => ({
  showSettings: false,
  onConfigChanged: null,
  openSettings: () => set({ showSettings: true }),
  closeSettings: () => set({ showSettings: false }),
  registerConfigChangeCallback: (cb: ConfigChangeCallback) => {
    set({ onConfigChanged: cb });
  },
  notifyConfigChanged: () => {
    const cb = get().onConfigChanged;
    if (cb) cb();
  },
}));

// ---- Skill Store ----

interface SkillStore {
  skills: Skill[]
  loading: boolean
  error: string | null
  fetchSkills: () => Promise<void>
  deleteSkill: (name: string) => Promise<void>
  importSkill: (name: string, content: string) => Promise<void>
}

export const useSkillStore = create<SkillStore>((set, get) => ({
  skills: [],
  loading: false,
  error: null,

  fetchSkills: async () => {
    set({ loading: true, error: null })
    try {
      const skills = await wails.ListSkills() as Skill[]
      set({ skills: skills || [], loading: false })
    } catch (err) {
      set({ error: String(err), loading: false })
    }
  },

  deleteSkill: async (name: string) => {
    try {
      await wails.DeleteSkill(name)
      set((s) => ({ skills: s.skills.filter((sk) => sk.name !== name) }))
    } catch (err) {
      set({ error: String(err) })
      await get().fetchSkills()
    }
  },

  importSkill: async (name: string, content: string) => {
    await wails.ImportSkill(name, content)
    await get().fetchSkills()
  },
}))
