import { useEffect, useState } from 'react'
import { EventsOn } from '../wailsjs/runtime/runtime'
import {
  InitApp, IsFirstLaunch, MarkInitialized,
  ListSessions, CreateSession, DeleteSession,
  GetSessionMessages, SendMessage, CancelAgent,
  ListModels, UpdateModel,
  GrantPermission, GrantPermissionForSession, DenyPermission,
} from '../wailsjs/go/main/WailsApp'
import { useSessionStore, useMessageStore, useAgentStore, usePermissionStore, useFileStore, useSettingsStore } from './lib/store'
import { WelcomePage } from './components/welcome/WelcomePage'
import { AppShell } from './components/layout/AppShell'
import { Settings } from 'lucide-react'
import tianxuanLogo from '@/assets/logo.png'

export default function App() {
  const [loading, setLoading] = useState(true)
  const [isFirstLaunch, setIsFirstLaunch] = useState(false)
  const [initialized, setInitialized] = useState(false)
  const [notConfigured, setNotConfigured] = useState(false)

  const { load: loadSessions, upsertSession, removeSession, select, refreshSession, sessions, activeSessionId, isCreatingNew } = useSessionStore()
  const { load: loadMessages, upsertMessage } = useMessageStore()
  const { setBusy, loadModels, updateAgentState, setExplicitPhase, setActiveTools, resetAgentPhase } = useAgentStore()
  const { addPending } = usePermissionStore()
  const { upsertFile } = useFileStore()
  const { openSettings, registerConfigChangeCallback } = useSettingsStore()

  useEffect(() => {
    async function init() {
      try {
        // Initialize Go backend (returns JSON string with status)
        const resultStr = await InitApp() as string
        const result = JSON.parse(resultStr)

        if (!result.ready) {
          // No LLM provider configured — app started in partial mode
          setNotConfigured(true)
          setIsFirstLaunch(true) // Show welcome/config flow
          // Still load sessions so existing conversations appear in sidebar
          await loadSessions()
        } else {
          // Check first launch
          const first = await IsFirstLaunch()
          setIsFirstLaunch(first)

          if (!first) {
            await loadAppData()
          }
        }

        // Wire Wails events (works in both modes)
        EventsOn('session:created', (session: any) => upsertSession(session))
        EventsOn('session:updated', (session: any) => upsertSession(session))
        EventsOn('session:deleted', (session: any) => removeSession(session.id))

        EventsOn('message:created', (msg: any) => {
          upsertMessage(msg)
          inferPhaseFromMessage(msg)
        })
        EventsOn('message:updated', (msg: any) => {
          upsertMessage(msg)
          inferPhaseFromMessage(msg)
        })

        EventsOn('agent', (event: any) => {
          if (event.session_id) {
            setBusy(event.session_id, !event.done)
            updateAgentState(event.session_id, {
              type: event.type,
              progress: event.progress,
              error: event.error,
              done: event.done,
            })
          }
        })

        EventsOn('permission:created', (req: any) => addPending(req))
        EventsOn('history:created', (file: any) => upsertFile(file))
        EventsOn('history:updated', (file: any) => upsertFile(file))
      } catch (err) {
        console.error('Init failed:', err)
      } finally {
        setLoading(false)
      }
    }
    init()

    // Register callback for config changes (e.g. API key saved in Settings)
    registerConfigChangeCallback(handleConfigChanged)
  }, [])

  // Infer agent phase from streaming message updates
  function inferPhaseFromMessage(msg: any) {
    if (msg.role !== 'assistant' || !msg.session_id) return
    const parts = msg.parts || []
    const hasReasoning = parts.some((p: any) => p.type === 'reasoning' && p.data?.thinking?.length > 0)
    const hasText = parts.some((p: any) => p.type === 'text' && p.data?.text?.length > 0)
    const toolCalls = parts.filter((p: any) => p.type === 'tool_call')
    const hasFinish = parts.some((p: any) => p.type === 'finish')
    const finishPart = parts.find((p: any) => p.type === 'finish')
    const finishReason = finishPart?.data?.reason

    if (hasFinish) {
      // Don't overwrite error phase from agent events
      if (finishReason === 'error' || finishReason === 'canceled') {
        setExplicitPhase(msg.session_id, 'error')
      } else {
        setExplicitPhase(msg.session_id, 'complete')
      }
    } else if (toolCalls.some((tc: any) => !tc.data?.finished)) {
      const names = toolCalls.filter((tc: any) => !tc.data?.finished).map((tc: any) => tc.data?.name).filter(Boolean)
      setActiveTools(msg.session_id, names)
    } else if (hasText) {
      setExplicitPhase(msg.session_id, 'generating')
    } else if (hasReasoning) {
      setExplicitPhase(msg.session_id, 'thinking')
    }
  }

  // Auto-select first session (but not if user explicitly clicked "new session")
  useEffect(() => {
    if (sessions.length > 0 && !activeSessionId && !isCreatingNew) {
      select(sessions[0].id)
    }
  }, [sessions, activeSessionId, isCreatingNew])

  // Load messages when session changes
  useEffect(() => {
    if (activeSessionId) {
      loadMessages(activeSessionId)
      refreshSession(activeSessionId)
    }
  }, [activeSessionId])

  async function loadAppData() {
    await Promise.all([loadSessions(), loadModels()])
    setInitialized(true)
  }

  async function handleWelcomeComplete() {
    await MarkInitialized()
    setIsFirstLaunch(false)
    setNotConfigured(false)
    // Re-initialize the Go backend now that the user has saved an API key.
    // This recreates the CoderAgent with the new provider config.
    const resultStr = await InitApp() as string
    const result = JSON.parse(resultStr)
    if (result.ready) {
      await loadAppData()
    } else {
      // Still no provider (user skipped or key was empty) — load sessions at least
      await loadSessions()
    }
  }

  // Handle config changes from Settings page (e.g. API key saved/updated)
  async function handleConfigChanged() {
    try {
      const resultStr = await InitApp() as string
      const result = JSON.parse(resultStr)
      if (result.ready) {
        setNotConfigured(false)
        await loadAppData()
        if (!initialized) {
          setInitialized(true)
        }
      } else {
        // Still no valid provider — just refresh sessions
        await loadSessions()
      }
    } catch (err) {
      console.error('Config change re-init failed:', err)
    }
  }

  if (loading) {
    return (
      <div className="h-screen w-screen flex items-center justify-center bg-background">
        <div className="text-center space-y-4">
          <img src={tianxuanLogo} alt="天璇AutoAgent" className="w-16 h-16 rounded-2xl mx-auto shadow-lg shadow-blue-500/20" />
          <div className="w-8 h-8 border-2 border-primary border-t-transparent rounded-full animate-spin mx-auto" />
          <p className="text-sm text-muted-foreground">正在初始化天璇AutoAgent...</p>
        </div>
      </div>
    )
  }

  if (isFirstLaunch) {
    return <WelcomePage onComplete={handleWelcomeComplete} />
  }

  // Show banner if no provider configured but user skipped welcome
  if (notConfigured && !isFirstLaunch) {
    return (
      <div className="h-screen w-screen flex flex-col bg-background">
        <div className="bg-yellow-500/10 border-b border-yellow-500/30 px-4 py-2 flex items-center justify-center gap-2">
          <span className="text-xs text-yellow-400">尚未配置 AI 模型，请先设置 API Key</span>
          <button onClick={openSettings}
            className="flex items-center gap-1 px-3 py-1 bg-yellow-500/20 text-yellow-300 rounded text-xs hover:bg-yellow-500/30">
            <Settings className="w-3 h-3" />
            前往设置
          </button>
        </div>
        <AppShell />
      </div>
    )
  }

  return <AppShell />
}
