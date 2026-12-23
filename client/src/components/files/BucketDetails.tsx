import { Trash2 } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { bucketApi } from '../../api/bucketApi'
import { useDialog } from '../../context/dialogContext'
import { useAction } from '../../hooks/useAction'
import type { Bucket, Permission } from '../../models/types'
import { formatBytes, formatDate, percent } from '../../utils/format'
import { Alert } from '../ui/Alert'
import { Button } from '../ui/Button'
import { Pill, ProgressBar } from '../ui/Primitives'
import { InfoPanel, PropertyList } from './InfoPanel'
import { SharePanel } from './SharePanel'

interface Props {
  name: string
  onDeleted: () => void
}

/** Info pane for a bucket: usage and quota, sharing and deletion (owners). Quotas are set by admins on their Buckets page. */
export function BucketDetails({ name, onDeleted }: Props) {
  const action = useAction()
  const dialog = useDialog()
  const [bucket, setBucket] = useState<Bucket | null>(null)
  const { run } = action

  useEffect(() => {
    run(async () => setBucket(await bucketApi.details(name)))
  }, [run, name])

  const loadShares = useCallback(() => bucketApi.shares(name), [name])
  const share = useCallback((target: string, p: Permission) => bucketApi.share(name, target, p), [name])
  const unshare = useCallback((userId: string) => bucketApi.revoke(name, userId), [name])

  if (!bucket) return <InfoPanel title="Bucket"><Alert error={action.error} /></InfoPanel>

  const canManage = bucket.permission === 'OWNER'

  const remove = async () => {
    if (!(await dialog.confirm({ title: `Delete bucket ${name}?`, message: 'The bucket must be empty.',
      danger: true, confirmLabel: 'Delete' }))) return
    const deleted = await run(async () => {
      await bucketApi.remove(name)
      return true
    })
    if (deleted) onDeleted()
  }

  return (
    <InfoPanel title="Bucket info">
      <div className="rounded-xl border border-slate-200 p-4">
        <p className="text-xs text-slate-500">Used</p>
        <p className="text-2xl font-semibold text-slate-900">{formatBytes(bucket.used_bytes)}</p>
        <div className="mt-3">
          <ProgressBar value={bucket.quota_bytes ? percent(bucket.used_bytes, bucket.quota_bytes) : 8}
            color={bucket.quota_bytes && bucket.used_bytes > bucket.quota_bytes * 0.9 ? 'bg-rose-500' : 'bg-blue-500'} />
        </div>
        <p className="mt-1.5 text-xs text-slate-500">
          {bucket.quota_bytes === null ? 'No quota' : `of ${formatBytes(bucket.quota_bytes)} quota`}
        </p>
      </div>

      <PropertyList title="Properties" rows={[
        ['Objects', `${bucket.object_count ?? 0}`],
        ['Your access', bucket.permission ? <Pill key="p" label={bucket.permission} /> : '—'],
        ['Created', formatDate(bucket.created_at)],
      ]} />

      {canManage && (
        <SharePanel title="People with access" options={['READ', 'WRITE', 'OWNER']} load={loadShares}
          share={share} unshare={unshare}
          hint="READ: view and download · WRITE: also upload, edit and delete · OWNER: also share and delete the bucket" />
      )}

      <Alert error={action.error} message={action.message} />
      {canManage && (
        <Button variant="danger" small onClick={remove} className="self-start">
          <Trash2 className="size-3.5" /> Delete bucket
        </Button>
      )}
    </InfoPanel>
  )
}
