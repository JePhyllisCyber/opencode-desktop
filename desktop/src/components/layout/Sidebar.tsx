import { useSessionStore } from '../../lib/store';
import { Plus, Trash2, MessageSquare } from 'lucide-react';

export function SessionList() {
  const { sessions, activeSessionId, select, create, remove } = useSessionStore();

  async function handleCreate() {
    try {
      await create();
    } catch (err) {
      console.error('Failed to create session:', err);
    }
  }

  async function handleRemove(id: string, e: React.MouseEvent) {
    e.stopPropagation();
    try {
      await remove(id);
    } catch (err) {
      console.error('Failed to delete session:', err);
    }
  }

  return (
    <div className="flex flex-col flex-1 overflow-hidden">
      {/* New session button */}
      <div className="p-2">
        <button
          onClick={handleCreate}
          className="w-full flex items-center gap-2 px-3 py-2 text-sm rounded-md
                     bg-primary/10 text-primary hover:bg-primary/20 transition-colors"
        >
          <Plus size={14} />
          New Session
        </button>
      </div>

      {/* Session list */}
      <div className="flex-1 overflow-y-auto px-2 pb-2">
        {sessions.length === 0 ? (
          <p className="text-xs text-muted-foreground text-center py-4">
            No sessions yet
          </p>
        ) : (
          <div className="space-y-0.5">
            {sessions.map((session) => (
              <div
                key={session.id}
                className={`group flex items-center gap-2 px-3 py-2 rounded-md text-sm cursor-pointer
                  transition-colors ${
                    session.id === activeSessionId
                      ? 'bg-primary/15 text-foreground'
                      : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                  }`}
                onClick={() => select(session.id)}
              >
                <MessageSquare size={14} className="shrink-0 opacity-50" />
                <span className="truncate flex-1">{session.title || 'Untitled'}</span>
                <button
                  onClick={(e) => handleRemove(session.id, e)}
                  className="opacity-0 group-hover:opacity-100 p-0.5 hover:text-destructive transition-opacity"
                >
                  <Trash2 size={12} />
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
