import { ChevronsRight } from 'lucide-react'
import type { ReactNode } from 'react'

/** Right-hand details column, like Drive's info pane. */
export function InfoPanel({ title, onClose, children }: { title: string; onClose?: () => void; children: ReactNode }) {
  return (
    <aside className="scroll-thin flex h-full w-80 shrink-0 flex-col overflow-y-auto border-l border-slate-200 bg-white">
      <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4">
        <h2 className="text-sm font-semibold text-slate-900">{title}</h2>
        {onClose && (
          <button type="button" onClick={onClose} title="Close" className="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700">
            <ChevronsRight className="size-4" />
          </button>
        )}
      </div>
      <div className="flex flex-col gap-5 p-5">{children}</div>
    </aside>
  )
}

/** Label/value rows under a small heading. */
export function PropertyList({ title, rows }: { title: string; rows: [string, ReactNode][] }) {
  return (
    <div>
      <h3 className="mb-2 text-sm font-semibold text-slate-900">{title}</h3>
      <dl className="space-y-2 text-xs">
        {rows.map(([label, value]) => (
          <div key={label} className="flex items-start justify-between gap-3">
            <dt className="text-slate-500">{label}</dt>
            <dd className="min-w-0 truncate text-right font-medium text-slate-800">{value}</dd>
          </div>
        ))}
      </dl>
    </div>
  )
}
