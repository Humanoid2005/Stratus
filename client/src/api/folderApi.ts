import type { FolderResult, Permission, SharedFolder, ShareEntry } from '../models/types'
import { downloadFile, query, request } from './http'

// Folders are name prefixes ending in "/", e.g. "docs/reports/". They go in the query string.
const at = (bucket: string, path: string) => query({ bucket, path })

export const folderApi = {
  /** Renames or moves a folder and everything in it (needs WRITE on both places). */
  move: (bucket: string, path: string, targetBucket: string, targetPath: string) =>
    request<FolderResult>('/folders/move', 'POST', { bucket, path, target_bucket: targetBucket, target_path: targetPath }),

  /** Deletes the folder and every file in it. */
  remove: (bucket: string, path: string) => request<FolderResult>(`/folders${at(bucket, path)}`, 'DELETE'),

  /** Downloads the folder as "<name>.zip". */
  download: (bucket: string, path: string) =>
    downloadFile(`/folders/download${at(bucket, path)}`, `${path.split('/').filter(Boolean).pop() ?? 'folder'}.zip`),

  /** Folders other people shared with me. */
  shared: () => request<SharedFolder[]>('/folders/shared'),

  /** Who the folder is shared with (bucket owners and admins only). */
  shares: (bucket: string, path: string) => request<ShareEntry[]>(`/folders/permissions${at(bucket, path)}`),

  share: (bucket: string, path: string, user: string, permission: Permission) =>
    request<void>(`/folders/permissions${at(bucket, path)}`, 'POST', { user, permission }),

  unshare: (bucket: string, path: string, userId: string) =>
    request<void>(`/folders/permissions/${encodeURIComponent(userId)}${at(bucket, path)}`, 'DELETE'),
}
