import { UserRoundPlus } from 'lucide-react'
import { useEffect, useState } from 'react'
import { folderApi } from '../api/folderApi'
import { FileDetails } from '../components/files/FileDetails'
import { FileTable } from '../components/files/FileTable'
import { FolderCard } from '../components/files/FolderCard'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { Button } from '../components/ui/Button'
import { EmptyState, Pill, SectionTitle } from '../components/ui/Primitives'
import { useFileActions } from '../hooks/useFileActions'
import { useObjects } from '../hooks/useObjects'
import type { SharedFolder } from '../models/types'
import { baseName } from '../utils/files'
import { canWrite } from '../utils/permissions'
import type { PageProps } from './pageProps'

/** Folders and files other people shared with me individually (not through a shared bucket) (FR-U34, FR-U40). */
export function SharedPage({ navigate, reloadBuckets }: PageProps) {
  const { items, error, loading, reload, loadMore, hasMore } = useObjects(undefined, undefined, true)
  const [folders, setFolders] = useState<SharedFolder[]>([])
  const [selected, setSelected] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const actions = useFileActions(() => { setSelected(null); reload(); reloadBuckets() }, setActionError)

  useEffect(() => {
    folderApi.shared().then(setFolders).catch((e: Error) => setActionError(e.message))
  }, [])

  const openFolder = (folder: SharedFolder) => navigate({ page: 'bucket', bucket: folder.bucket, prefix: folder.path })

  return (
    <PageBody side={selected ? <FileDetails key={selected} objectId={selected} onClose={() => setSelected(null)}
      onChanged={reload} onDeleted={() => { setSelected(null); reload() }} /> : undefined}>
      <PageHeader title="Shared with me"
        subtitle="Folders and files other people shared with you. Buckets shared with you appear in the sidebar." />
      <div className="mb-4"><Alert error={error ?? actionError} /></div>

      {folders.length > 0 && (
        <div className="mb-8">
          <SectionTitle title="Folders" />
          <div className="grid grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-5">
            {folders.map((folder) => (
              <FolderCard key={`${folder.bucket}/${folder.path}`} title={baseName(folder.path)}
                subtitle={`${folder.bucket}/${folder.path}`} badge={<Pill label={folder.permission} />}
                footer={`Shared by ${folder.shared_by ?? 'a deleted user'}`}
                onClick={() => openFolder(folder)} onOpen={() => openFolder(folder)} />
            ))}
          </div>
        </div>
      )}

      <SectionTitle title="Files" />
      {items.length === 0 ? (
        <EmptyState icon={<UserRoundPlus className="size-6" />} title={loading ? 'Loading…' : 'No files shared with you yet'}
          hint="When someone shares a file with your username or email, it shows up here." />
      ) : (
        <FileTable files={items} showBucket showSharedBy selectedId={selected} onSelect={(f) => setSelected(f.object_id)}
          onDownload={actions.download} onDelete={actions.remove} canDelete={(f) => canWrite(f.permission)} />
      )}
      {hasMore && <div className="mt-4 text-center"><Button variant="secondary" onClick={loadMore}>Load more</Button></div>}
    </PageBody>
  )
}
