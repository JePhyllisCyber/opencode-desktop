import { useState, useEffect } from 'react';
import { CheckCircle, ArrowRight, ArrowLeft, Globe, Bot, Settings } from 'lucide-react';
import tianxuanLogo from '@/assets/logo.png';
import * as wails from '../../../wailsjs/go/main/WailsApp';

interface WelcomePageProps {
  onComplete: () => void;
}

interface ModelOption {
  id: string;
  name: string;
}

// Static provider→models mapping for the welcome page (avoids extra API calls)
const PROVIDER_MODELS: Record<string, ModelOption[]> = {
  anthropic: [
    { id: 'claude-4-sonnet', name: 'Claude 4 Sonnet' },
    { id: 'claude-4-opus', name: 'Claude 4 Opus' },
    { id: 'claude-3.7-sonnet', name: 'Claude 3.7 Sonnet' },
    { id: 'claude-3.5-sonnet', name: 'Claude 3.5 Sonnet' },
    { id: 'claude-3.5-haiku', name: 'Claude 3.5 Haiku' },
  ],
  openai: [
    { id: 'gpt-4.1', name: 'GPT-4.1' },
    { id: 'gpt-4.1-mini', name: 'GPT-4.1 Mini' },
    { id: 'gpt-4.1-nano', name: 'GPT-4.1 Nano' },
    { id: 'o3', name: 'O3' },
    { id: 'o4-mini', name: 'O4 Mini' },
  ],
  gemini: [
    { id: 'gemini-2.5', name: 'Gemini 2.5 Pro' },
    { id: 'gemini-2.5-flash', name: 'Gemini 2.5 Flash' },
    { id: 'gemini-2.0-flash', name: 'Gemini 2.0 Flash' },
  ],
  groq: [
    { id: 'qwen-qwq', name: 'Qwen QwQ' },
    { id: 'meta-llama/llama-4-scout-17b-16e-instruct', name: 'Llama 4 Scout' },
    { id: 'llama-3.3-70b-versatile', name: 'Llama 3.3 70B' },
  ],
  openrouter: [
    { id: 'openrouter.claude-3.7-sonnet', name: 'Claude 3.7 Sonnet' },
    { id: 'openrouter.gpt-4.1', name: 'GPT-4.1' },
    { id: 'openrouter.gemini-2.5-flash', name: 'Gemini 2.5 Flash' },
    { id: 'openrouter.deepseek-r1-free', name: 'DeepSeek R1 (Free)' },
  ],
  glm: [
    { id: 'glm-5.1', name: 'GLM-5.1' },
    { id: 'glm-4-plus', name: 'GLM-4 Plus' },
    { id: 'glm-4-flash', name: 'GLM-4 Flash' },
    { id: 'glm-4-long', name: 'GLM-4 Long' },
  ],
};

const PROVIDERS = [
  { value: 'anthropic', label: 'Anthropic (Claude)' },
  { value: 'openai', label: 'OpenAI (GPT)' },
  { value: 'gemini', label: 'Google (Gemini)' },
  { value: 'groq', label: 'Groq' },
  { value: 'openrouter', label: 'OpenRouter' },
  { value: 'glm', label: '智谱AI (GLM)' },
];

type Step = 'welcome' | 'config' | 'done';

