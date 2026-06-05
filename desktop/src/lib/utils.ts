import type { ContentPart } from './types';

/** Friendly display names for AI tool names */
export function friendlyToolName(name: string): string {
  const names: Record<string, string> = {
    bash: 'Shell',
    edit: 'Edit',
    write: 'Write',
    patch: 'Patch',
    view: 'View',
    glob: 'Find',
    grep: 'Search',
    ls: 'List',
    fetch: 'Fetch',
    sourcegraph: 'Sourcegraph',
    diagnostics: 'Diagnostics',
    agent: 'Task',
  };
  return names[name] || name;
}

/** Long-form tool names for permission dialogs */
export function friendlyToolNameLong(name: string): string {
  const names: Record<string, string> = {
    bash: 'Shell Command',
    edit: 'File Edit',
    write: 'File Write',
    patch: 'File Patch',
    view: 'File View',
    glob: 'File Search',
    grep: 'Content Search',
    ls: 'Directory List',
    fetch: 'URL Fetch',
    sourcegraph: 'Sourcegraph Search',
    diagnostics: 'LSP Diagnostics',
    agent: 'Sub-Agent Task',
  };
  return names[name] || name;
}

/** Extract text content from message parts */
export function getPartText(parts: ContentPart[]): string {
  return parts
    .filter((p): p is ContentPart & { type: 'text' } => p.type === 'text')
    .map((p) => p.data.text)
    .join('');
}

/** Finish reason to human-readable label */
export function getFinishLabel(reason: string): string {
  const labels: Record<string, string> = {
    end_turn: 'completed',
    tool_use: 'used tools',
    max_tokens: 'hit token limit',
    canceled: 'cancelled',
    error: 'errored',
    permission_denied: 'permission denied',
  };
  return labels[reason] || reason;
}
