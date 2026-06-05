import { useState } from 'react';
import { Search, Zap } from 'lucide-react';
import * as wails from '../../../wailsjs/go/main/WailsApp';

interface DiscoveredModel {
  id: string;
  name: string;
  contextLength: number;
  state: string;
}

const PRESETS = [
  { name: 'LM Studio', url: 'http://localhost:1234' },
  { name: 'Ollama', url: 'http://localhost:11434' },
  { name: '自定义', url: '' },
];

export function LocalModelTab() {
  const [endpoint, setEndpoint] = useState('http://localhost:1234');
  const [scanning, setScanning] = useState(false);
  const [models, setModels] = useState<DiscoveredModel[]>([]);
  const [error, setError] = useState<string | null>(null);

  async function scan() {
    if (!endpoint) return;
    setScanning(true);
    setError(null);
    setModels([]);
    try {
      const result = await wails.DiscoverLocalModels(endpoint) as DiscoveredModel[];
      if (result && result.length > 0) {
        setModels(result);
      } else {
        setError('未发现可用模型。请确认服务已启动且端点地址正确。');
      }
    } catch (err) {
      setError(String(err));
    } finally {
      setScanning(false);
    }
  }

  async function selectModel(modelId: string) {
    try {
      await wails.SetLocalEndpoint(endpoint);
      // The model becomes available as "local.<modelId>" after endpoint is set
      setError(null);
    } catch (err) {
      setError(String(err));
    }
  }

  return (
    <div className="space-y-4">
      <h3 className="text-sm font-medium text-foreground">本地模型服务</h3>
      <p className="text-xs text-muted-foreground">
        扫描本地运行的模型服务（LM Studio、Ollama 等），发现可直接使用的本地模型。
      </p>

      {/* Preset buttons */}
      <div className="flex gap-2">
        {PRESETS.map((p) => (
          <button
            key={p.name}
            onClick={() => {
              if (p.url) setEndpoint(p.url);
            }}
            className={`px-3 py-1.5 text-xs rounded-lg border transition-colors
              ${endpoint === p.url
                ? 'border-primary bg-primary/10 text-primary'
                : 'border-border hover:bg-muted text-foreground'
              }`}
          >
            {p.name}
          </button>
        ))}
      </div>

      {/* Endpoint input + scan */}
      <div className="flex gap-2">
        <input
          value={endpoint}
          onChange={(e) => setEndpoint(e.target.value)}
          placeholder="http://localhost:1234"
          className="flex-1 px-3 py-2 rounded-lg bg-muted text-xs font-mono text-foreground
                     placeholder:text-muted-foreground/50 focus:outline-none focus:ring-1 focus:ring-primary/50"
        />
        <button
          onClick={scan}
          disabled={scanning || !endpoint}
          className="flex items-center gap-1.5 px-4 py-2 rounded-lg bg-primary text-white text-xs
                     hover:opacity-90 disabled:opacity-40 transition-opacity"
        >
          {scanning ? (
            <div className="w-3 h-3 border border-white border-t-transparent rounded-full animate-spin" />
          ) : (
            <Search className="w-3 h-3" />
          )}
          {scanning ? '扫描中...' : '扫描'}
        </button>
      </div>

      {/* Error */}
      {error && (
        <p className="text-xs text-red-400 bg-red-400/10 px-3 py-2 rounded-lg">{error}</p>
      )}

      {/* Discovered models */}
      {models.length > 0 && (
        <div className="space-y-2">
          <p className="text-xs font-medium text-muted-foreground">
            发现 {models.length} 个模型
          </p>
          {models.map((m) => (
            <div
              key={m.id}
              className="flex items-center justify-between p-3 rounded-lg border border-border"
            >
              <div>
                <p className="text-xs font-medium text-foreground">{m.name}</p>
                <p className="text-[10px] text-muted-foreground mt-0.5">
                  {m.contextLength.toLocaleString()} tokens 上下文
                  {m.state === 'loaded' && (
                    <span className="ml-2 text-green-400">● 已加载</span>
                  )}
                </p>
              </div>
              <button
                onClick={() => selectModel(m.id)}
                className="flex items-center gap-1 px-3 py-1.5 text-xs rounded-lg
                           bg-blue-600 text-white hover:opacity-90 transition-opacity"
              >
                <Zap className="w-3 h-3" />
                使用
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
