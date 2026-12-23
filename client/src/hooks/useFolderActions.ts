import { useCallback } from 'react'
import { folderApi } from '../api/folderApi'
import { objectApi } from '../api/objectApi'
import { useDialog } from '../context/dialogContext'
import { baseName, parentPath } from '../utils/files'

/**
 * Folder actions in one bucket. A folder is a name prefix like "docs/reports/"; an empty one is
 * kept by a zero-byte marker object with that name. Actions resolve null if cancelled or failed;
 * otherwise rename gives the new path, move the new bucket and path, and delete "".
 */
export function useFolderActions(bucket: string, onChanged: () => void, onError: (message: string) => void) {
  const dialog = useDialog()

  const attempt = useCallback(async <T,>(action: () => Promise<T>): Promise<T | null> => {
    try {
      return await action()
    } catch (e) {
      onError(e instanceof Error ? e.message : String(e))
      return null
    } finally {
      onChanged()
    }
  }, [onChanged, onError])

  /** existing: names already loaded under prefix, to open rather than re-create a folder. */
  const create = useCallback(async (prefix: string, existing: string[]) => {
    const name = (await dialog.prompt({ title: 'New folder', label: 'Folder name', placeholder: 'e.g. reports',
      confirmLabel: 'Create' }))?.replaceAll('/', '').trim()
    if (!name) return null
    const path = `${prefix}${name}/`
    if (existing.some((name) => name.startsWith(path))) return path // already there: just open it
    return attempt(async () => {
      await objectApi.createFolder(bucket, path.slice(0, -1))
      return path
    })
  }, [dialog, bucket, attempt])

  const remove = useCallback(async (path: string, files: number) => {
    const ok = await dialog.confirm({ title: `Delete folder ${baseName(path)}?`, danger: true, confirmLabel: 'Delete',
      message: files ? `This also deletes the ${files} file${files === 1 ? '' : 's'} inside it.` : 'The folder is empty.' })
    return ok ? attempt(async () => (await folderApi.remove(bucket, path), '')) : null
  }, [dialog, bucket, attempt])

  const rename = useCallback(async (path: string) => {
    const name = (await dialog.prompt({ title: 'Rename folder', label: 'New name', initialValue: baseName(path),
      confirmLabel: 'Rename' }))?.replaceAll('/', '').trim()
    if (!name || name === baseName(path)) return null
    const target = `${parentPath(path)}${name}/`
    return attempt(async () => (await folderApi.move(bucket, path, bucket, target)).path)
  }, [dialog, bucket, attempt])

  const move = useCallback(async (path: string) => {
    const target = await dialog.pickLocation({ title: `Move folder ${baseName(path)}`,
      initial: { bucket, folder: parentPath(path) } })
    if (!target) return null
    return attempt(() => folderApi.move(bucket, path, target.bucket, `${target.folder}${baseName(path)}/`))
  }, [dialog, bucket, attempt])

  const download = useCallback((path: string) => {
    folderApi.download(bucket, path).catch((e: Error) => onError(e.message))
  }, [bucket, onError])

  return { create, remove, rename, move, download }
}
