import { useState } from 'react';
import { X } from 'lucide-react';
import { useSettingsStore } from '../../lib/store';
import { ModelConfigTab } from './ModelConfigTab';
import { APIKeyConfigTab } from './APIKeyConfigTab';
import { LocalModelTab } from './LocalModelTab';
import { ProxyConfigTab } from './ProxyConfigTab';

const TABS = [
  { id: 'model' as const, label: '模型配置' },
  { id: 'api' as const, label: 'API 密钥' },
  { id: 'local' as const, label: '本地模型' },
  { id: 'proxy' as const, label: '代理接口' },
];

type TabId = typeof TABS[number]['id'];

export function SettingsPage() {
  const [tab, setTab] = useState<TabId>('model');
  const { closeSettings } = useSettingsStore();

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-card w-[680px] max-h-[80vh] rounded-xl shadow-2xl border border-border overflow-hidden flex flex-col">
        {/* Header */}
        <div className="flex items-center justify-between px-5 py-3 border-b border-border">
          <h2 className="text-sm font-semibold text-foreground">设置</h2>
          <button onClick={closeSettings} className="text-muted-foreground hover:text-foreground transition-colors">
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Tab bar */}
        <div className="flex border-b border-border">
          {TABS.map((t) => (
            <button
              key={t.id}
              onClick={() => setTab(t.id)}
              className={`flex-1 py-2.5 text-xs font-medium transition-colors
                ${tab === t.id
                  ? 'text-primary border-b-2 border-primary'
                  : 'text-muted-foreground hover:text-foreground'
                }`}
            >
              {t.label}
            </button>
          ))}
        </div>

        {/* Tab content */}
        <div className="flex-1 overflow-y-auto p-5">
          {tab === 'model' && <ModelConfigTab />}
          {tab === 'api' && <APIKeyConfigTab />}
          {tab === 'local' && <LocalModelTab />}
          {tab === 'proxy' && <ProxyConfigTab />}
        </div>

        {/* Footer */}
        <div className="flex justify-end gap-3 px-5 py-3 border-t border-border">
          <button
            onClick={closeSettings}
            className="px-4 py-2 rounded-lg text-xs text-muted-foreground hover:bg-muted transition-colors"
          >
            关闭
          </button>
        </div>
      </div>
    </div>
  );
}
