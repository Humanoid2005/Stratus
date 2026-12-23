import type { ReactNode } from 'react'

interface Props {
  title: string
  subtitle: string
  footer: string
  selected?: boolean
  badge?: ReactNode
  onClick?: () => void
  onOpen?: () => void
}

/**
 * A folder-shaped card: a tab on top, a sheet of paper peeking out and a soft body.
 * The selected card turns blue. Click selects; double-click (or Enter) opens.
 */
export function FolderCard({ title, subtitle, footer, selected = false, badge, onClick, onOpen }: Props) {
  const body = selected
    ? 'from-sky-300 via-blue-400 to-blue-500 text-white shadow-blue-200'
    : 'from-white to-slate-100 text-slate-900 shadow-slate-200 group-hover:to-slate-50'
  const tab = selected ? 'bg-sky-300' : 'bg-slate-100 group-hover:bg-slate-50'
  const muted = selected ? 'text-blue-50' : 'text-slate-500'

  return (
    <button type="button" onClick={onClick} onDoubleClick={onOpen}
      onKeyDown={(e) => e.key === 'Enter' && onOpen?.()}
      className="group relative block w-full pt-5 text-left outline-none focus-visible:ring-4 focus-visible:ring-blue-200 rounded-2xl">
      <span className={`absolute top-2 left-0 h-6 w-2/5 rounded-t-xl transition-colors ${tab}`} />
      <span className={`absolute top-0 right-4 left-6 h-16 rounded-lg border shadow-sm transition-transform group-hover:-translate-y-1 ${
        selected ? 'border-white/40 bg-white/90' : 'border-slate-200 bg-white'
      }`} />
      <span className={`relative flex h-36 flex-col justify-end rounded-2xl rounded-tl-none bg-gradient-to-b p-4 shadow-lg transition-all ${body}`}>
        {badge && <span className="absolute top-3 right-3">{badge}</span>}
        <span className="truncate text-[15px] font-semibold">{title}</span>
        <span className={`mt-0.5 text-xs ${muted}`}>{subtitle}</span>
        <span className={`mt-3 text-[11px] ${muted}`}>{footer}</span>
      </span>
    </button>
  )
}
