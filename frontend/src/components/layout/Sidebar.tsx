import { useState, useRef, useEffect } from 'react';
import { useSessionStore } from '../../lib/store';
import { Settings, Plus, Pencil, Check, X } from 'lucide-react';
import { useSettingsStore } from '../../lib/store';
import { SkillsPanel } from '../skills/SkillsPanel'

export function SessionList() {
  const { sessions, activeSessionId, select, create, remove, rename } = useSessionStore();
  const { openSettings } = useSettingsStore();
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editingTitle, setEditingTitle] = useState('');
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (editingId && inputRef.current) {
      inputRef.current.focus();
      inputRef.current.select();
    }
  }, [editingId]);

  function startEdit(sessionId: string, currentTitle: string, e: React.MouseEvent) {
    e.stopPropagation();
    setEditingId(sessionId);
    setEditingTitle(currentTitle);
  }

  async function commitEdit() {
    if (!editingId) return;
    const trimmed = editingTitle.trim();
    if (trimmed) {
      await rename(editingId, trimmed);
    }
    setEditingId(null);
  }

  function cancelEdit(e?: React.MouseEvent) {
    e?.stopPropagation();
    setEditingId(null);
  }

  function handleEditKeyDown(e: React.KeyboardEvent) {
    if (e.key === 'Enter') { e.preventDefault(); commitEdit(); }
    if (e.key === 'Escape') cancelEdit();
  }

  return (
    <div className="flex-1 flex flex-col overflow-hidden">
      {/* New session button */}
      <div className="p-2 border-b border-border">
        <button
          onClick={() => { create().catch(() => {}); }}
          className="w-full flex items-center gap-2 px-3 py-2 text-sm text-muted-foreground
                     hover:text-foreground hover:bg-muted rounded-lg transition-colors"
        >
          <Plus className="w-4 h-4" />
          新建会话
        </button>
      </div>

      {/* Session list */}
      <div className="flex-1 overflow-y-auto">
        {sessions.length === 0 ? (
          <div className="p-4 text-center">
            <p className="text-xs text-muted-foreground">暂无会话</p>
          </div>
        ) : (
          <div className="p-1 space-y-0.5">
            {sessions.map((session) => (
              <div
                key={session.id}
                onClick={() => editingId !== session.id && select(session.id)}
                className={`group flex items-center justify-between px-3 py-2 rounded-lg cursor-pointer transition-colors
                  ${session.id === activeSessionId
                    ? 'bg-primary/10 text-primary'
                    : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                  }`}
              >
                {editingId === session.id ? (
                  <div className="flex items-center gap-1 flex-1" onClick={(e) => e.stopPropagation()}>
                    <input
                      ref={inputRef}
                      value={editingTitle}
                      onChange={(e) => setEditingTitle(e.target.value)}
                      onKeyDown={handleEditKeyDown}
                      onBlur={commitEdit}
                      className="flex-1 bg-background border border-border rounded px-1.5 py-0.5 text-sm text-foreground focus:outline-none focus:ring-1 focus:ring-primary/50"
                    />
                    <button onClick={commitEdit} className="text-green-400 hover:text-green-300 p-0.5">
                      <Check className="w-3 h-3" />
                    </button>
                    <button onClick={cancelEdit} className="text-muted-foreground hover:text-foreground p-0.5">
                      <X className="w-3 h-3" />
                    </button>
                  </div>
                ) : (
                  <>
                    <span className="text-sm truncate flex-1">{session.title}</span>
                    <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                      <button
                        onClick={(e) => startEdit(session.id, session.title, e)}
                        className="text-muted-foreground hover:text-foreground p-0.5"
                        title="重命名"
                      >
                        <Pencil className="w-3 h-3" />
                      </button>
                      <button
                        onClick={(e) => { e.stopPropagation(); remove(session.id); }}
                        className="text-muted-foreground hover:text-red-400 p-0.5"
                        title="删除"
                      >
                        ×
                      </button>
                    </div>
                  </>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Skills panel */}
      <SkillsPanel />

      {/* Settings button */}
      <div className="p-2 border-t border-border">
        <button
          onClick={openSettings}
          className="w-full flex items-center gap-2 px-3 py-2 text-sm text-muted-foreground
                     hover:text-foreground hover:bg-muted rounded-lg transition-colors"
        >
          <Settings className="w-4 h-4" />
          设置
        </button>
      </div>
    </div>
  );
}
