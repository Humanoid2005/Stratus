import { UserPlus, X } from 'lucide-react'
import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { ApiError } from '../../api/http'
import type { Permission, ShareEntry } from '../../models/types'
import { Alert } from '../ui/Alert'
import { Avatar, Pill } from '../ui/Primitives'

interface Props {
  title: string
  options: Permission[]
  load: () => Promise<ShareEntry[]>
  share: (user: string, permission: Permission) => Promise<void>
  unshare: (userId: string) => Promise<void>
  /** Hint under the title, e.g. what each permission allows. */
  hint?: string
}

/**
 * "Share with people": who has access, plus a form to add someone by username or email.
 * Renders nothing when the caller is not allowed to manage sharing (403).
 */
export function SharePanel({ title, options, load, share, unshare, hint }: Props) {
  const [shares, setShares] = useState<ShareEntry[] | null>(null)
  const [allowed, setAllowed] = useState(true)
  const [user, setUser] = useState('')
  const [permission, setPermission] = useState<Permission>(options[0])
  const [error, setError] = useState<string | null>(null)
  const [message, setMessage] = useState<string | null>(null)

  const refresh = useCallback(() => {
    load().then(setShares).catch((e) => {
      if (e instanceof ApiError && e.status === 403) setAllowed(false)
      else setError(e instanceof Error ? e.message : String(e))
    })
  }, [load])

  useEffect(() => {
    refresh()
  }, [refresh])

  /** Runs an action and refreshes the list; returns whether it succeeded. */
  const attempt = async (action: () => Promise<void>, success: string) => {
    setError(null)
    setMessage(null)
    try {
      await action()
      setMessage(success)
      refresh()
      return true
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      return false
    }
  }

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    const target = user.trim()
    if (target && (await attempt(() => share(target, permission), `Shared with ${target} (${permission})`))) {
      setUser('')
    }
  }

  if (!allowed) return null
  const field = 'h-8 rounded-lg border border-slate-200 bg-white px-2 text-xs outline-none focus:border-blue-400'

  return (
    <div>
      <h3 className="text-sm font-semibold text-slate-900">{title}</h3>
      {hint && <p className="mt-0.5 mb-2 text-[11px] text-slate-500">{hint}</p>}
      <ul className="mb-3 space-y-2">
        {shares?.length === 0 && <li className="text-xs text-slate-400">Not shared with anyone yet</li>}
        {shares?.map((s) => (
          <li key={s.user_id} className="flex items-center gap-2">
            <Avatar name={s.username} size="sm" />
            <div className="min-w-0 flex-1">
              <p className="truncate text-xs font-medium text-slate-800">{s.username}</p>
              <p className="truncate text-[11px] text-slate-500">{s.email ?? ''}</p>
            </div>
            <Pill label={s.permission} />
            <button type="button" title={`Remove ${s.username}`} onClick={() => attempt(() => unshare(s.user_id), `Removed ${s.username}`)}
              className="rounded p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600">
              <X className="size-3.5" />
            </button>
          </li>
        ))}
      </ul>
      <form onSubmit={submit} className="flex gap-1.5">
        <input className={`${field} min-w-0 flex-1`} placeholder="Username or email" value={user}
          onChange={(e) => setUser(e.target.value)} />
        <select className={field} value={permission} onChange={(e) => setPermission(e.target.value as Permission)}>
          {options.map((o) => <option key={o}>{o}</option>)}
        </select>
        <button type="submit" title="Share" disabled={!user.trim()}
          className="rounded-lg bg-slate-900 px-2 text-white hover:bg-slate-700 disabled:bg-slate-300">
          <UserPlus className="size-3.5" />
        </button>
      </form>
      <div className="mt-2"><Alert error={error} message={message} /></div>
    </div>
  )
}
