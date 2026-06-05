import type { PermissionRequest } from '../../lib/types';
import { usePermissionStore } from '../../lib/store';
import { friendlyToolNameLong } from '../../lib/utils';
import { Shield, ShieldCheck, ShieldX } from 'lucide-react';

interface Props {
  request: PermissionRequest;
}

export function PermissionDialog({ request }: Props) {
  const { grant, grantForSession, deny } = usePermissionStore();

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-card border border-border rounded-lg shadow-xl max-w-lg w-full mx-4">
        {/* Header */}
        <div className="flex items-center gap-3 p-4 border-b border-border">
          <Shield size={20} className="text-amber-400" />
          <div>
            <h3 className="text-sm font-semibold text-foreground">Permission Required</h3>
            <p className="text-xs text-muted-foreground">
              {request.tool_name} · {request.action}
            </p>
          </div>
        </div>

        {/* Content */}
        <div className="p-4 space-y-3">
          {/* Tool info */}
          <div className="flex items-center gap-2 text-sm">
            <span className="font-medium text-foreground">Tool:</span>
            <span className="text-accent">{friendlyToolNameLong(request.tool_name)}</span>
          </div>

          {/* Path */}
          {request.path ? (
            <div className="flex items-center gap-2 text-sm">
              <span className="font-medium text-foreground">Path:</span>
              <code className="text-xs bg-muted px-2 py-0.5 rounded font-mono">{request.path}</code>
            </div>
          ) : null}

          {/* Description */}
          {request.description ? (
            <div className="text-sm text-muted-foreground">{request.description}</div>
          ) : null}

          {/* Params preview */}
          {request.params ? (
            <details className="text-xs">
              <summary className="text-muted-foreground cursor-pointer hover:text-foreground">
                Show parameters
              </summary>
              <pre className="mt-1 p-2 bg-muted rounded overflow-x-auto">
                {typeof request.params === 'string'
                  ? request.params
                  : JSON.stringify(request.params as object, null, 2)}
              </pre>
            </details>
          ) : null}
        </div>

        {/* Actions */}
        <div className="flex items-center gap-2 p-4 border-t border-border">
          <button
            onClick={() => grant(request.id)}
            className="flex items-center gap-1.5 px-3 py-1.5 text-sm rounded-md
                       bg-green-500/10 text-green-400 hover:bg-green-500/20 transition-colors"
          >
            <ShieldCheck size={14} />
            Allow
          </button>
          <button
            onClick={() => grantForSession(request.id)}
            className="flex items-center gap-1.5 px-3 py-1.5 text-sm rounded-md
                       bg-primary/10 text-primary hover:bg-primary/20 transition-colors"
          >
            <Shield size={14} />
            Allow for Session
          </button>
          <button
            onClick={() => deny(request.id)}
            className="flex items-center gap-1.5 px-3 py-1.5 text-sm rounded-md ml-auto
                       bg-destructive/10 text-destructive hover:bg-destructive/20 transition-colors"
          >
            <ShieldX size={14} />
            Deny
          </button>
        </div>
      </div>
    </div>
  );
}
