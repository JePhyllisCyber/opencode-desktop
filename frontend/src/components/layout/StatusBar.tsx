import { useAgentStore } from '../../lib/store';

export function StatusBar() {
  const { busySessions } = useAgentStore();
  const isBusy = busySessions.size > 0;

  return (
    <div className="h-7 border-t border-border flex items-center px-4 text-xs text-muted-foreground bg-card">
      <div className="flex items-center gap-3 flex-1">
        {isBusy && (
          <div className="flex items-center gap-1.5">
            <div className="w-2 h-2 bg-blue-400 rounded-full animate-pulse" />
            <span>处理中...</span>
          </div>
        )}
      </div>
      <span className="text-foreground/40">天璇AutoAgent v1.0</span>
    </div>
  );
}
