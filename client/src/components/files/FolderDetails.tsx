import { Download, FolderInput, FolderOpen, Pencil, Trash2 } from 'lucide-react'
import { useCallback } from 'react'
import { folderApi } from '../../api/folderApi'
import { useAccess } from '../../hooks/useAccess'
import type { Permission } from '../../models/types'
import { baseName } from '../../utils/files'
import { formatBytes } from '../../utils/format'
import { canWrite } from '../../utils/permissions'
import { Button } from '../ui/Button'
import { InfoPanel, PropertyList } from './InfoPanel'
import { SharePanel } from './SharePanel'

interface Props {
  bucket: string
  /** Folder path ending in "/". */
  path: string
  files: number
  size: number
  /** Opens the folder; omitted when it is already the open folder. */
  onOpen?: () => void
  onClose?: () => void
  onDownload: () => void
  onRename: () => void
  onMove: () => void
  onDelete: () => void
}

/** Info pane for a folder: size, actions (editing ones only with WRITE) and "Share this folder" (bucket owners only). */
export function FolderDetails({ bucket, path, files, size, onOpen, onClose, onDownload, onRename, onMove, onDelete }: Props) {
  const writable = canWrite(useAccess({ bucket, path }))
  const loadShares = useCallback(() => folderApi.shares(bucket, path), [bucket, path])
  const share = useCallback((user: string, p: Permission) => folderApi.share(bucket, path, user, p), [bucket, path])
  const unshare = useCallback((userId: string) => folderApi.unshare(bucket, path, userId), [bucket, path])

  return (
    <InfoPanel title="Folder info" onClose={onClose}>
      <div className="flex flex-col items-center gap-3 rounded-2xl bg-gradient-to-b from-sky-50 to-white py-6">
        <span className="flex size-12 items-center justify-center rounded-2xl bg-sky-100 text-sky-600">
          <FolderOpen className="size-6" />
        </span>
        <div className="px-3 text-center">
          <p className="break-all text-sm font-semibold text-slate-900">{baseName(path)}</p>
          <p className="mt-0.5 break-all text-xs text-slate-500">{bucket}/{path}</p>
        </div>
        <div className="flex flex-wrap justify-center gap-2 px-3">
          {onOpen && <Button small variant="secondary" onClick={onOpen}><FolderOpen className="size-3.5" /> Open</Button>}
          <Button small variant="secondary" onClick={onDownload} disabled={files === 0}
            title={files === 0 ? 'The folder is empty' : 'Download as .zip'}>
            <Download className="size-3.5" /> Download .zip
          </Button>
          {writable && (
            <>
              <Button small variant="secondary" onClick={onRename}><Pencil className="size-3.5" /> Rename</Button>
              <Button small variant="secondary" onClick={onMove}><FolderInput className="size-3.5" /> Move</Button>
              <Button small variant="danger" onClick={onDelete}><Trash2 className="size-3.5" /> Delete</Button>
            </>
          )}
        </div>
      </div>

      <PropertyList title="Properties" rows={[
        ['Files (incl. sub-folders)', `${files}`],
        ['Size', formatBytes(size)],
        ['Bucket', bucket],
      ]} />

      <SharePanel key={`${bucket}/${path}`} title="Share this folder" options={['READ', 'WRITE']} load={loadShares}
        share={share} unshare={unshare}
        hint="Covers everything inside, including sub-folders and files added later. READ: view and download · WRITE: also upload, rename and delete" />
    </InfoPanel>
  )
}
