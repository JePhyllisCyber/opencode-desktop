import type { PermissionRequest } from '../../lib/types';
import { usePermissionStore } from '../../lib/store';
import { Shield, Check, ShieldOff } from 'lucide-react';

interface PermissionDialogProps {
  request: PermissionRequest;
}

export function PermissionDialog({ request }: PermissionDialogProps) {
  const { grant, grantForSession, deny } = usePermissionStore();

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-card border border-border rounded-xl shadow-2xl w-[480px] overflow-hidden">
        {/* Header */}
        <div className="flex items-center gap-3 px-5 py-4 border-b border-border bg-muted/30">
          <Shield className="w-5 h-5 text-yellow-400" />
          <h3 className="text-sm font-semibold text-foreground">权限请求</h3>
        </div>

        {/* Content */}
        <div className="px-5 py-4 space-y-3">
          <div className="flex items-center gap-2 text-sm">
            <span className="text-muted-foreground">工具:</span>
            <span className="font-mono text-foreground">{request.tool_name}</span>
          </div>

          {request.description && (
            <p className="text-sm text-foreground/80">{request.description}</p>
          )}

          {request.path && (
            <div className="flex items-center gap-2 text-sm">
              <span className="text-muted-foreground">路径:</span>
              <code className="text-xs font-mono bg-muted px-2 py-0.5 rounded">{request.path}</code>
            </div>
          )}
        </div>

        {/* Actions */}
        <div className="flex items-center justify-end gap-2 px-5 py-3 border-t border-border bg-muted/20">
          <button
            onClick={() => deny(request.id)}
            className="flex items-center gap-1.5 px-4 py-2 text-sm rounded-lg
                       text-red-400 hover:bg-red-400/10 transition-colors"
          >
            <ShieldOff className="w-4 h-4" />
            拒绝
          </button>
          <button
            onClick={() => grantForSession(request.id)}
            className="flex items-center gap-1.5 px-4 py-2 text-sm rounded-lg
                       text-muted-foreground hover:bg-muted transition-colors"
          >
            本次会话允许
          </button>
          <button
            onClick={() => grant(request.id)}
            className="flex items-center gap-1.5 px-4 py-2 text-sm rounded-lg
                       bg-primary text-white hover:opacity-90 transition-opacity"
          >
            <Check className="w-4 h-4" />
            允许
          </button>
        </div>
      </div>
    </div>
  );
}
