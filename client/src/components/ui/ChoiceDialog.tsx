import { useState } from 'react'
import { Button } from './Button'
import { Modal } from './Modal'

export interface Choice {
  label: string
  value: string
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost'
}

interface Props {
  title: string
  message?: string
  choices: Choice[]
  /** Shows a "do this for the rest" checkbox with this label. */
  applyToAllLabel?: string
  /** null when cancelled; all is whether the checkbox was ticked. */
  onClose: (result: { value: string; all: boolean } | null) => void
}

/** A question with several answers, e.g. Replace / Keep both / Skip. */
export function ChoiceDialog({ title, message, choices, applyToAllLabel, onClose }: Props) {
  const [all, setAll] = useState(false)
  return (
    <Modal title={title} confirmLabel="" onCancel={() => onClose(null)} onConfirm={() => onClose({ value: choices[0].value, all })}
      footer={choices.map((choice, i) => (
        <Button key={choice.value} variant={choice.variant ?? (i === 0 ? 'primary' : 'secondary')} autoFocus={i === 0}
          onClick={() => onClose({ value: choice.value, all })}>
          {choice.label}
        </Button>
      ))}>
      {message && <p className="mt-1.5 text-sm text-slate-600">{message}</p>}
      {applyToAllLabel && (
        <label className="mt-4 flex items-center gap-2 text-sm text-slate-700">
          <input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} className="size-4 accent-slate-900" />
          {applyToAllLabel}
        </label>
      )}
    </Modal>
  )
}
