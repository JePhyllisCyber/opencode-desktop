import { useState, useEffect } from 'react';
import { Check, X, Plus, Trash2, Wifi } from 'lucide-react';
import * as wails from '../../../wailsjs/go/main/WailsApp';

interface ModelMapping {
  local: string;
  remote: string;
}

export function ProxyConfigTab() {
  const [enabled, setEnabled] = useState(false);
  const [baseURL, setBaseURL] = useState('');
  const [apiKey, setApiKey] = useState('');
  const [modelMap, setModelMap] = useState<ModelMapping[]>([{ local: '', remote: '' }]);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<{ success: boolean; latencyMs: number; modelCount: number; error?: string } | null>(null);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    wails.GetConfig().then((cfg: any) => {
      if (cfg?.proxy) {
        setEnabled(cfg.proxy.enabled || false);
        setBaseURL(cfg.proxy.baseURL || '');
        setApiKey(''); // Never pre-fill API key
        if (cfg.proxy.modelMap) {
          const entries = Object.entries(cfg.proxy.modelMap);
          if (entries.length > 0) {
            setModelMap(entries.map(([local, remote]) => ({ local, remote: String(remote) })));
          }
        }
      }
    });
  }, []);

  function addMapping() {
    setModelMap([...modelMap, { local: '', remote: '' }]);
  }

  function removeMapping(index: number) {
    setModelMap(modelMap.filter((_, i) => i !== index));
  }

  function updateMapping(index: number, field: 'local' | 'remote', value: string) {
    const updated = [...modelMap];
    updated[index] = { ...updated[index], [field]: value };
    setModelMap(updated);
  }

  async function testConnection() {
    if (!baseURL) return;
    setTesting(true);
    setTestResult(null);
    try {
      const result = await wails.TestProxyConnection(baseURL, apiKey) as any;
      setTestResult(result);
    } catch (err) {
      setTestResult({ success: false, latencyMs: 0, modelCount: 0, error: String(err) });
    } finally {
      setTesting(false);
    }
  }

  async function handleSave() {
    const mapObj: Record<string, string> = {};
    for (const m of modelMap) {
      if (m.local && m.remote) {
        mapObj[m.local] = m.remote;
      }
    }
    await wails.SaveProxyConfig(
      enabled,
      'openrouter-compatible',
      baseURL,
      apiKey,
      JSON.stringify(mapObj)
    );
    setSaved(true);
    setTimeout(() => setSaved(false), 2000);
  }

  return (
    <div className="space-y-4">
      <h3 className="text-sm font-medium text-foreground">代理接口 (OpenRouter 风格)</h3>
      <p className="text-xs text-muted-foreground">
        通过统一的代理网关转发请求到不同 LLM 提供商，支持动态切换模型。
      </p>

      {/* Enable toggle */}
      <label className="flex items-center gap-3 cursor-pointer">
        <div
          onClick={() => setEnabled(!enabled)}
          className={`w-9 h-5 rounded-full transition-colors relative
            ${enabled ? 'bg-primary' : 'bg-muted'}`}
        >
          <div className={`absolute top-0.5 w-4 h-4 rounded-full bg-white transition-transform
            ${enabled ? 'translate-x-4' : 'translate-x-0.5'}`} />
        </div>
        <span className="text-xs text-foreground">启用模型代理</span>
      </label>

      {enabled && (
        <>
          {/* Gateway URL */}
          <div>
            <label className="block text-xs font-medium text-muted-foreground mb-1.5">网关地址</label>
            <input
              value={baseURL}
              onChange={(e) => setBaseURL(e.target.value)}
              placeholder="https://openrouter.ai/api/v1"
              className="w-full px-3 py-2 rounded-lg bg-muted text-xs font-mono text-foreground
                         placeholder:text-muted-foreground/50 focus:outline-none focus:ring-1 focus:ring-primary/50"
            />
          </div>

          {/* API Key */}
          <div>
            <label className="block text-xs font-medium text-muted-foreground mb-1.5">认证密钥</label>
            <input
              type="password"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              placeholder="sk-or-..."
              className="w-full px-3 py-2 rounded-lg bg-muted text-xs text-foreground
                         placeholder:text-muted-foreground/50 focus:outline-none focus:ring-1 focus:ring-primary/50"
            />
          </div>

          {/* Model mapping */}
          <div>
            <label className="block text-xs font-medium text-muted-foreground mb-1.5">模型映射</label>
            <div className="space-y-1.5">
              {modelMap.map((m, i) => (
                <div key={i} className="flex items-center gap-1.5">
                  <input
                    value={m.local}
                    onChange={(e) => updateMapping(i, 'local', e.target.value)}
                    placeholder="本地模型 ID"
                    className="flex-1 px-2.5 py-1.5 rounded-lg bg-muted text-xs font-mono text-foreground
                               placeholder:text-muted-foreground/50 focus:outline-none focus:ring-1 focus:ring-primary/50"
                  />
                  <span className="text-muted-foreground text-xs">→</span>
                  <input
                    value={m.remote}
                    onChange={(e) => updateMapping(i, 'remote', e.target.value)}
                    placeholder="代理端模型 ID"
                    className="flex-1 px-2.5 py-1.5 rounded-lg bg-muted text-xs font-mono text-foreground
                               placeholder:text-muted-foreground/50 focus:outline-none focus:ring-1 focus:ring-primary/50"
                  />
                  <button
                    onClick={() => removeMapping(i)}
                    className="p-1.5 text-muted-foreground hover:text-red-400 transition-colors"
                  >
                    <Trash2 className="w-3 h-3" />
                  </button>
                </div>
              ))}
            </div>
            <button
              onClick={addMapping}
              className="flex items-center gap-1 mt-2 text-xs text-primary hover:opacity-80"
            >
              <Plus className="w-3 h-3" />
              添加映射
            </button>
          </div>

          {/* Test connection */}
          <div className="flex items-center gap-3">
            <button
              onClick={testConnection}
              disabled={testing || !baseURL}
              className="flex items-center gap-1.5 px-4 py-2 rounded-lg text-xs border border-border
                         hover:bg-muted disabled:opacity-40 transition-colors"
            >
              {testing ? (
                <div className="w-3 h-3 border border-primary border-t-transparent rounded-full animate-spin" />
              ) : (
                <Wifi className="w-3 h-3" />
              )}
              测试连接
            </button>

            {testResult && (
              <div className="flex items-center gap-2 text-xs">
                {testResult.success ? (
                  <>
                    <Check className="w-3.5 h-3.5 text-green-400" />
                    <span className="text-green-400">连接成功</span>
                    <span className="text-muted-foreground">{testResult.latencyMs}ms</span>
                    <span className="text-muted-foreground">{testResult.modelCount} 个模型</span>
                  </>
                ) : (
                  <>
                    <X className="w-3.5 h-3.5 text-red-400" />
                    <span className="text-red-400">{testResult.error}</span>
                  </>
                )}
              </div>
            )}
          </div>
        </>
      )}

      {/* Save — rendered unconditionally. When this button lived inside the
          {enabled && ...} block, toggling the proxy off hid it, so a saved
          proxy could never actually be disabled (the disabled state was never
          persisted). */}
      <div className="flex items-center gap-3">
        <button
          onClick={handleSave}
          className="px-4 py-2 bg-primary text-white rounded-lg text-xs hover:opacity-90 transition-opacity"
        >
          保存代理配置
        </button>
        {saved && (
          <span className="flex items-center gap-1 text-xs text-green-400">
            <Check className="w-3.5 h-3.5" />
            已保存
          </span>
        )}
      </div>
    </div>
  );
}
