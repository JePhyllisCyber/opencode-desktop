import type { Message, ContentPart } from '../../lib/types';
import { friendlyToolName, getFinishLabel, getPartText } from '../../lib/utils';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { User, Bot, Wrench, ChevronDown, ChevronRight } from 'lucide-react';
import { useState } from 'react';

interface Props {
  message: Message;
}

export function MessageBubble({ message }: Props) {
  if (message.role === 'user') {
    return <UserMessage message={message} />;
  }
  if (message.role === 'assistant') {
    return <AssistantMessage message={message} />;
  }
  // system and tool roles: no visual rendering
  return null;
}

function UserMessage({ message }: Props) {
  const text = getPartText(message.parts);
  return (
    <div className="flex gap-3">
      <div className="shrink-0 w-7 h-7 rounded-full bg-secondary/20 flex items-center justify-center">
        <User size={14} className="text-secondary" />
      </div>
      <div className="flex-1 min-w-0">
        <div className="text-sm font-medium text-secondary mb-1">You</div>
        <div className="text-sm text-foreground whitespace-pre-wrap">{text}</div>
      </div>
    </div>
  );
}

function AssistantMessage({ message }: Props) {
  const textParts = message.parts.filter((p) => p.type === 'text');
  const reasoningParts = message.parts.filter((p) => p.type === 'reasoning');
  const toolCalls = message.parts.filter((p) => p.type === 'tool_call');
  const toolResults = message.parts.filter((p) => p.type === 'tool_result');
  const finishPart = message.parts.find((p) => p.type === 'finish');
  const isThinking = textParts.length === 0 && reasoningParts.length > 0 && !finishPart;

  return (
    <div className="flex gap-3">
      <div className="shrink-0 w-7 h-7 rounded-full bg-primary/20 flex items-center justify-center">
        <Bot size={14} className="text-primary" />
      </div>
      <div className="flex-1 min-w-0 space-y-3">
        <div className="text-sm font-medium text-primary mb-1">Assistant</div>

        {isThinking && (
          <div className="flex items-center gap-2 text-xs text-muted-foreground">
            <span className="inline-block w-1.5 h-1.5 rounded-full bg-primary animate-pulse" />
            Thinking...
          </div>
        )}

        {reasoningParts.length > 0 && textParts.length > 0 && (
          <ThinkingBlock parts={reasoningParts} />
        )}

        {textParts.map((part, i) => {
          if (part.type !== 'text') return null;
          return (
            <div key={i} className="prose prose-sm prose-invert max-w-none">
              <ReactMarkdown remarkPlugins={[remarkGfm]}>
                {part.data.text}
              </ReactMarkdown>
            </div>
          );
        })}

        {toolCalls.map((tc) => {
          if (tc.type !== 'tool_call') return null;
          const result = toolResults.find(
            (tr) => tr.type === 'tool_result' && tr.data.tool_call_id === tc.data.id
          );
          return <ToolCallCard key={tc.data.id} call={tc} result={result || null} />;
        })}

        {finishPart && finishPart.type === 'finish' && message.model ? (
          <div className="text-xs text-muted-foreground pt-1">
            {message.model} · {getFinishLabel(finishPart.data.reason)}
          </div>
        ) : null}
      </div>
    </div>
  );
}

function ThinkingBlock({ parts }: { parts: ContentPart[] }) {
  const [open, setOpen] = useState(false);
  const text = parts.map((p) => (p.type === 'reasoning' ? p.data.thinking : '')).join('');

  return (
    <div className="border border-border rounded-md">
      <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-1.5 w-full px-3 py-1.5 text-xs text-muted-foreground hover:text-foreground transition-colors"
      >
        {open ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
        Reasoning ({text.length} chars)
      </button>
      {open ? (
        <div className="px-3 pb-2 text-xs text-muted-foreground whitespace-pre-wrap border-t border-border pt-2">
          {text}
        </div>
      ) : null}
    </div>
  );
}

function ToolCallCard({ call, result }: { call: ContentPart; result: ContentPart | null }) {
  // Hooks must be called before any early returns (Rules of Hooks)
  const [open, setOpen] = useState(false);

  if (call.type !== 'tool_call') return null;
  const { name, input, finished } = call.data;

  return (
    <div className="border border-border rounded-md text-xs">
      <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-2 w-full px-3 py-2 hover:bg-muted/50 transition-colors"
      >
        <Wrench size={12} className="text-accent" />
        <span className="font-medium text-accent">{friendlyToolName(name)}</span>
        <ToolParamsSummary name={name} input={input} />
        <span className="ml-auto">
          {!finished ? (
            <span className="text-primary animate-pulse">Running...</span>
          ) : result && result.type === 'tool_result' && result.data.is_error ? (
            <span className="text-destructive">Error</span>
          ) : (
            <span className="text-green-400">Done</span>
          )}
        </span>
      </button>
      {open ? (
        <div className="px-3 pb-2 border-t border-border pt-2 space-y-2">
          <div>
            <div className="text-muted-foreground mb-1">Parameters:</div>
            <pre className="bg-muted p-2 rounded text-xs overflow-x-auto">{input}</pre>
          </div>
          {result && result.type === 'tool_result' ? (
            <div>
              <div className="text-muted-foreground mb-1">Output:</div>
              <pre className="bg-muted p-2 rounded text-xs overflow-x-auto max-h-40 overflow-y-auto">
                {result.data.content}
              </pre>
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

function ToolParamsSummary({ name, input }: { name: string; input: string }) {
  try {
    const parsed = JSON.parse(input);
    if (name === 'bash') return <span className="text-muted-foreground truncate">{parsed.command}</span>;
    if (name === 'edit' || name === 'write') return <span className="text-muted-foreground truncate">{parsed.file_path}</span>;
    if (name === 'view') return <span className="text-muted-foreground truncate">{parsed.file_path}</span>;
    if (name === 'glob' || name === 'grep') return <span className="text-muted-foreground truncate">{parsed.pattern}</span>;
    return <span className="text-muted-foreground truncate">{input.slice(0, 40)}</span>;
  } catch {
    return <span className="text-muted-foreground truncate">{input.slice(0, 40)}</span>;
  }
}
