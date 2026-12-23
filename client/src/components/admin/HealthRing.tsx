import type { SystemStatus } from '../../models/types'
import { Panel } from '../ui/Primitives'

const RADIUS = 44
const CIRCUMFERENCE = 2 * Math.PI * RADIUS

/** Ring showing the share of chunks that have the full replication factor of healthy copies. */
export function HealthRing({ status }: { status: SystemStatus }) {
  const total = status.total_chunks
  const healthy = Math.max(0, total - status.under_replicated_chunks)
  const ratio = total === 0 ? 1 : healthy / total
  const color = ratio === 1 ? '#10b981' : ratio > 0.8 ? '#f59e0b' : '#f43f5e'

  return (
    <Panel className="flex items-center gap-5 p-5">
      <svg viewBox="0 0 110 110" className="size-28 shrink-0 -rotate-90" role="img"
        aria-label={`${Math.round(ratio * 100)}% of chunks fully replicated`}>
        <circle cx="55" cy="55" r={RADIUS} fill="none" stroke="#f1f5f9" strokeWidth="10" />
        <circle cx="55" cy="55" r={RADIUS} fill="none" stroke={color} strokeWidth="10" strokeLinecap="round"
          strokeDasharray={CIRCUMFERENCE} strokeDashoffset={CIRCUMFERENCE * (1 - ratio)}
          style={{ transition: 'stroke-dashoffset 0.6s ease, stroke 0.6s ease' }} />
        <text x="55" y="55" transform="rotate(90 55 55)" textAnchor="middle" dominantBaseline="central"
          className="fill-slate-900 text-[22px] font-semibold">{Math.round(ratio * 100)}%</text>
      </svg>
      <div>
        <p className="text-xs font-medium tracking-wide text-slate-500 uppercase">Replication health</p>
        <p className="mt-1 text-sm text-slate-700">
          <span className="font-semibold text-slate-900">{healthy}</span> of {total} chunks have {status.replication_factor} healthy copies
        </p>
        <p className="mt-2 text-xs text-slate-500">Replication factor {status.replication_factor} · 1 MB chunks</p>
      </div>
    </Panel>
  )
}
