import type { ReactNode } from 'react'
import { statusTone, type Tone } from '../../utils/status'

/** White rounded surface used for every content block. */
export function Panel({ children, className = '' }: { children: ReactNode; className?: string }) {
  return <section className={`rounded-2xl border border-slate-200/80 bg-white shadow-sm ${className}`}>{children}</section>
}

export function SectionTitle({ title, action }: { title: string; action?: ReactNode }) {
  return (
    <div className="mb-3 flex items-center justify-between">
      <h2 className="text-sm font-semibold text-slate-900">{title}</h2>
      {action}
    </div>
  )
}

const PILL_TONES: Record<Tone, string> = {
  blue: 'border-blue-200 bg-blue-50 text-blue-600',
  green: 'border-emerald-200 bg-emerald-50 text-emerald-600',
  red: 'border-rose-200 bg-rose-50 text-rose-600',
  amber: 'border-amber-200 bg-amber-50 text-amber-600',
  slate: 'border-slate-200 bg-white text-slate-600',
}

/** Small "• Label" status pill; the tone defaults to the colour for that status. */
export function Pill({ label, tone = statusTone(label) }: { label: string; tone?: Tone }) {
  return (
    <span className={`inline-flex items-center gap-1 rounded-md border px-1.5 py-0.5 text-[11px] font-medium ${PILL_TONES[tone]}`}>
      <span className="size-1 rounded-full bg-current" />
      {label}
    </span>
  )
}

export function ProgressBar({ value, color = 'bg-blue-500' }: { value: number; color?: string }) {
  return (
    <div className="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
      <div className={`h-full rounded-full transition-all duration-500 ${color}`} style={{ width: `${Math.max(2, value)}%` }} />
    </div>
  )
}

export function Avatar({ name, size = 'md' }: { name: string; size?: 'sm' | 'md' }) {
  const hue = [...name].reduce((sum, ch) => sum + ch.charCodeAt(0), 0) % 360
  const dims = size === 'sm' ? 'size-7 text-[10px]' : 'size-9 text-xs'
  return (
    <span className={`inline-flex shrink-0 items-center justify-center rounded-full font-semibold text-white ${dims}`}
      style={{ background: `linear-gradient(135deg, hsl(${hue} 70% 60%), hsl(${(hue + 40) % 360} 70% 50%))` }}>
      {name.slice(0, 2).toUpperCase()}
    </span>
  )
}

export function EmptyState({ icon, title, hint }: { icon: ReactNode; title: string; hint?: string }) {
  return (
    <div className="flex flex-col items-center justify-center gap-2 py-12 text-center">
      <div className="rounded-2xl bg-slate-50 p-4 text-slate-400">{icon}</div>
      <p className="text-sm font-medium text-slate-700">{title}</p>
      {hint && <p className="max-w-xs text-xs text-slate-500">{hint}</p>}
    </div>
  )
}
