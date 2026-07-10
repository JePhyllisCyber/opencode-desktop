import { useState, useRef, useEffect } from 'react';
import { useMessageStore, useSessionStore, useAgentStore, useSettingsStore } from '../../lib/store';
import { ChatInput } from './ChatInput';
import { MessageBubble } from './MessageBubble';
import { AgentStatusBar } from './AgentStatusBar';
import { ChevronDown, Settings } from 'lucide-react';
import * as wails from '../../../wailsjs/go/main/WailsApp';

interface ChatPanelProps {
  sessionId: string | null;
}

export function ChatPanel({ sessionId }: ChatPanelProps) {
  const { messages } = useMessageStore();
  const { select: selectSession } = useSessionStore();
  const { currentModel, availableModels, busySessions, updateModel, enqueueMessage, dequeueMessage, migrateQueue, messageQueue } = useAgentStore();
  const { openSettings } = useSettingsStore();
  const isBusy = sessionId ? busySessions.has(sessionId) : false;
  const [error, setError] = useState<string | null>(null);
  const [showModelPicker, setShowModelPicker] = useState(false);
  const [sending, setSending] = useState(false);
  const pickerRef = useRef<HTMLDivElement>(null);
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const scrollContainerRef = useRef<HTMLDivElement>(null);
  const queuedCount = sessionId ? (messageQueue[sessionId]?.length || 0) : 0;

  const sessionMessages = sessionId ? (messages[sessionId] || []) : [];

  // Auto-scroll to bottom when messages change (new messages or streaming updates)
  useEffect(() => {
    const container = scrollContainerRef.current;
    if (!container) return;
    // Only auto-scroll if user is near the bottom (within 150px)
    const isNearBottom = container.scrollHeight - container.scrollTop - container.clientHeight < 150;
    if (isNearBottom) {
      messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }
  }, [sessionMessages]);

  // Close picker on outside click
  useEffect(() => {
    function handleClick(e: MouseEvent) {
      if (pickerRef.current && !pickerRef.current.contains(e.target as Node)) {
        setShowModelPicker(false);
      }
    }
    if (showModelPicker) document.addEventListener('mousedown', handleClick);
    return () => document.removeEventListener('mousedown', handleClick);
  }, [showModelPicker]);

  // Process queue when the agent is idle. Include queuedCount/sending in deps
  // so a message enqueued while idle (before any busy transition) still drains,
  // and guard on `sending` to avoid a double-send during an in-flight request.
  useEffect(() => {
    if (!sessionId || isBusy || sending) return;
    const next = dequeueMessage(sessionId);
    if (next) {
      sendToAgent(sessionId, next);
    }
  }, [isBusy, sessionId, queuedCount, sending]);

  async function sendToAgent(sid: string, content: string) {
    setSending(true);
    setError(null);
    try {
      const realSessionId = await wails.SendMessage(sid, content) as string;
      if (realSessionId && realSessionId !== sid) {
        // When the first message of a brand-new session resolves, messages the
        // user queued while the session was still being created live under the
        // synthetic 'pending' key. Re-key them onto the real session id, or
        // they would never be drained (the queue processor only looks up the
        // real id) and be silently lost.
        migrateQueue(sid || 'pending', realSessionId);
        selectSession(realSessionId);
      }
    } catch (err) {
      setError(String(err));
    } finally {
      setSending(false);
    }
  }

  async function handleSend(content: string) {
    if (sending) {
      if (isBusy && sessionId) {
        enqueueMessage(sessionId, content);
      } else {
        enqueueMessage(sessionId || 'pending', content);
      }
      return;
    }
    if (isBusy && sessionId) {
      enqueueMessage(sessionId, content);
      return;
    }
    setSending(true);
    setError(null);
    try {
      const realSessionId = await wails.SendMessage(sessionId || '', content) as string;
      if (realSessionId && realSessionId !== sessionId) {
        // Re-key any messages queued under the 'pending' key (used while no
        // session existed yet) onto the newly-created real session id.
        migrateQueue(sessionId || 'pending', realSessionId);
        selectSession(realSessionId);
      }
    } catch (err) {
      setError(String(err));
    } finally {
      setSending(false);
    }
  }

  async function handleSelectModel(modelId: string) {
    await updateModel(modelId);
    setShowModelPicker(false);
  }

  // Group models by provider
  const providerGroups = availableModels.reduce((acc, m) => {
    const p = m.provider || 'other';
    if (!acc[p]) acc[p] = [];
    acc[p].push(m);
    return acc;
  }, {} as Record<string, typeof availableModels>);

  // ---------- Model picker component ----------
  function ModelSelector() {
    if (availableModels.length === 0) {
      return (
        <button
          onClick={openSettings}
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs border border-yellow-500/30
                     bg-yellow-500/5 text-yellow-400 hover:bg-yellow-500/10 transition-colors"
        >
          <Settings className="w-3 h-3" />
          配置 API Key
        </button>
      );
    }
    return (
      <div className="relative" ref={pickerRef}>
        <button
          onClick={() => setShowModelPicker(!showModelPicker)}
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs border border-border
                     hover:bg-muted transition-colors"
        >
          <span className={currentModel ? 'text-foreground' : 'text-muted-foreground'}>
            {currentModel ? currentModel.name : '选择模型'}
          </span>
          <ChevronDown className="w-3 h-3 text-muted-foreground" />
        </button>

        {showModelPicker && (
          <div className="absolute left-0 top-full mt-1 w-64 max-h-72 overflow-y-auto
                          bg-popover border border-border rounded-lg shadow-lg z-50">
            {Object.entries(providerGroups).map(([provider, models]) => (
              <div key={provider}>
                <div className="px-3 py-1.5 text-[10px] font-medium text-muted-foreground uppercase
                                border-b border-border bg-muted/30">
                  {provider}
                </div>
                {models.map((m) => (
                  <button
                    key={m.id}
                    onClick={() => handleSelectModel(m.id)}
                    className={`w-full text-left px-3 py-2 text-xs transition-colors
                      ${currentModel?.id === m.id
                        ? 'text-primary bg-primary/10'
                        : 'text-foreground hover:bg-muted'
                      }`}
                  >
                    <span className="font-medium">{m.name}</span>
                    {currentModel?.id === m.id && (
                      <span className="ml-2 text-primary">✓</span>
                    )}
                    {m.context_window != null && m.context_window > 0 && (
                      <span className="float-right text-[10px] text-muted-foreground">
                        {(m.context_window / 1000).toFixed(0)}k
                      </span>
                    )}
                  </button>
                ))}
              </div>
            ))}
          </div>
        )}
      </div>
    );
  }

  // ---------- Render ----------
  if (!sessionId) {
    return (
      <div className="flex-1 flex flex-col min-h-0">
        <div className="flex items-center px-4 py-2 border-b border-border bg-card/50">
          <ModelSelector />
        </div>
        <div className="flex-1 flex items-center justify-center text-muted-foreground">
          <div className="text-center space-y-3">
            <p className="text-lg">输入消息即可开始新对话</p>
            <p className="text-xs text-muted-foreground/60">会话将在发送第一条消息时自动创建</p>
          </div>
        </div>
        {error && (
          <div className="mx-4 mb-2 px-3 py-2 rounded-lg bg-red-500/10 border border-red-500/30 text-xs text-red-400">
            {error}
          </div>
        )}
        <div className="border-t border-border p-4">
          <ChatInput onSend={handleSend} disabled={false} />
        </div>
      </div>
    );
  }

  return (
    <div className="flex-1 flex flex-col min-h-0">
      <div className="flex items-center px-4 py-2 border-b border-border bg-card/50">
        <ModelSelector />
      </div>

      <div ref={scrollContainerRef} className="flex-1 overflow-y-auto p-4 space-y-4">
        {sessionMessages.length === 0 ? (
          <div className="text-center text-muted-foreground py-12">
            <p>开始新的对话</p>
          </div>
        ) : (
          sessionMessages.map((msg) => (
            <MessageBubble key={msg.id} message={msg} />
          ))
        )}
        <div ref={messagesEndRef} />
      </div>

      <AgentStatusBar sessionId={sessionId} />

      {queuedCount > 0 && (
        <div className="mx-4 mb-1 px-3 py-1.5 rounded-lg bg-blue-500/10 border border-blue-500/20 text-xs text-blue-400">
          队列中 {queuedCount} 条指令，等待当前任务完成后执行
        </div>
      )}

      {error && (
        <div className="mx-4 mb-2 px-3 py-2 rounded-lg bg-red-500/10 border border-red-500/30 text-xs text-red-400">
          {error}
        </div>
      )}

      <div className="border-t border-border p-4">
        <ChatInput onSend={handleSend} disabled={false} />
      </div>
    </div>
  );
}
