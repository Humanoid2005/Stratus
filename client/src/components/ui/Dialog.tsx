import { useState } from 'react'
import { Modal } from './Modal'
import { TextInput } from './TextInput'

interface Props {
  title: string
  message?: string
  /** Present for a prompt dialog: shows a text box. */
  input?: { label?: string; placeholder?: string; initialValue?: string }
  confirmLabel: string
  danger?: boolean
  /** ok is false when cancelled (button, Escape or clicking outside). */
  onClose: (text: string | null, ok: boolean) => void
}

/** Confirmation or single-field prompt. */
export function Dialog({ title, message, input, confirmLabel, danger = false, onClose }: Props) {
  const [text, setText] = useState(input?.initialValue ?? '')

  return (
    <Modal title={title} confirmLabel={confirmLabel} danger={danger} confirmDisabled={!!input && !text.trim()}
      focusConfirm={!input}
      onCancel={() => onClose(null, false)} onConfirm={() => onClose(text.trim(), true)}>
      {message && <p className="mt-1.5 text-sm text-slate-600">{message}</p>}
      {input && (
        <TextInput name="dialog-input" className="mt-4" label={input.label} placeholder={input.placeholder}
          value={text} autoFocus autoComplete="off" onFocus={(e) => e.target.select()}
          onChange={(e) => setText(e.target.value)} />
      )}
    </Modal>
  )
}
