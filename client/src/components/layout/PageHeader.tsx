import { ChevronRight } from 'lucide-react'
import type { ReactNode } from 'react'

export interface Crumb {
  label: string
  icon?: ReactNode
  onClick?: () => void
}

interface Props {
  crumbs?: Crumb[]
  title: string
  subtitle?: string
  actions?: ReactNode
}

/** Breadcrumb trail, page title and the page's main actions. */
export function PageHeader({ crumbs = [], title, subtitle, actions }: Props) {
  return (
    <header className="mb-6">
      {crumbs.length > 0 && (
        <nav className="mb-3 flex flex-wrap items-center gap-1 text-xs text-slate-500">
          {crumbs.map((crumb, i) => (
            <span key={`${crumb.label}-${i}`} className="flex items-center gap-1">
              {i > 0 && <ChevronRight className="size-3 text-slate-300" />}
              <button type="button" onClick={crumb.onClick} disabled={!crumb.onClick}
                className="flex items-center gap-1 rounded px-1 py-0.5 hover:bg-slate-100 hover:text-slate-800 disabled:hover:bg-transparent">
                {crumb.icon}
                {crumb.label}
              </button>
            </span>
          ))}
        </nav>
      )}
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">{title}</h1>
          {subtitle && <p className="mt-1 text-sm text-slate-500">{subtitle}</p>}
        </div>
        {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
      </div>
    </header>
  )
}
