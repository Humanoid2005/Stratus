import type { ReactNode } from 'react'

/** Scrollable page content with an optional right-hand info panel. */
export function PageBody({ children, side }: { children: ReactNode; side?: ReactNode }) {
  return (
    <div className="flex min-w-0 flex-1">
      <main className="scroll-thin min-w-0 flex-1 overflow-y-auto px-8 py-7">{children}</main>
      {side}
    </div>
  )
}
