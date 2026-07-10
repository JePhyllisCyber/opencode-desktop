import { useState, useEffect } from 'react';
import { Eye, EyeOff, Save, Check, Trash2 } from 'lucide-react';
import * as wails from '../../../wailsjs/go/main/WailsApp';
import { useSettingsStore } from '../../lib/store';

interface ProviderEntry {
  name: string;
  label: string;
  envHint: string;
}

const PROVIDERS: ProviderEntry[] = [
  { name: 'anthropic', label: 'Anthropic (Claude)', envHint: 'ANTHROPIC_API_KEY' },
  { name: 'openai', label: 'OpenAI (GPT)', envHint: 'OPENAI_API_KEY' },
  { name: 'gemini', label: 'Google (Gemini)', envHint: 'GEMINI_API_KEY' },
  { name: 'groq', label: 'Groq', envHint: 'GROQ_API_KEY' },
  { name: 'openrouter', label: 'OpenRouter', envHint: 'OPENROUTER_API_KEY' },
  { name: 'glm', label: '智谱AI (GLM)', envHint: 'GLM_API_KEY' },
  { name: 'copilot', label: 'GitHub Copilot', envHint: 'GITHUB_TOKEN' },
];

export function APIKeyConfigTab() {
  const { notifyConfigChanged } = useSettingsStore();
  const [keys, setKeys] = useState<Record<string, string>>({});
  const [hasKey, setHasKey] = useState<Record<string, boolean>>({});
  const [visible, setVisible] = useState<Record<string, boolean>>({});
  const [saved, setSaved] = useState<Record<string, boolean>>({});
  const [errorMsg, setErrorMsg] = useState<Record<string, string>>({});

  useEffect(() => {
    wails.GetConfig().then((cfg: any) => {
      const providers = cfg?.providers || {};
      const h: Record<string, boolean> = {};
      for (const p of PROVIDERS) {
        h[p.name] = providers[p.name]?.hasKey || false;
      }
      setHasKey(h);
    });
  }, []);

  async function handleSave(provider: string) {
    const apiKey = keys[provider];
    if (!apiKey) return;
    setErrorMsg((prev) => ({ ...prev, [provider]: '' }));
    try {
      await wails.SaveProviderAPIKey(provider, apiKey);
      setHasKey((prev) => ({ ...prev, [provider]: true }));
      setSaved((prev) => ({ ...prev, [provider]: true }));
      setKeys((prev) => ({ ...prev, [provider]: '' })); // Clear input after save
      setTimeout(() => setSaved((prev) => ({ ...prev, [provider]: false })), 2000);
      // Notify the app to re-initialize with the new provider config
      notifyConfigChanged();
    } catch (err) {
      setErrorMsg((prev) => ({ ...prev, [provider]: String(err) }));
    }
  }

  async function handleDelete(provider: string) {
    setErrorMsg((prev) => ({ ...prev, [provider]: '' }));
    try {
      await wails.SaveProviderAPIKey(provider, ''); // Empty key = delete
      setHasKey((prev) => ({ ...prev, [provider]: false }));
      setSaved((prev) => ({ ...prev, [provider]: true }));
      setTimeout(() => setSaved((prev) => ({ ...prev, [provider]: false })), 2000);
      // Notify the app to refresh model list (provider removed)
      notifyConfigChanged();
    } catch (err) {
      setErrorMsg((prev) => ({ ...prev, [provider]: String(err) }));
    }
  }

  return (
    <div className="space-y-3">
      <h3 className="text-sm font-medium text-foreground">API 密钥管理</h3>
      <p className="text-xs text-muted-foreground">
        配置各模型提供商的 API 密钥。密钥仅保存在本地配置文件中。
      </p>

      {PROVIDERS.map((p) => (
        <div key={p.name} className="p-3 rounded-lg border border-border space-y-2">
          {/* Provider header */}
          <div className="flex items-center gap-2">
            <span className="text-xs font-medium text-foreground flex-1">{p.label}</span>
            {hasKey[p.name] && (
              <span className="text-[10px] text-green-400 bg-green-400/10 px-1.5 py-0.5 rounded">
                已配置
              </span>
            )}
            <p className="text-[10px] text-muted-foreground">环境变量: {p.envHint}</p>
          </div>

          {/* API Key input + actions */}
          <div className="flex items-center gap-1.5">
            <div className="relative flex-1">
              <input
                type={visible[p.name] ? 'text' : 'password'}
                value={keys[p.name] || ''}
                onChange={(e) => setKeys((prev) => ({ ...prev, [p.name]: e.target.value }))}
                placeholder={hasKey[p.name] ? '输入新密钥以替换' : '输入 API Key'}
                className="w-full px-2.5 py-1.5 rounded-lg bg-muted text-xs text-foreground
                           placeholder:text-muted-foreground/50 focus:outline-none focus:ring-1
                           focus:ring-primary/50 border border-transparent focus:border-primary/30"
              />
              <button
                onClick={() => setVisible((prev) => ({ ...prev, [p.name]: !prev[p.name] }))}
                className="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              >
                {visible[p.name] ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
              </button>
            </div>

            {/* Save button */}
            <button
              onClick={() => handleSave(p.name)}
              disabled={!keys[p.name]}
              className="px-3 py-1.5 rounded-lg text-xs bg-primary text-white hover:opacity-90
                         disabled:opacity-30 transition-opacity"
            >
              {saved[p.name] ? <Check className="w-3 h-3" /> : '保存'}
            </button>

            {/* Delete button — only show when key is configured */}
            {hasKey[p.name] && (
              <button
                onClick={() => handleDelete(p.name)}
                className="px-2 py-1.5 rounded-lg text-xs border border-red-500/30 text-red-400
                           hover:bg-red-500/10 transition-colors"
                title="删除密钥"
              >
                <Trash2 className="w-3 h-3" />
              </button>
            )}
          </div>

          {errorMsg[p.name] && (
            <p className="text-[10px] text-red-400">{errorMsg[p.name]}</p>
          )}
        </div>
      ))}
    </div>
  );
}
