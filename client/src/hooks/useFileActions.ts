import { useCallback } from 'react'
import { objectApi } from '../api/objectApi'
import { useDialog } from '../context/dialogContext'
import type { ObjectSummary } from '../models/types'
import { baseName, parentPath } from '../utils/files'

type FileRef = Pick<ObjectSummary, 'object_id' | 'name' | 'bucket'>

/**
 * Download, rename, move and confirmed delete, shared by every file list. onChanged runs after a
 * delete, rename or move.
 */
export function useFileActions(onChanged: (file: FileRef) => void, onError: (message: string) => void) {
  const dialog = useDialog()

  const attempt = useCallback(async (file: FileRef, action: () => Promise<unknown>) => {
    try {
      await action()
      onChanged(file)
      return true
    } catch (e) {
      onError(e instanceof Error ? e.message : String(e))
      return false
    }
  }, [onChanged, onError])

  const download = useCallback((file: FileRef) => {
    objectApi.download(file.object_id, file.name).catch((e: Error) => onError(e.message))
  }, [onError])

  const remove = useCallback(async (file: FileRef) => {
    if (!(await dialog.confirm({ title: `Delete ${baseName(file.name)}?`, danger: true, confirmLabel: 'Delete',
      message: 'All stored copies are removed.' }))) return false
    return attempt(file, () => objectApi.remove(file.object_id))
  }, [dialog, attempt])

  const rename = useCallback(async (file: FileRef) => {
    const name = (await dialog.prompt({ title: 'Rename', label: 'New name', initialValue: baseName(file.name),
      confirmLabel: 'Rename' }))?.replaceAll('/', '')
    if (!name || name === baseName(file.name)) return false
    return attempt(file, () => objectApi.move(file.object_id, { name: parentPath(file.name) + name }))
  }, [dialog, attempt])

  const move = useCallback(async (file: FileRef) => {
    const target = await dialog.pickLocation({ title: `Move ${baseName(file.name)}`,
      initial: { bucket: file.bucket, folder: parentPath(file.name) } })
    if (!target) return false
    return attempt(file, () => objectApi.move(file.object_id,
      { bucket: target.bucket, name: target.folder + baseName(file.name) }))
  }, [dialog, attempt])

  return { download, remove, rename, move }
}
