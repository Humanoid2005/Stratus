import { Trash2, Users } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { adminApi } from '../api/adminApi'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { Button } from '../components/ui/Button'
import { Avatar, EmptyState, Panel, Pill } from '../components/ui/Primitives'
import { useAuth } from '../context/authContext'
import { useDialog } from '../context/dialogContext'
import { useAction } from '../hooks/useAction'
import type { User } from '../models/types'
import { formatDate } from '../utils/format'

/** Admin view of all users: contact details, role, active keys, personal bucket; delete others (FR-A03, FR-A04). */
export function UsersPage() {
  const { user: me } = useAuth()
  const action = useAction()
  const dialog = useDialog()
  const [users, setUsers] = useState<User[]>([])
  const { run } = action

  const load = useCallback(() => run(async () => setUsers(await adminApi.listUsers())), [run])
  useEffect(() => {
    load()
  }, [load])

  const remove = async (user: User) => {
    if (!(await dialog.confirm({ title: `Delete ${user.username}?`, danger: true, confirmLabel: 'Delete',
      message: 'Their keys stop working, and every bucket they created is permanently deleted with all its files. This cannot be undone.' }))) return
    await run(() => adminApi.deleteUser(user.user_id), `Deleted ${user.username}`)
    load()
  }

  const head = 'px-4 py-3 text-left text-xs font-medium text-slate-500'
  return (
    <PageBody>
      <PageHeader title="Users" subtitle={`${users.length} account${users.length === 1 ? '' : 's'}`} />
      <div className="mb-4"><Alert error={action.error} message={action.message} /></div>
      <Panel className="overflow-hidden">
        {users.length === 0 ? <EmptyState icon={<Users className="size-6" />} title={action.busy ? 'Loading…' : 'No users'} /> : (
          <table className="w-full text-sm">
            <thead className="bg-slate-50/80">
              <tr>
                <th className={head}>User</th><th className={head}>Contact</th><th className={head}>Role</th><th className={head}>Active keys</th>
                <th className={head}>Personal bucket</th><th className={head}>Joined</th><th className={head} />
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {users.map((user) => (
                <tr key={user.user_id} className="hover:bg-slate-50/60">
                  <td className="px-4 py-3">
                    <div className="flex items-center gap-3">
                      <Avatar name={user.username} size="sm" />
                      <div className="min-w-0">
                        <p className="font-medium text-slate-900">{user.username}</p>
                        <p className="truncate font-mono text-[11px] text-slate-400">{user.user_id}</p>
                      </div>
                    </div>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">
                    <p>{user.email ?? '—'}</p>
                    <p className="text-slate-400">{user.phone ?? ''}</p>
                  </td>
                  <td className="px-4 py-3"><Pill label={user.role} /></td>
                  <td className="px-4 py-3 text-slate-700">{user.active_keys ?? 0}</td>
                  <td className="px-4 py-3 font-mono text-xs text-slate-600">{user.personal_bucket ?? '—'}</td>
                  <td className="px-4 py-3 text-slate-600">{formatDate(user.created_at)}</td>
                  <td className="px-4 py-3 text-right">
                    {user.user_id !== me?.user_id && (
                      <Button small variant="danger" onClick={() => remove(user)}><Trash2 className="size-3.5" /> Delete</Button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </PageBody>
  )
}
