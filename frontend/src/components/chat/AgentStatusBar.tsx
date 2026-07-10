import { useEffect, useState, useRef } from 'react';
import { useAgentStore, useSessionStore } from '../../lib/store';
import type { AgentPhaseType } from '../../lib/types';
import { CircleX, Wrench, Zap, CheckCircle, AlertCircle, Archive, Clock } from 'lucide-react';
import * as wails from '../../../wailsjs/go/main/WailsApp';

interface AgentStatusBarProps {
  sessionId: string | null;
}

export function AgentStatusBar({ sessionId }: AgentStatusBarProps) {
  const { agentPhases, busySessions } = useAgentStore();
  const { sessions } = useSessionStore();
  const [elapsed, setElapsed] = useState(0);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);

  if (!sessionId) return null;

  const phase = agentPhases[sessionId];
  const isBusy = busySessions.has(sessionId);
  const session = sessions.find((s) => s.id === sessionId);
  const phaseType = phase?.type || (isBusy ? 'generating' : 'idle');
  const activeTools = phase?.activeTools || [];
  const phaseError = phase?.error;
  const startedAt = phase?.startedAt;

  // Live elapsed timer
  useEffect(() => {
    if (isBusy && startedAt) {
      setElapsed(Math.floor((Date.now() - startedAt) / 1000));
      timerRef.current = setInterval(() => {
        setElapsed(Math.floor((Date.now() - startedAt) / 1000));
      }, 1000);
    } else {
      if (timerRef.current) clearInterval(timerRef.current);
    }
    return () => { if (timerRef.current) clearInterval(timerRef.current); };
  }, [isBusy, startedAt]);

  // Always show status bar once we have any activity (tokens > 0 or not idle)
  const hasActivity = ((session?.prompt_tokens ?? 0) > 0 || (session?.completion_tokens ?? 0) > 0) || phaseType !== 'idle';
  if (!hasActivity) return null;

  const fmtElapsed = (s: number) => s >= 60 ? `${Math.floor(s / 60)}m ${s % 60}s` : `${s}s`;

  return (
    <div className="px-4 py-2 border-t border-border bg-card/80 flex items-center gap-3 text-xs">
      {/* Left: phase indicator */}
      <PhaseIndicator type={phaseType} tools={activeTools} error={phaseError} />

      {/* Elapsed time (only while busy) */}
      {isBusy && startedAt && (
        <div className="flex items-center gap-1 text-muted-foreground/60">
          <Clock className="w-3 h-3" />
          <span className="font-mono">{fmtElapsed(elapsed)}</span>
        </div>
      )}

      {/* Spacer */}
      <div className="flex-1" />

      {/* Token counter */}
      {session && (session.prompt_tokens > 0 || session.completion_tokens > 0) && (
        <TokenCounter
          promptTokens={session.prompt_tokens}
          completionTokens={session.completion_tokens}
          cost={session.cost}
          isBusy={isBusy}
        />
      )}

      {/* Cancel button */}
      {isBusy && (
        <button
          onClick={() => wails.CancelAgent(sessionId)}
          className="flex items-center gap-1 text-red-400 hover:text-red-300 transition-colors"
        >
          <CircleX className="w-3 h-3" />
          <span>取消</span>
        </button>
      )}
    </div>
  );
}

// ---------- Phase Indicator ----------

function PhaseIndicator({ type, tools, error }: { type: AgentPhaseType; tools: string[]; error?: string }) {
  switch (type) {
    case 'thinking':
      return (
        <div className="flex items-center gap-2 text-amber-400">
          <ThinkingDots />
          <span>思考中...</span>
        </div>
      );
    case 'generating':
      return (
        <div className="flex items-center gap-2 text-blue-400">
          <div className="w-2 h-2 bg-blue-400 rounded-full animate-pulse" />
          <span>生成中...</span>
        </div>
      );
    case 'tool_execution':
      return (
        <div className="flex items-center gap-2 text-emerald-400">
          <Wrench className="w-3 h-3 animate-spin" style={{ animationDuration: '2s' }} />
          <span>
            {tools.length > 0 ? `执行工具: ${tools.join(', ')}` : '执行工具...'}
          </span>
        </div>
      );
    case 'summarizing':
      return (
        <div className="flex items-center gap-2 text-purple-400">
          <Archive className="w-3 h-3" />
          <span>压缩上下文...</span>
        </div>
      );
    case 'complete':
      return (
        <div className="flex items-center gap-2 text-green-400">
          <CheckCircle className="w-3 h-3" />
          <span>完成</span>
        </div>
      );
    case 'error':
      return (
        <div className="flex items-center gap-2 text-red-400">
          <AlertCircle className="w-3 h-3" />
          <span className="truncate max-w-xs">{error || '发生错误'}</span>
        </div>
      );
    default:
      return null;
  }
}

// ---------- Thinking Dots Animation ----------

function ThinkingDots() {
  return (
    <div className="flex gap-0.5">
      {[0, 1, 2].map((i) => (
        <div
          key={i}
          className="w-1.5 h-1.5 bg-amber-400 rounded-full animate-bounce"
          style={{ animationDelay: `${i * 150}ms`, animationDuration: '600ms' }}
        />
      ))}
    </div>
  );
}

// ---------- Token Counter ----------

function TokenCounter({ promptTokens, completionTokens, cost, isBusy }: {
  promptTokens: number; completionTokens: number; cost: number; isBusy: boolean;
}) {
  const fmt = (n: number) => n >= 1000 ? `${(n / 1000).toFixed(1)}k` : String(n);
  const fmtCost = (c: number) => c < 0.01 && c > 0 ? '<$0.01' : `$${c.toFixed(2)}`;

  return (
    <div className="flex items-center gap-2 text-muted-foreground font-mono">
      <span className="text-muted-foreground/50 text-[10px]">tokens</span>
      <span className={`text-blue-400/70 ${isBusy ? 'animate-pulse' : ''}`}>↑{fmt(promptTokens)}</span>
      <span className={`text-green-400/70 ${isBusy ? 'animate-pulse' : ''}`}>↓{fmt(completionTokens)}</span>
      {cost > 0 && (
        <>
          <span className="text-border">|</span>
          <span>{fmtCost(cost)}</span>
        </>
      )}
    </div>
  );
}
