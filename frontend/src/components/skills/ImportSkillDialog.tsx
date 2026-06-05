import { useState } from 'react'
import { X } from 'lucide-react'
import { useSkillStore } from '../../lib/store'

interface ImportSkillDialogProps {
  onClose: () => void
}

export function ImportSkillDialog({ onClose }: ImportSkillDialogProps) {
  const { importSkill } = useSkillStore()
  const [name, setName] = useState('')
  const [content, setContent] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleImport() {
    if (!name.trim() || !content.trim()) {
      setError('名称和内容均不能为空')
      return
    }
    if (/[/\\.]/.test(name)) {
      setError('名称不能包含 / \\ .')
      return
    }
    setLoading(true)
    setError(null)
    try {
      await importSkill(name.trim(), content)
      onClose()
    } catch (err) {
      setError(String(err))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60">
      <div className="w-[560px] bg-card border border-border rounded-xl shadow-xl flex flex-col">
        <div className="flex items-center justify-between px-5 py-4 border-b border-border">
          <h2 className="text-sm font-semibold text-foreground">导入 Skill</h2>
          <button onClick={onClose} className="text-muted-foreground hover:text-foreground">
            <X className="w-4 h-4" />
          </button>
        </div>
        <div className="p-5 flex flex-col gap-4">
          <div>
            <label className="block text-xs text-muted-foreground mb-1">Skill 名称（英文，无空格）</label>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. my-skill"
              className="w-full bg-background border border-border rounded-lg px-3 py-2 text-sm
                         text-foreground focus:outline-none focus:ring-1 focus:ring-primary/50"
            />
          </div>
          <div className="flex flex-col flex-1">
            <label className="block text-xs text-muted-foreground mb-1">SKILL.md 内容</label>
            <textarea
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder="粘贴 SKILL.md 的完整内容..."
              rows={12}
              className="w-full bg-background border border-border rounded-lg px-3 py-2 text-sm
                         text-foreground font-mono focus:outline-none focus:ring-1 focus:ring-primary/50
                         resize-none"
            />
          </div>
          {error && <p className="text-xs text-red-400">{error}</p>}
        </div>
        <div className="flex justify-end gap-2 px-5 py-4 border-t border-border">
          <button
            onClick={onClose}
            className="px-4 py-2 text-sm text-muted-foreground hover:text-foreground transition-colors"
          >
            取消
          </button>
          <button
            onClick={handleImport}
            disabled={loading}
            className="px-4 py-2 text-sm bg-primary text-primary-foreground rounded-lg
                       hover:bg-primary/90 disabled:opacity-50 transition-colors"
          >
            {loading ? '导入中...' : '导入'}
          </button>
        </div>
      </div>
    </div>
  )
}
