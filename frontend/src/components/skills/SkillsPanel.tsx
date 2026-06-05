import { useEffect, useState } from 'react'
import { Plus, Zap, Trash2, ChevronDown, ChevronRight } from 'lucide-react'
import { useSkillStore, useSessionStore } from '../../lib/store'
import { ImportSkillDialog } from './ImportSkillDialog'
import { SendMessage } from '../../../wailsjs/go/main/WailsApp'

export function SkillsPanel() {
  const { skills, loading, error, fetchSkills, deleteSkill } = useSkillStore()
  const { activeSessionId } = useSessionStore()
  const [collapsed, setCollapsed] = useState(false)
  const [showImport, setShowImport] = useState(false)
  const [deletingName, setDeletingName] = useState<string | null>(null)

  useEffect(() => {
    fetchSkills()
  }, [])

  async function handleTrigger(name: string) {
    if (!activeSessionId) return
    try {
      await SendMessage(activeSessionId, `请使用 ${name} skill`)
    } catch (err) {
      console.error('Failed to trigger skill:', err)
    }
  }

  async function handleDelete(name: string) {
    setDeletingName(name)
    try {
      await deleteSkill(name)
    } finally {
      setDeletingName(null)
    }
  }

  return (
    <div className="border-t border-border">
      <button
        onClick={() => setCollapsed((c) => !c)}
        className="w-full flex items-center justify-between px-3 py-2.5 text-xs
                   text-muted-foreground hover:text-foreground transition-colors"
      >
        <span className="font-medium uppercase tracking-wider">Skills</span>
        <div className="flex items-center gap-1.5">
          {skills.length > 0 && (
            <span className="text-[10px] bg-muted rounded-full px-1.5 py-0.5">{skills.length}</span>
          )}
          {collapsed ? <ChevronRight className="w-3 h-3" /> : <ChevronDown className="w-3 h-3" />}
        </div>
      </button>

      {!collapsed && (
        <div className="px-2 pb-2">
          {loading ? (
            <p className="text-xs text-muted-foreground px-2 py-1">加载中...</p>
          ) : error ? (
            <p className="text-xs text-red-400 px-2 py-1">{error}</p>
          ) : skills.length === 0 ? (
            <p className="text-xs text-muted-foreground px-2 py-1">暂无 skill，点击 + 导入</p>
          ) : (
            <div className="space-y-0.5">
              {skills.map((sk) => (
                <div
                  key={sk.name}
                  className="group flex items-start gap-2 rounded-lg px-2 py-2
                             hover:bg-muted transition-colors"
                >
                  <div className="flex-1 min-w-0">
                    <p className="text-xs font-medium text-foreground truncate">{sk.name}</p>
                    {sk.description && (
                      <p className="text-[10px] text-muted-foreground truncate mt-0.5">
                        {sk.description}
                      </p>
                    )}
                  </div>
                  <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity shrink-0">
                    <button
                      onClick={() => handleTrigger(sk.name)}
                      title="触发此 skill"
                      disabled={!activeSessionId}
                      className="text-blue-400 hover:text-blue-300 disabled:opacity-40 transition-colors p-0.5"
                    >
                      <Zap className="w-3 h-3" />
                    </button>
                    <button
                      onClick={() => handleDelete(sk.name)}
                      title="删除此 skill"
                      disabled={deletingName === sk.name}
                      className="text-muted-foreground hover:text-red-400 disabled:opacity-40 transition-colors p-0.5"
                    >
                      <Trash2 className="w-3 h-3" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
          <button
            onClick={() => setShowImport(true)}
            className="mt-1 w-full flex items-center gap-2 px-2 py-1.5 text-xs
                       text-muted-foreground hover:text-foreground hover:bg-muted
                       rounded-lg transition-colors"
          >
            <Plus className="w-3 h-3" />
            导入 Skill
          </button>
        </div>
      )}

      {showImport && <ImportSkillDialog onClose={() => setShowImport(false)} />}
    </div>
  )
}
