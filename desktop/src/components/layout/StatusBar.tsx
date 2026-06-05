import { useAgentStore, useSessionStore } from '../../lib/store';

export function StatusBar() {
  const { activeSessionId } = useSessionStore();
  const { busySessions, currentModel } = useAgentStore();
  const isBusy = activeSessionId ? busySessions.has(activeSessionId) : false;

  return (
    <div className="h-7 border-t border-border flex items-center px-3 text-xs text-muted-foreground bg-card">
      <div className="flex items-center gap-3 flex-1">
        <span className="opacity-60">Ctrl+? help</span>
      </div>

      {isBusy && (
        <div className="flex items-center gap-1.5">
          <span className="inline-block w-1.5 h-1.5 rounded-full bg-primary animate-pulse" />
          <span>Working...</span>
        </div>
      )}

      {currentModel && (
        <span className="ml-3 opacity-60">{currentModel.name}</span>
      )}

      <span className="ml-3 opacity-40">⌬ OpenCode</span>
    </div>
  );
}
