import { Download, Eye, FolderInput, Pencil, Trash2 } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { objectApi } from '../../api/objectApi'
import { useAuth } from '../../context/authContext'
import { usePreview } from '../../context/previewContext'
import { useAccess } from '../../hooks/useAccess'
import { useAction } from '../../hooks/useAction'
import { useFileActions } from '../../hooks/useFileActions'
import type { ObjectMetadata, Permission } from '../../models/types'
import { baseName, previewKind } from '../../utils/files'
import { formatBytes, formatDateTime } from '../../utils/format'
import { canWrite } from '../../utils/permissions'
import { Alert } from '../ui/Alert'
import { Button } from '../ui/Button'
import { FileIcon } from './FileIcon'
import { InfoPanel, PropertyList } from './InfoPanel'
import { SharePanel } from './SharePanel'
import { TagEditor } from './TagEditor'

interface Props {
  objectId: string
  onClose: () => void
  onDeleted: () => void
  /** After a rename or move, so lists can refresh. */
  onChanged?: () => void
}

/** Info pane for one object: properties, checksum, tags (custom metadata), sharing and actions. */
export function FileDetails({ objectId, onClose, onDeleted, onChanged }: Props) {
  const action = useAction()
  const [meta, setMeta] = useState<ObjectMetadata | null>(null)
  const { run, setError } = action
  const reload = useCallback(() => run(async () => setMeta(await objectApi.metadata(objectId))), [run, objectId])
  const preview = usePreview()
  const isAdmin = useAuth().user?.role === 'ADMIN'
  const writable = canWrite(useAccess({ objectId }, meta ? 1 : 0))
  const files = useFileActions(useCallback(() => { reload(); onChanged?.() }, [reload, onChanged]), setError)

  const loadShares = useCallback(() => objectApi.shares(objectId), [objectId])
  const share = useCallback((user: string, p: Permission) => objectApi.share(objectId, user, p), [objectId])
  const unshare = useCallback((userId: string) => objectApi.unshare(objectId, userId), [objectId])

  useEffect(() => {
    reload()
  }, [reload])

  const addTag = async (key: string, value: string) => {
    const updated = await run(() => objectApi.patchMetadata(objectId, { [key]: value }), 'Tag saved')
    if (updated) setMeta(updated)
  }

  const remove = async () => {
    if (meta && await files.remove(meta)) onDeleted()
  }

  return (
    <InfoPanel title="Info" onClose={onClose}>
      {!meta ? (
        <Alert error={action.error} message={action.error ? null : 'Loading…'} />
      ) : (
        <>
          <div className="flex flex-col items-center gap-3 rounded-2xl bg-gradient-to-b from-slate-50 to-white py-6">
            <FileIcon contentType={meta.content_type} large />
            <div className="px-3 text-center">
              <p className="break-all text-sm font-semibold text-slate-900">{baseName(meta.name)}</p>
              <p className="mt-0.5 break-all text-xs text-slate-500">{meta.bucket}/{meta.name}</p>
            </div>
            <div className="flex flex-wrap justify-center gap-2 px-3">
              {previewKind(meta.content_type) && (
                <Button small variant="secondary" onClick={() => preview(meta)}><Eye className="size-3.5" /> Preview</Button>
              )}
              <Button small variant="secondary" onClick={() => files.download(meta)}>
                <Download className="size-3.5" /> Download
              </Button>
              {writable && (
                <>
                  <Button small variant="secondary" onClick={() => files.rename(meta)}><Pencil className="size-3.5" /> Rename</Button>
                  <Button small variant="secondary" onClick={() => files.move(meta)}><FolderInput className="size-3.5" /> Move</Button>
                  <Button small variant="danger" onClick={remove}><Trash2 className="size-3.5" /> Delete</Button>
                </>
              )}
            </div>
          </div>

          <PropertyList title="Properties" rows={[
            ['Size', formatBytes(meta.size)],
            ['Type', meta.content_type],
            ['Created', formatDateTime(meta.created_at)],
            ['Last modification', formatDateTime(meta.updated_at)],
          ]} />

          {/* How the file is chunked and replicated is internal; only admins see it. */}
          <PropertyList title="Details" rows={[
            ...(isAdmin ? [['Chunks (1 MB)', `${meta.num_chunks}`], ['Copies per chunk', '2']] as [string, string][] : []),
            ['SHA-256', <code key="sum" title={meta.checksum ?? ''} className="font-mono">{meta.checksum?.slice(0, 16)}…</code>],
            ['Object ID', <code key="id" title={meta.object_id} className="font-mono">{meta.object_id.slice(0, 13)}…</code>],
          ]} />

          <TagEditor tags={meta.custom} busy={action.busy} onAdd={writable ? addTag : undefined} />
          <SharePanel title="Share this file" options={['READ', 'WRITE']} load={loadShares} share={share}
            unshare={unshare} hint="READ: view and download · WRITE: also edit tags and delete" />
          <Alert error={action.error} message={action.message} />
        </>
      )}
    </InfoPanel>
  )
}
