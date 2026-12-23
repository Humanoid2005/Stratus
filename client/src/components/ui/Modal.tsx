import { useEffect, type FormEvent, type ReactNode } from 'react'
import { Button } from './Button'

interface Props {
  title: string
  confirmLabel: string
  danger?: boolean
  confirmDisabled?: boolean
  /** Focus the confirm button (for dialogs without a text box), so Enter confirms. */
  focusConfirm?: boolean
  /** Replaces the Cancel / confirm buttons (e.g. a dialog with several choices). */
  footer?: ReactNode
  onCancel: () => void
  onConfirm: () => void
  children?: ReactNode
}

/** Centered modal form with Cancel / confirm buttons. Escape or a click outside cancels. */
export function Modal({ title, confirmLabel, danger = false, confirmDisabled = false, focusConfirm = false, footer, onCancel,
  onConfirm, children }: Props) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onCancel()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onCancel])

  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (!confirmDisabled) onConfirm()
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/30 p-4 backdrop-blur-sm"
      onMouseDown={(e) => e.target === e.currentTarget && onCancel()}>
      <form role="dialog" aria-modal="true" aria-label={title} onSubmit={submit}
        className="w-full max-w-sm rounded-2xl border border-slate-200 bg-white p-5 shadow-xl">
        <h2 className="text-base font-semibold text-slate-900">{title}</h2>
        {children}
        <div className="mt-5 flex flex-wrap justify-end gap-2">
          {footer ?? (
            <>
              <Button variant="ghost" onClick={onCancel}>Cancel</Button>
              <Button type="submit" variant={danger ? 'danger' : 'primary'} autoFocus={focusConfirm}
                disabled={confirmDisabled}>
                {confirmLabel}
              </Button>
            </>
          )}
        </div>
      </form>
    </div>
  )
}
