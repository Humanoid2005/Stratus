import { FolderClosed, FolderPlus, Home, Inbox, Search } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { BucketDetails } from '../components/files/BucketDetails'
import { DropZone } from '../components/files/DropZone'
import { FileDetails } from '../components/files/FileDetails'
import { FileTable } from '../components/files/FileTable'
import { FolderCard } from '../components/files/FolderCard'
import { FolderDetails } from '../components/files/FolderDetails'
import { UploadButton } from '../components/files/UploadButton'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader, type Crumb } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { Button } from '../components/ui/Button'
import { EmptyState, SectionTitle } from '../components/ui/Primitives'
import { TextInput } from '../components/ui/TextInput'
import { useAccess, useReadablePaths } from '../hooks/useAccess'
import { useFileActions } from '../hooks/useFileActions'
import { useFolderActions } from '../hooks/useFolderActions'
import { useObjects } from '../hooks/useObjects'
import { baseName, isFolderMarker, parentPath, splitFolders } from '../utils/files'
import { formatBytes } from '../utils/format'
import { canWrite } from '../utils/permissions'
import type { PageProps } from './pageProps'

interface Props extends PageProps {
  bucket: string
  prefix: string
}

/**
 * Drive-style browser for one bucket: "/" in names become folders; files listed below. The side
 * panel shows the selected file or folder, else the open folder, else the bucket.
 */
export function BucketPage({ bucket, prefix, navigate, reloadBuckets, upload, dataVersion }: Props) {
  const { all, error, reload } = useObjects(bucket, prefix || undefined)
  const [search, setSearch] = useState('')
  const [selectedFile, setSelectedFile] = useState<string | null>(null)
  const [selectedFolder, setSelectedFolder] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const refresh = () => { reload(); reloadBuckets() }
  const actions = useFileActions(() => { setSelectedFile(null); refresh() }, setActionError)
  const folderActions = useFolderActions(bucket, refresh, setActionError)
  const writable = canWrite(useAccess({ bucket, path: prefix || undefined }))

  useEffect(() => {
    if (dataVersion > 0) reload()
  }, [dataVersion, reload])

  const { folders, files } = useMemo(() => {
    const split = splitFolders(all, prefix)
    const term = search.toLowerCase()
    return {
      folders: split.folders.filter((f) => f.name.toLowerCase().includes(term)),
      files: split.files.filter((f) => baseName(f.name).toLowerCase().includes(term)),
    }
  }, [all, prefix, search])

  const open = (path: string, target = bucket) => {
    setSelectedFile(null)
    setSelectedFolder(null)
    setSearch('')
    navigate({ page: 'bucket', bucket: target, prefix: path })
  }

  const segments = prefix.split('/').filter(Boolean)
  const crumbPaths = ['', ...segments.map((_, i) => segments.slice(0, i + 1).join('/') + '/')]
  // Above a folder shared with me there is nothing I may open, so those crumbs are plain text.
  const readable = useReadablePaths(bucket, crumbPaths)
  const crumbs: Crumb[] = [
    { label: 'Home', icon: <Home className="size-3" />, onClick: () => navigate({ page: 'home' }) },
    ...crumbPaths.map((path, i) => ({ label: i === 0 ? bucket : segments[i - 1],
      icon: i === 0 ? <FolderClosed className="size-3" /> : undefined,
      onClick: readable.has(path) ? () => open(path) : undefined })),
  ]

  const newFolder = async () => {
    const path = await folderActions.create(prefix, all.map((item) => item.name))
    if (path) open(path)
  }

  const folderPanel = (path: string) => {
    const inside = all.filter((item) => item.name.startsWith(path) && !isFolderMarker(item))
    const isOpen = path === prefix
    const leave = () => {
      if (isOpen) open(parentPath(path))
      else setSelectedFolder(null)
    }
    return (
      <FolderDetails key={path} bucket={bucket} path={path} files={inside.length}
        size={inside.reduce((sum, item) => sum + item.size, 0)}
        onOpen={isOpen ? undefined : () => open(path)} onClose={isOpen ? undefined : () => setSelectedFolder(null)}
        onDownload={() => folderActions.download(path)}
        onRename={async () => {
          const renamed = await folderActions.rename(path)
          if (!renamed) return
          if (isOpen) open(renamed)
          else setSelectedFolder(renamed)
        }}
        onMove={async () => {
          const moved = await folderActions.move(path)
          if (!moved) return
          if (isOpen) open(moved.path, moved.bucket)
          else setSelectedFolder(null)
        }}
        onDelete={async () => {
          if ((await folderActions.remove(path, inside.length)) !== null) leave()
        }} />
    )
  }

  const side = selectedFile
    ? <FileDetails key={selectedFile} objectId={selectedFile} onClose={() => setSelectedFile(null)}
        onChanged={refresh} onDeleted={() => { setSelectedFile(null); refresh() }} />
    : selectedFolder ?? prefix
      ? folderPanel(selectedFolder ?? prefix)
      // Re-keyed when the listing changes, so usage and object count refresh after uploads/deletes.
      : <BucketDetails key={`${bucket}:${dataVersion}:${all.length}`} name={bucket}
          onDeleted={() => { reloadBuckets(); navigate({ page: 'home' }) }} />

  const toHere = (f: File[]) => upload(f, bucket, prefix)
  return (
    <PageBody side={side}>
      <DropZone label={`Drop files or folders to upload to ${bucket}/${prefix}`} onFiles={toHere} disabled={!writable}>
        <PageHeader crumbs={crumbs} title={segments.at(-1) ?? bucket}
          actions={writable && <>
            <Button variant="secondary" onClick={newFolder}><FolderPlus className="size-4" /> New folder</Button>
            <UploadButton folder onFiles={toHere} />
            <UploadButton onFiles={toHere} />
          </>} />

        <div className="mb-6 max-w-xs">
          <TextInput name="search" placeholder="Search in this folder" value={search} icon={<Search className="size-4" />}
            onChange={(e) => setSearch(e.target.value)} />
        </div>
        <div className="mb-4"><Alert error={error ?? actionError} /></div>

        {folders.length > 0 && (
          <div className="mb-8">
            <SectionTitle title="Folders" />
            <div className="grid grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-5">
              {folders.map((folder) => (
                <FolderCard key={folder.path} title={folder.name}
                  subtitle={`${folder.count} file${folder.count === 1 ? '' : 's'}`}
                  footer={formatBytes(folder.size)} selected={selectedFolder === folder.path}
                  onClick={() => { setSelectedFile(null); setSelectedFolder(folder.path) }}
                  onOpen={() => open(folder.path)} />
              ))}
            </div>
            <p className="mt-2 text-xs text-slate-400">Click a folder for details and actions; double-click to open it.</p>
          </div>
        )}

        <SectionTitle title="Files" />
        {files.length === 0 ? (
          <EmptyState icon={<Inbox className="size-6" />}
            title={search ? 'No matches' : folders.length ? 'No files directly in this folder' : 'This folder is empty'}
            hint={writable ? 'Drag files or folders here, or use Upload.' : 'You can view this folder but not add to it.'} />
        ) : (
          <FileTable files={files} selectedId={selectedFile}
            onSelect={(f) => { setSelectedFolder(null); setSelectedFile(f.object_id) }}
            onDownload={actions.download} onDelete={actions.remove} canDelete={() => writable} />
        )}
      </DropZone>
    </PageBody>
  )
}
