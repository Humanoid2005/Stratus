import { CircleAlert, CircleCheck } from 'lucide-react'

interface Props {
  error?: string | null
  message?: string | null
}

/** Shows the last error or success message of an action, if any. */
export function Alert({ error, message }: Props) {
  if (!error && !message) return null
  const Icon = error ? CircleAlert : CircleCheck
  return (
    <p
      role={error ? 'alert' : 'status'}
      className={`flex items-start gap-2 rounded-lg px-3 py-2 text-sm ${
        error ? 'bg-rose-50 text-rose-700' : 'bg-emerald-50 text-emerald-700'
      }`}
    >
      <Icon className="mt-0.5 size-4 shrink-0" />
      <span>{error ?? message}</span>
    </p>
  )
}
