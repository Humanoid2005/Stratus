import { useCallback, useMemo, useState, type ReactNode } from 'react'
import { LocationDialog, type Location } from '../components/files/LocationDialog'
import { ChoiceDialog } from '../components/ui/ChoiceDialog'
import { Dialog } from '../components/ui/Dialog'
import { DialogContext, type ChoiceOptions, type ConfirmOptions, type LocationOptions, type PromptOptions } from './dialogContext'

type Open =
  | { kind: 'confirm'; options: ConfirmOptions; resolve: (ok: boolean) => void }
  | { kind: 'prompt'; options: PromptOptions; resolve: (text: string | null) => void }
  | { kind: 'location'; options: LocationOptions; resolve: (location: Location | null) => void }
  | { kind: 'choice'; options: ChoiceOptions; resolve: (result: { value: string; all: boolean } | null) => void }

/** Shows one dialog at a time and resolves the caller's promise when it closes. */
export function DialogProvider({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState<Open | null>(null)

  const confirm = useCallback((options: ConfirmOptions) =>
    new Promise<boolean>((resolve) => setOpen({ kind: 'confirm', options, resolve })), [])

  const prompt = useCallback((options: PromptOptions) =>
    new Promise<string | null>((resolve) => setOpen({ kind: 'prompt', options, resolve })), [])

  const pickLocation = useCallback((options: LocationOptions) =>
    new Promise<Location | null>((resolve) => setOpen({ kind: 'location', options, resolve })), [])

  const choose = useCallback((options: ChoiceOptions) =>
    new Promise<{ value: string; all: boolean } | null>((resolve) => setOpen({ kind: 'choice', options, resolve })), [])

  const close = (text: string | null, ok: boolean) => {
    if (open?.kind === 'confirm') open.resolve(ok)
    else if (open?.kind === 'prompt') open.resolve(ok && text ? text : null)
    setOpen(null)
  }

  const value = useMemo(() => ({ confirm, prompt, pickLocation, choose }), [confirm, prompt, pickLocation, choose])
  return (
    <DialogContext.Provider value={value}>
      {children}
      {open?.kind === 'location' && (
        <LocationDialog title={open.options.title} initial={open.options.initial}
          confirmLabel={open.options.confirmLabel ?? 'Move'}
          onClose={(location) => { open.resolve(location); setOpen(null) }} />
      )}
      {open?.kind === 'choice' && (
        <ChoiceDialog {...open.options} onClose={(result) => { open.resolve(result); setOpen(null) }} />
      )}
      {(open?.kind === 'confirm' || open?.kind === 'prompt') && (
        <Dialog
          key={open.options.title}
          title={open.options.title}
          message={open.kind === 'confirm' ? open.options.message : undefined}
          input={open.kind === 'prompt'
            ? { label: open.options.label, placeholder: open.options.placeholder, initialValue: open.options.initialValue }
            : undefined}
          confirmLabel={open.options.confirmLabel ?? 'OK'}
          danger={open.kind === 'confirm' && open.options.danger}
          onClose={close}
        />
      )}
    </DialogContext.Provider>
  )
}
