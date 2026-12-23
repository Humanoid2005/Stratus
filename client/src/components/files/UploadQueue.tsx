import { CircleAlert, CircleCheck, CircleMinus, Loader2, X } from 'lucide-react'
import type { UploadItem } from '../../hooks/useUploads'
import { baseName } from '../../utils/files'
import { formatBytes } from '../../utils/format'
import { ProgressBar } from '../ui/Primitives'

/** Floating panel in the bottom-right corner showing upload progress. */
export function UploadQueue({ items, onClear }: { items: UploadItem[]; onClear: () => void }) {
  if (items.length === 0) return null
  const active = items.filter((i) => i.status === 'uploading').length
  return (
    <div className="fixed right-6 bottom-6 z-40 w-80 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl">
      <div className="flex items-center justify-between bg-slate-900 px-4 py-2.5 text-sm text-white">
        <span>{active > 0 ? `Uploading ${active} item${active > 1 ? 's' : ''}` : 'Uploads complete'}</span>
        {active === 0 && (
          <button type="button" onClick={onClear} className="rounded p-0.5 hover:bg-white/10" title="Close">
            <X className="size-4" />
          </button>
        )}
      </div>
      <ul className="scroll-thin max-h-64 divide-y divide-slate-100 overflow-y-auto">
        {items.map((item) => (
          <li key={item.id} className="px-4 py-2.5">
            <div className="flex items-center gap-2 text-sm">
              {item.status === 'uploading' && <Loader2 className="size-4 animate-spin text-blue-500" />}
              {item.status === 'done' && <CircleCheck className="size-4 text-emerald-500" />}
              {item.status === 'error' && <CircleAlert className="size-4 text-rose-500" />}
              {item.status === 'skipped' && <CircleMinus className="size-4 text-slate-400" />}
              <span className="min-w-0 flex-1 truncate text-slate-800" title={item.name}>{baseName(item.name)}</span>
              <span className="text-xs text-slate-400">{item.status === 'skipped' ? 'Skipped' : formatBytes(item.size)}</span>
            </div>
            {item.status === 'uploading' && <div className="mt-2"><ProgressBar value={item.progress * 100} /></div>}
            {item.error && <p className="mt-1 text-xs text-rose-600">{item.error}</p>}
          </li>
        ))}
      </ul>
    </div>
  )
}
