import { useSessionStore, usePermissionStore, useFileStore, useSettingsStore } from '../../lib/store';
import { SessionList } from './Sidebar';
import { ChatPanel } from '../chat/ChatPanel';
import { StatusBar } from './StatusBar';
import { PermissionDialog } from '../chat/PermissionDialog';
import { SettingsPage } from '../settings/SettingsPage';
import tianxuanLogo from '@/assets/logo.png';

export function AppShell() {
  const { activeSessionId } = useSessionStore();
  const { pending } = usePermissionStore();
  const { showSettings } = useSettingsStore();

  return (
    <div className="flex flex-col h-screen bg-background">
      {/* Main content area */}
      <div className="flex flex-1 overflow-hidden">
        {/* Left sidebar: session list */}
        <div className="w-64 border-r border-border flex flex-col bg-card">
          <div className="p-3 border-b border-border">
            <h1 className="text-sm font-semibold text-foreground flex items-center gap-2">
              <img src={tianxuanLogo} alt="天璇" className="w-6 h-6 rounded" />
              天璇AutoAgent
            </h1>
          </div>
          <SessionList />
        </div>

        {/* Center: chat panel */}
        <div className="flex-1 flex flex-col min-w-0">
          <ChatPanel sessionId={activeSessionId} />
        </div>

        {/* Right sidebar: context panel */}
        <div className="w-72 border-l border-border flex flex-col bg-card">
          <ContextPanel sessionId={activeSessionId} />
        </div>
      </div>

      {/* Bottom: status bar */}
      <StatusBar />

      {/* Permission dialog overlay */}
      {pending.length > 0 && <PermissionDialog request={pending[0]} />}

      {/* Settings overlay */}
      {showSettings && <SettingsPage />}
    </div>
  );
}

function ContextPanel({ sessionId }: { sessionId: string | null }) {
  return (
    <div className="flex flex-col h-full">
      <div className="p-3 border-b border-border">
        <h2 className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
          上下文
        </h2>
      </div>
      <div className="flex-1 overflow-y-auto p-3">
        {!sessionId ? (
          <p className="text-sm text-muted-foreground">无活动会话</p>
        ) : (
          <ContextContent sessionId={sessionId} />
        )}
      </div>
    </div>
  );
}

function ContextContent({ sessionId }: { sessionId: string }) {
  const { changedFiles } = useFileStore();
  const files = changedFiles[sessionId] || [];

  return (
    <div>
      <h3 className="text-xs font-medium text-muted-foreground mb-2">
        变更文件 ({files.length})
      </h3>
      {files.length === 0 ? (
        <p className="text-xs text-muted-foreground">暂无文件变更</p>
      ) : (
        <ul className="space-y-1">
          {files.map((file) => (
            <li
              key={file.id}
              className="text-xs font-mono text-foreground/80 py-1 px-2 rounded hover:bg-muted cursor-pointer"
            >
              {file.path}
              {file.additions != null && file.removals != null && (
                <span className="ml-2">
                  <span className="text-green-400">+{file.additions}</span>
                  <span className="text-red-400 ml-1">-{file.removals}</span>
                </span>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
