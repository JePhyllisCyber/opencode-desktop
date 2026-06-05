import { useState, useEffect } from 'react';
import { useAgentStore } from '../../lib/store';

export function ModelConfigTab() {
  const { availableModels, currentModel, updateModel, error } = useAgentStore();
  const [selectedModel, setSelectedModel] = useState(currentModel?.id || '');
  const [saving, setSaving] = useState(false);
  const [saveSuccess, setSaveSuccess] = useState(false);

  useEffect(() => {
    if (currentModel) setSelectedModel(currentModel.id);
  }, [currentModel]);

  // Group models by provider
  const providers = availableModels.reduce((acc, m) => {
    const p = m.provider || 'other';
    if (!acc[p]) acc[p] = [];
    acc[p].push(m);
    return acc;
  }, {} as Record<string, typeof availableModels>);

  async function handleSave() {
    if (!selectedModel) return;
    setSaving(true);
    setSaveSuccess(false);
    try {
      await updateModel(selectedModel);
      setSaveSuccess(true);
      setTimeout(() => setSaveSuccess(false), 2000);
    } catch (err) {
      console.error('Failed to save model:', err);
    } finally {
      setSaving(false);
    }
  }

  // No models available
  if (availableModels.length === 0) {
    return (
      <div className="space-y-4">
        <h3 className="text-sm font-medium text-foreground">AI 编码助手模型</h3>
        <div className="rounded-lg border border-yellow-500/30 bg-yellow-500/5 p-4 text-center">
          <p className="text-xs text-yellow-400 mb-2">没有可用模型</p>
          <p className="text-xs text-muted-foreground mb-3">请先在「API 密钥」选项卡中配置至少一个提供商的密钥。</p>
          <p className="text-xs text-muted-foreground">← 点击上方「API 密钥」标签页配置</p>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <h3 className="text-sm font-medium text-foreground">AI 编码助手模型</h3>
      <p className="text-xs text-muted-foreground">
        选择 AI 代理使用的模型。切换后，新的对话将使用新模型。
      </p>

      {/* Current model indicator */}
      {currentModel && (
        <div className="px-3 py-2 rounded-lg bg-primary/5 border border-primary/20 text-xs">
          当前模型：<span className="text-primary font-medium">{currentModel.name}</span>
        </div>
      )}

      {/* Provider-grouped model selection */}
      {Object.entries(providers).map(([provider, models]) => (
        <div key={provider} className="space-y-1.5">
          <p className="text-xs font-medium text-muted-foreground uppercase">{provider}</p>
          <div className="grid grid-cols-2 gap-1.5">
            {models.map((m) => (
              <button
                key={m.id}
                onClick={() => setSelectedModel(m.id)}
                className={`text-left px-3 py-2 rounded-lg text-xs border transition-colors
                  ${selectedModel === m.id
                    ? 'border-primary bg-primary/10 text-primary'
                    : 'border-border hover:bg-muted text-foreground'
                  }`}
              >
                {m.name}
              </button>
            ))}
          </div>
        </div>
      ))}

      {error && (
        <p className="text-xs text-red-400">操作失败: {error}</p>
      )}

      <button
        onClick={handleSave}
        disabled={saving || !selectedModel || selectedModel === currentModel?.id}
        className="px-4 py-2 bg-primary text-white rounded-lg text-xs hover:opacity-90
                   disabled:opacity-40 transition-opacity"
      >
        {saving ? '保存中...' : saveSuccess ? '✓ 已保存' : '保存模型选择'}
      </button>
    </div>
  );
}
