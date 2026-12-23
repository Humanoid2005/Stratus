import { Database } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { adminApi } from '../api/adminApi'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { Button } from '../components/ui/Button'
import { EmptyState, Panel, ProgressBar } from '../components/ui/Primitives'
import { useAction } from '../hooks/useAction'
import type { AdminBucket } from '../models/types'
import { formatBytes, formatDate, percent } from '../utils/format'

const MB = 1024 * 1024

/**
 * Admin view of every bucket for quota management (FR-A06): owner, size, file count and quota.
 * It never shows file names or contents; admins cannot open other people's buckets (FR-A02).
 */
export function AdminBucketsPage() {
  const action = useAction()
  const [buckets, setBuckets] = useState<AdminBucket[]>([])
  const { run } = action

  const load = useCallback(() => run(async () => setBuckets(await adminApi.buckets())), [run])
  useEffect(() => {
    load()
  }, [load])

  const saveQuota = async (bucket: string, megabytes: string) => {
    const quota = megabytes.trim() === '' ? null : Math.round(Number(megabytes) * MB)
    if (quota !== null && (!Number.isFinite(quota) || quota < 0)) return action.setError('Enter a size in MB, or leave empty for unlimited')
    await run(() => adminApi.setQuota(bucket, quota), `Quota saved for ${bucket}`)
    load()
  }

  const head = 'px-4 py-3 text-left text-xs font-medium text-slate-500'
  return (
    <PageBody>
      <PageHeader title="Buckets" subtitle="Usage and quotas only. File names and contents are private to the people they are shared with." />
      <div className="mb-4"><Alert error={action.error} message={action.message} /></div>
      <Panel className="overflow-hidden">
        {buckets.length === 0 ? <EmptyState icon={<Database className="size-6" />} title={action.busy ? 'Loading…' : 'No buckets'} /> : (
          <table className="w-full text-sm">
            <thead className="bg-slate-50/80">
              <tr>
                <th className={head}>Bucket</th><th className={head}>Owner</th><th className={head}>Files</th>
                <th className={head}>Used</th><th className={head}>Quota (MB)</th><th className={head}>Created</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {buckets.map((b) => (
                <tr key={b.name} className="hover:bg-slate-50/60">
                  <td className="px-4 py-3 font-mono text-xs text-slate-800">{b.name}</td>
                  <td className="px-4 py-3 text-slate-700">{b.owner ?? '—'}</td>
                  <td className="px-4 py-3 text-slate-700">{b.file_count}</td>
                  <td className="px-4 py-3 text-slate-700">
                    <p>{formatBytes(b.used_bytes)}</p>
                    {b.quota_bytes !== null && <div className="mt-1 w-28"><ProgressBar value={percent(b.used_bytes, b.quota_bytes)} /></div>}
                  </td>
                  <td className="px-4 py-3">
                    <QuotaCell key={`${b.name}:${b.quota_bytes}`} quota={b.quota_bytes} busy={action.busy}
                      onSave={(value) => saveQuota(b.name, value)} />
                  </td>
                  <td className="px-4 py-3 text-slate-600">{formatDate(b.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </PageBody>
  )
}

function QuotaCell({ quota, busy, onSave }: { quota: number | null; busy: boolean; onSave: (megabytes: string) => void }) {
  const initial = quota === null ? '' : String(Math.round((quota / MB) * 100) / 100)
  const [value, setValue] = useState(initial)
  return (
    <form className="flex gap-1.5" onSubmit={(e) => { e.preventDefault(); onSave(value) }}>
      <input type="number" min={0} step="any" value={value} placeholder="Unlimited" onChange={(e) => setValue(e.target.value)}
        className="h-8 w-28 rounded-lg border border-slate-200 bg-white px-2 text-xs outline-none focus:border-blue-400" />
      <Button small variant="secondary" type="submit" disabled={busy || value === initial}>Save</Button>
    </form>
  )
}
