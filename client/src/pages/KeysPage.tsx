import { Copy, KeyRound, Plus, ShieldOff } from 'lucide-react'
import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { authApi } from '../api/authApi'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { Button } from '../components/ui/Button'
import { EmptyState, Panel, Pill, SectionTitle } from '../components/ui/Primitives'
import { TextInput } from '../components/ui/TextInput'
import { useDialog } from '../context/dialogContext'
import { useAction } from '../hooks/useAction'
import type { ApiKeyCreated, ApiKeyInfo } from '../models/types'
import { formatDateTime } from '../utils/format'

/**
 * API keys for scripts and tools. None exist until the user creates one here; the web app itself
 * uses the login session.
 */
export function KeysPage() {
  const action = useAction()
  const dialog = useDialog()
  const [keys, setKeys] = useState<ApiKeyInfo[]>([])
  const [password, setPassword] = useState('')
  const [created, setCreated] = useState<ApiKeyCreated | null>(null)
  const { run } = action

  const load = useCallback(() => run(async () => setKeys(await authApi.listKeys())), [run])
  useEffect(() => {
    load()
  }, [load])

  const create = async (event: FormEvent) => {
    event.preventDefault()
    const key = await run(() => authApi.createKey(password), 'Key created')
    if (key) {
      setCreated(key)
      setPassword('')
      load()
    }
  }

  const revoke = async (keyId: string) => {
    if (!(await dialog.confirm({ title: 'Revoke this key?', message: 'Requests using it are rejected immediately.',
      danger: true, confirmLabel: 'Revoke' }))) return
    await run(() => authApi.revokeKey(keyId), 'Key revoked')
    load()
  }

  const active = keys.filter((k) => !k.revoked_at).length

  return (
    <PageBody>
      <PageHeader title="API keys"
        subtitle="Use API keys to access your storage from scripts and tools (Authorization: Bearer <key>). Up to 10 can be active." />
      <div className="grid gap-6 lg:grid-cols-[1fr_320px]">
        <Panel className="p-5">
          <SectionTitle title={`Your keys (${active} active)`} />
          <div className="mb-3"><Alert error={action.error} message={action.message} /></div>
          {keys.length === 0 ? (
            <EmptyState icon={<KeyRound className="size-6" />} title="No API keys"
              hint="You only need one to call the API from code. Use &quot;Create a key&quot; to make one." />
          ) : (
            <ul className="divide-y divide-slate-100">
              {keys.map((key) => (
                <li key={key.key_id} className="flex items-center gap-3 py-3">
                  <span className={`rounded-lg p-2 ${key.revoked_at ? 'bg-slate-100 text-slate-400' : 'bg-blue-50 text-blue-600'}`}>
                    <KeyRound className="size-4" />
                  </span>
                  <div className="min-w-0 flex-1">
                    <p className="truncate font-mono text-xs text-slate-700">mdcs_••••••• {key.key_id.slice(0, 8)}</p>
                    <p className="text-xs text-slate-500">Created {formatDateTime(key.created_at)}</p>
                  </div>
                  {key.revoked_at ? <Pill label="Revoked" tone="red" /> : (
                    <>
                      <Pill label="Active" tone="green" />
                      <Button small variant="danger" onClick={() => revoke(key.key_id)}><ShieldOff className="size-3.5" /> Revoke</Button>
                    </>
                  )}
                </li>
              ))}
            </ul>
          )}
        </Panel>

        <div className="flex flex-col gap-6">
          <Panel className="p-5">
            <SectionTitle title="Create a key" />
            <form onSubmit={create} className="flex flex-col gap-3">
              <TextInput label="Confirm your password" type="password" name="password" value={password}
                onChange={(e) => setPassword(e.target.value)} required />
              <Button type="submit" disabled={action.busy}><Plus className="size-4" /> Create key</Button>
            </form>
            {created && (
              <div className="mt-4 rounded-xl border border-amber-200 bg-amber-50 p-3">
                <p className="mb-2 text-xs font-medium text-amber-800">Copy it now. It is shown only once.</p>
                <code className="block break-all font-mono text-xs text-slate-800">{created.api_key}</code>
                <Button small variant="secondary" className="mt-2" onClick={() => navigator.clipboard?.writeText(created.api_key)}>
                  <Copy className="size-3.5" /> Copy
                </Button>
              </div>
            )}
          </Panel>
        </div>
      </div>
    </PageBody>
  )
}
