import { FolderOpen, Sparkles } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { DropZone } from '../components/files/DropZone'
import { FileDetails } from '../components/files/FileDetails'
import { FileTable } from '../components/files/FileTable'
import { FolderCard } from '../components/files/FolderCard'
import { NewBucketButton } from '../components/files/NewBucketButton'
import { StorageOverview } from '../components/files/StorageOverview'
import { UploadButton } from '../components/files/UploadButton'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { EmptyState, Pill, SectionTitle } from '../components/ui/Primitives'
import { useAuth } from '../context/authContext'
import { useBucketWriteCheck } from '../hooks/useAccess'
import { useFileActions } from '../hooks/useFileActions'
import { useObjects } from '../hooks/useObjects'
import { formatBytes } from '../utils/format'
import type { PageProps } from './pageProps'

/** Landing page: storage by type, bucket folders and recent uploads. */
export function HomePage({ navigate, buckets, reloadBuckets, upload, dataVersion }: PageProps) {
  const { user } = useAuth()
  const { items, error, reload } = useObjects()
  const [selected, setSelected] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const canDelete = useBucketWriteCheck(buckets)
  const actions = useFileActions(() => { setSelected(null); reload(); reloadBuckets() }, setActionError)
  const recent = useMemo(() => [...items].reverse().slice(0, 6), [items])
  // The bucket holding the most data is highlighted.
  const largest = buckets.reduce<{ name: string; used: number } | null>(
    (best, b) => (b.used_bytes > (best?.used ?? 0) ? { name: b.name, used: b.used_bytes } : best), null)?.name

  useEffect(() => {
    if (dataVersion > 0) reload()
  }, [dataVersion, reload])

  const side = selected
    ? <FileDetails key={selected} objectId={selected} onClose={() => setSelected(null)} onChanged={reload}
        onDeleted={() => { setSelected(null); reload(); reloadBuckets() }} />
    : undefined

  return (
    <PageBody side={side}>
      <DropZone label="Drop files to upload to your personal bucket" onFiles={(files) => upload(files, undefined, '')}>
        <PageHeader title={`Welcome back, ${user?.username}`}
          subtitle="Your files are split into 1 MB chunks and kept on two storage nodes."
          actions={<>
            <NewBucketButton onCreated={(name) => { reloadBuckets(); navigate({ page: 'bucket', bucket: name, prefix: '' }) }} />
            <UploadButton onFiles={(files) => upload(files, undefined, '')} />
          </>} />

        <div className="flex flex-col gap-8">
          <Alert error={error ?? actionError} />
          <StorageOverview files={items} />

          <div>
            <SectionTitle title="Buckets" />
            {buckets.length === 0 ? (
              <EmptyState icon={<FolderOpen className="size-6" />} title="No buckets yet" />
            ) : (
              <div className="grid grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-5">
                {buckets.map((bucket) => (
                  <FolderCard key={bucket.name} title={bucket.name} selected={bucket.name === largest}
                    subtitle={bucket.quota_bytes ? `Quota ${formatBytes(bucket.quota_bytes)}` : 'No quota'}
                    footer={formatBytes(bucket.used_bytes)}
                    badge={bucket.permission && <Pill label={bucket.permission} />}
                    onClick={() => navigate({ page: 'bucket', bucket: bucket.name, prefix: '' })} />
                ))}
              </div>
            )}
          </div>

          <div>
            <SectionTitle title="Recent uploads" />
            {recent.length === 0 ? (
              <EmptyState icon={<Sparkles className="size-6" />} title="Nothing uploaded yet"
                hint="Drag files anywhere on this page or use Upload." />
            ) : (
              <FileTable files={recent} showBucket selectedId={selected} onSelect={(f) => setSelected(f.object_id)}
                onDownload={actions.download} onDelete={actions.remove} canDelete={canDelete} />
            )}
          </div>
        </div>
      </DropZone>
    </PageBody>
  )
}
