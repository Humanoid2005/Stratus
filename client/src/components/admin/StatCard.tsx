import type { ReactNode } from 'react'
import { Panel } from '../ui/Primitives'

interface Props {
  icon: ReactNode
  label: string
  value: string
  hint?: string
  accent?: string
}

/** One headline number with an icon and a short explanation. */
export function StatCard({ icon, label, value, hint, accent = 'from-sky-400 to-blue-600' }: Props) {
  return (
    <Panel className="p-5">
      <div className="flex items-center justify-between">
        <p className="text-xs font-medium text-slate-500">{label}</p>
        <span className={`flex size-8 items-center justify-center rounded-lg bg-gradient-to-br text-white ${accent}`}>{icon}</span>
      </div>
      <p className="mt-3 text-2xl font-semibold tracking-tight text-slate-900">{value}</p>
      {hint && <p className="mt-1 text-xs text-slate-500">{hint}</p>}
    </Panel>
  )
}
