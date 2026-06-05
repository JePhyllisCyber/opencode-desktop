import type { Message, ContentPart } from '../../lib/types';
import { User, Bot, Wrench } from 'lucide-react';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

interface MessageBubbleProps {
  message: Message;
}

export function MessageBubble({ message }: MessageBubbleProps) {
  const isUser = message.role === 'user';
  const isTool = message.role === 'tool';

  if (isTool) {
    return <ToolMessage message={message} />;
  }

  const textParts = message.parts.filter(
    (p) => p.type === 'text' || p.type === 'reasoning'
  );

  return (
    <div className={`flex gap-3 ${isUser ? 'justify-end' : 'justify-start'}`}>
      {!isUser && (
        <div className="w-8 h-8 rounded-lg bg-primary/20 flex items-center justify-center flex-shrink-0">
          <Bot className="w-4 h-4 text-primary" />
        </div>
      )}

      <div className={`max-w-[75%] space-y-2 ${isUser ? 'order-first' : ''}`}>
        {textParts.map((part, i) => {
          if (part.type === 'reasoning') {
            return (
              <details key={i} className="text-xs text-muted-foreground">
                <summary className="cursor-pointer hover:text-foreground transition-colors">
                  思考过程
                </summary>
                <pre className="mt-1 p-2 rounded bg-muted text-xs whitespace-pre-wrap overflow-auto">
                  {part.data.thinking}
                </pre>
              </details>
            );
          }
          if (part.type === 'text' && part.data.text) {
            return (
              <div
                key={i}
                className={`rounded-xl px-4 py-3 text-sm leading-relaxed
                  ${isUser
                    ? 'bg-primary text-primary-foreground'
                    : 'bg-muted text-foreground'
                  }`}
              >
                <ReactMarkdown remarkPlugins={[remarkGfm]}>
                  {part.data.text}
                </ReactMarkdown>
              </div>
            );
          }
          return null;
        })}
      </div>

      {isUser && (
        <div className="w-8 h-8 rounded-lg bg-muted flex items-center justify-center flex-shrink-0">
          <User className="w-4 h-4 text-muted-foreground" />
        </div>
      )}
    </div>
  );
}

function ToolMessage({ message }: { message: Message }) {
  const toolResults = message.parts.filter((p) => p.type === 'tool_result');

  return (
    <div className="space-y-2">
      {toolResults.map((part, i) => {
        if (part.type !== 'tool_result') return null;
        const data = part.data;
        return (
          <div key={i} className="rounded-lg border border-border bg-card/50 overflow-hidden">
            <div className="flex items-center gap-2 px-3 py-1.5 bg-muted/50 border-b border-border text-xs">
              <Wrench className="w-3 h-3 text-muted-foreground" />
              <span className="font-medium text-foreground">{data.name}</span>
              {data.is_error && <span className="text-red-400 ml-1">错误</span>}
            </div>
            <pre className="p-3 text-xs text-foreground/80 whitespace-pre-wrap overflow-auto max-h-48 font-mono">
              {data.content?.slice(0, 500)}
              {data.content?.length > 500 ? '...' : ''}
            </pre>
          </div>
        );
      })}
    </div>
  );
}
