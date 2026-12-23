import { createContext, useContext } from 'react'
import type { Location } from '../components/files/LocationDialog'
import type { Choice } from '../components/ui/ChoiceDialog'

export interface ConfirmOptions {
  title: string
  message?: string
  confirmLabel?: string
  danger?: boolean
}

export interface PromptOptions {
  title: string
  label?: string
  placeholder?: string
  initialValue?: string
  confirmLabel?: string
}

export interface LocationOptions {
  title: string
  initial: Location
  confirmLabel?: string
}

export interface ChoiceOptions {
  title: string
  message?: string
  choices: Choice[]
  applyToAllLabel?: string
}

export interface DialogApi {
  /** Resolves true if the user confirms, false if they cancel. */
  confirm: (options: ConfirmOptions) => Promise<boolean>
  /** Resolves the trimmed text, or null if the user cancels or leaves it empty. */
  prompt: (options: PromptOptions) => Promise<string | null>
  /** Resolves the chosen bucket and folder, or null if the user cancels. */
  pickLocation: (options: LocationOptions) => Promise<Location | null>
  /** Resolves the chosen value (and the "apply to all" checkbox), or null if cancelled. */
  choose: (options: ChoiceOptions) => Promise<{ value: string; all: boolean } | null>
}

export const DialogContext = createContext<DialogApi | null>(null)

/** In-app replacement for window.confirm / window.prompt (which some browsers block), plus a location picker. */
export function useDialog(): DialogApi {
  const api = useContext(DialogContext)
  if (!api) throw new Error('useDialog must be used inside DialogProvider')
  return api
}
