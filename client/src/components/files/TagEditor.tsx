import { Plus } from 'lucide-react'
import { useState, type FormEvent } from 'react'

const TAG_TONES = [
  'border-blue-200 bg-blue-50 text-blue-600',
  'border-slate-200 bg-white text-slate-600',
  'border-rose-200 bg-rose-50 text-rose-600',
  'border-emerald-200 bg-emerald-50 text-emerald-600',
  'border-violet-200 bg-violet-50 text-violet-600',
]

interface Props {
  tags: Record<string, string>
  busy: boolean
  /** Omitted when I cannot edit the file: the tags are shown read-only. */
  onAdd?: (key: string, value: string) => void
}

/** Custom metadata shown as coloured tags, with an inline form to add or update one. */
export function TagEditor({ tags, busy, onAdd }: Props) {
  const [key, setKey] = useState('')
  const [value, setValue] = useState('')

  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (!key.trim() || !onAdd) return
    onAdd(key.trim(), value)
    setKey('')
    setValue('')
  }

  const entries = Object.entries(tags)
  const input = 'h-8 min-w-0 flex-1 rounded-lg border border-slate-200 px-2 text-xs outline-none focus:border-blue-400'
  return (
    <div>
      <h3 className="mb-2 text-sm font-semibold text-slate-900">Tags</h3>
      <div className="mb-3 flex flex-wrap gap-1.5">
        {entries.length === 0 && <span className="text-xs text-slate-400">No custom metadata yet</span>}
        {entries.map(([k, v], i) => (
          <span key={k} title={`${k} = ${v}`}
            className={`inline-flex max-w-full items-center gap-1 rounded-md border px-1.5 py-0.5 text-[11px] font-medium ${TAG_TONES[i % TAG_TONES.length]}`}>
            <span className="size-1 rounded-full bg-current" />
            <span className="truncate">{k}: {v}</span>
          </span>
        ))}
      </div>
      {onAdd && <form onSubmit={submit} className="flex gap-1.5">
        <input className={input} placeholder="key" value={key} onChange={(e) => setKey(e.target.value)} />
        <input className={input} placeholder="value" value={value} onChange={(e) => setValue(e.target.value)} />
        <button type="submit" disabled={busy || !key.trim()} title="Add tag"
          className="rounded-lg bg-slate-900 px-2 text-white hover:bg-slate-700 disabled:bg-slate-300">
          <Plus className="size-3.5" />
        </button>
      </form>}
    </div>
  )
}