export function WelcomePage({ onComplete }: WelcomePageProps) {
  const [step, setStep] = useState<Step>('welcome');
  const [apiKey, setApiKey] = useState('');
  const [provider, setProvider] = useState('anthropic');
  const [selectedModel, setSelectedModel] = useState('claude-4-sonnet');
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);

  // When provider changes, select the first model for that provider
  useEffect(() => {
    const models = PROVIDER_MODELS[provider];
    if (models && models.length > 0) {
      setSelectedModel(models[0].id);
    }
  }, [provider]);

  async function handleNextFromConfig() {
    if (!apiKey.trim()) {
      setStep('done');
      return;
    }
    setSaving(true);
    setSaveError(null);
    try {
      await wails.SaveProviderAPIKey(provider, apiKey.trim());
      // Also set the selected model as the coder agent model
      if (selectedModel) {
        await wails.UpdateModel(selectedModel);
      }
      setStep('done');
    } catch (err) {
      setSaveError(String(err));
    } finally {
      setSaving(false);
    }
  }

  const currentModels = PROVIDER_MODELS[provider] || [];

  return (
    <div className="h-screen w-screen flex items-center justify-center bg-gradient-to-br from-slate-900 via-blue-950 to-slate-900">
      <div className="w-full max-w-lg px-6">

        {step === 'welcome' && (
          <div className="text-center space-y-8 animate-fade-in">
            <div className="flex justify-center">
              <img src={tianxuanLogo} alt="天璇AutoAgent" className="w-28 h-28 rounded-2xl shadow-2xl shadow-blue-500/20" />
            </div>
            <div>
              <h1 className="text-3xl font-bold text-white mb-2">欢迎使用天璇AutoAgent编程系统!</h1>
              <p className="text-base text-slate-400">AI 驱动的低代码应用开发工具链</p>
            </div>
            <div className="grid grid-cols-3 gap-3 text-center">
              <div className="p-3 rounded-xl bg-white/5 backdrop-blur border border-white/10">
                <Bot className="w-7 h-7 mx-auto mb-1.5 text-blue-400" />
                <p className="text-xs text-slate-300">多模型 AI 助手</p>
              </div>
              <div className="p-3 rounded-xl bg-white/5 backdrop-blur border border-white/10">
                <Globe className="w-7 h-7 mx-auto mb-1.5 text-green-400" />
                <p className="text-xs text-slate-300">支持本地模型</p>
              </div>
              <div className="p-3 rounded-xl bg-white/5 backdrop-blur border border-white/10">
                <Settings className="w-7 h-7 mx-auto mb-1.5 text-purple-400" />
                <p className="text-xs text-slate-300">可视化配置</p>
              </div>
            </div>
            <div className="space-y-2.5 pt-2">
              <button
                onClick={() => setStep('config')}
                className="w-full py-3 px-6 bg-blue-600 hover:bg-blue-500 text-white rounded-lg
                           font-medium transition-colors flex items-center justify-center gap-2"
              >
                开始配置
                <ArrowRight className="w-4 h-4" />
              </button>
              <button
                onClick={onComplete}
                className="w-full py-3 px-6 bg-transparent hover:bg-white/10 text-slate-400
                           rounded-lg font-medium transition-colors"
              >
                跳过，稍后配置
              </button>
            </div>
          </div>
        )}

        {step === 'config' && (
          <div className="space-y-5 animate-fade-in">
            <div className="text-center">
              <h2 className="text-xl font-bold text-white mb-1">配置 AI 模型</h2>
              <p className="text-sm text-slate-400">选择提供商、模型并输入 API Key</p>
            </div>

            <div className="space-y-4 bg-white/5 backdrop-blur rounded-xl p-5 border border-white/10">
              {/* Provider select */}
              <div>
                <label className="block text-xs font-medium text-slate-400 mb-1.5">1. 选择模型提供商</label>
                <select
                  value={provider}
                  onChange={(e) => setProvider(e.target.value)}
                  className="w-full px-3 py-2.5 rounded-lg bg-slate-800 text-white text-sm border border-slate-700
                             focus:outline-none focus:ring-1 focus:ring-blue-500"
                >
                  {PROVIDERS.map((p) => (
                    <option key={p.value} value={p.value}>{p.label}</option>
                  ))}
                </select>
              </div>

              {/* Model select */}
              {currentModels.length > 0 && (
                <div>
                  <label className="block text-xs font-medium text-slate-400 mb-1.5">2. 选择具体模型</label>
                  <div className="grid grid-cols-2 gap-1.5">
                    {currentModels.map((m) => (
                      <button
                        key={m.id}
                        onClick={() => setSelectedModel(m.id)}
                        className={`text-left px-3 py-2 rounded-lg text-xs border transition-colors
                          ${selectedModel === m.id
                            ? 'border-blue-500 bg-blue-500/15 text-blue-300'
                            : 'border-slate-700 bg-slate-800 text-slate-300 hover:bg-slate-700'
                          }`}
                      >
                        {m.name}
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {/* API Key input */}
              <div>
                <label className="block text-xs font-medium text-slate-400 mb-1.5">
                  {currentModels.length > 0 ? '3.' : '2.'} 输入 API Key
                </label>
                <input
                  type="password"
                  value={apiKey}
                  onChange={(e) => setApiKey(e.target.value)}
                  placeholder="sk-..."
                  className="w-full px-3 py-2.5 rounded-lg bg-slate-800 text-white text-sm border border-slate-700
                             placeholder:text-slate-600 focus:outline-none focus:ring-1 focus:ring-blue-500"
                />
              </div>

              <p className="text-xs text-slate-500">
                API Key 仅存储在本地配置文件中，不会上传到任何服务器
              </p>

              {saveError && (
                <p className="text-xs text-red-400">保存失败: {saveError}</p>
              )}
            </div>

            <div className="flex gap-3">
              <button
                onClick={() => setStep('welcome')}
                className="flex-1 py-3 px-6 bg-transparent hover:bg-white/10 text-slate-400
                           rounded-lg font-medium transition-colors flex items-center justify-center gap-2"
              >
                <ArrowLeft className="w-4 h-4" />
                上一步
              </button>
              <button
                onClick={handleNextFromConfig}
                disabled={saving}
                className="flex-1 py-3 px-6 bg-blue-600 hover:bg-blue-500 text-white rounded-lg
                           font-medium transition-colors flex items-center justify-center gap-2
                           disabled:opacity-50"
              >
                {saving ? '保存中...' : '下一步'}
                {!saving && <ArrowRight className="w-4 h-4" />}
              </button>
            </div>
          </div>
        )}

        {step === 'done' && (
          <div className="text-center space-y-6 animate-fade-in">
            <CheckCircle className="w-16 h-16 mx-auto text-green-400" />
            <div>
              <h2 className="text-xl font-bold text-white mb-1">配置完成!</h2>
              <p className="text-sm text-slate-400">一切就绪，开始你的 AI 编程之旅</p>
            </div>
            <button
              onClick={onComplete}
              className="w-full py-3 px-6 bg-blue-600 hover:bg-blue-500 text-white rounded-lg
                         font-medium transition-colors"
            >
              开始使用
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
