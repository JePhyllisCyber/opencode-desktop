import { useRef, useEffect, useState } from 'react';
import { useMessageStore, useSessionStore, useAgentStore } from '../../lib/store';
import { api } from '../../lib/api';
import { MessageBubble } from './MessageBubble';
import { ChatInput } from './ChatInput';
import { Zap, Loader2, AlertCircle } from 'lucide-react';

export function ChatPanel({ sessionId }: { sessionId: string | null }) {
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const { messages, lastUpdated } = useMessageStore();
  const { create } = useSessionStore();
  const { busySessions } = useAgentStore();
  const [error, setError] = useState<string | null>(null);

  const sessionMessages = sessionId ? messages[sessionId] || [] : [];
  const isBusy = sessionId ? busySessions.has(sessionId) : false;

  // Auto-scroll on new messages or updates (use lastUpdated timestamp)
  const lastUpdate = sessionId ? lastUpdated[sessionId] : 0;
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [lastUpdate, sessionMessages.length]);

  async function handleSend(content: string) {
    setError(null);
    try {
      let sid = sessionId;
      if (!sid) {
        const session = await create();
        sid = session.id;
      }
      await api.sendChat(sid!, { content });
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  async function handleCancel() {
    if (sessionId) {
      try {
        await api.cancelAgent(sessionId);
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      }
    }
  }

  if (!sessionId) {
    return (
      <div className="flex-1 flex flex-col items-center justify-center gap-4">
        <Zap size={48} className="text-primary/30" />
        <h2 className="text-lg font-medium text-foreground/60">OpenCode</h2>
        <p className="text-sm text-muted-foreground max-w-md text-center">
          AI-powered coding assistant. Start a new session or select an existing one.
        </p>
        <button
          onClick={() => create().catch((e) => setError(String(e)))}
          className="mt-2 px-4 py-2 bg-primary text-primary-foreground rounded-md text-sm hover:bg-primary/90"
        >
          New Session
        </button>
      </div>
    );
  }

  return (
    <div className="flex-1 flex flex-col min-h-0">
      {/* Error banner */}
      {error ? (
        <div className="px-4 py-2 bg-destructive/10 text-destructive text-xs flex items-center gap-2">
          <AlertCircle size={14} />
          <span className="flex-1">{error}</span>
          <button onClick={() => setError(null)} className="text-destructive/60 hover:text-destructive">
            ✕
          </button>
        </div>
      ) : null}

      {/* Messages area */}
      <div className="flex-1 overflow-y-auto">
        {sessionMessages.length === 0 ? (
          <div className="flex items-center justify-center h-full">
            <p className="text-sm text-muted-foreground">
              Send a message to start coding...
            </p>
          </div>
        ) : (
          <div className="max-w-3xl mx-auto py-4 px-4 space-y-4">
            {sessionMessages.map((msg) => (
              <MessageBubble key={msg.id} message={msg} />
            ))}
            <div ref={messagesEndRef} />
          </div>
        )}
      </div>

      {/* Input area */}
      <ChatInput
        onSend={handleSend}
        onCancel={handleCancel}
        isBusy={isBusy}
      />
    </div>
  );
}
