import type { ObjectMetadata, ObjectPage, Permission, ShareEntry } from '../models/types'
import { downloadFile, postFormWithProgress, query, request } from './http'

const path = (id: string) => `/objects/${encodeURIComponent(id)}`

export interface ListFilters {
  /** Only files shared directly with me. */
  shared?: boolean
  bucket?: string
  prefix?: string
  cursor?: string | null
  limit?: number
}

export const objectApi = {
  /**
   * Multipart upload; name defaults to the file's name, bucket to the personal bucket. replace
   * overwrites a file with the same name (keeping its shares and tags); otherwise that is a 409.
   */
  upload: (file: File, options: { name?: string; bucket?: string; metadata?: Record<string, string>; replace?: boolean },
    onProgress: (fraction: number) => void = () => {}) => {
    const form = new FormData()
    if (options.bucket) form.append('bucket', options.bucket)
    if (options.replace) form.append('replace', 'true')
    if (options.metadata && Object.keys(options.metadata).length > 0) {
      form.append('metadata', JSON.stringify(options.metadata))
    }
    form.append('file', file, options.name ?? file.name)
    return postFormWithProgress<ObjectMetadata>('/objects', form, onProgress)
  },

  /**
   * Creates an empty folder by storing a zero-byte marker object named "<path>/", the way S3
   * consoles do. path is the full folder path without the trailing slash.
   */
  createFolder: (bucket: string, path: string) => {
    const form = new FormData()
    form.append('bucket', bucket)
    form.append('file', new Blob([]), `${path}/`)
    return postFormWithProgress<ObjectMetadata>('/objects', form, () => {})
  },

  /** Whether a file with exactly this name exists in the bucket. */
  exists: async (bucket: string, name: string) => {
    const page = await request<ObjectPage>(`/objects${query({ bucket, prefix: name, limit: 1000 })}`)
    return page.items.some((item) => item.name === name)
  },

  /** A link that shows the file in the browser for 10 minutes, usable in <img>, <video> or a frame. */
  previewLink: (id: string) => request<{ url: string; expires_at: string }>(`${path(id)}/preview-link`),

  list: ({ shared, ...filters }: ListFilters) =>
    request<ObjectPage>(`/objects${query({ ...filters, shared: shared ? 'true' : undefined })}`),

  download: (id: string, fileName: string) => downloadFile(path(id), fileName),

  remove: (id: string) => request<void>(path(id), 'DELETE'),

  /** Renames the file (name is the full path, e.g. "docs/a.txt") and/or moves it to another bucket. */
  move: (id: string, target: { bucket?: string; name?: string }) =>
    request<ObjectMetadata>(`${path(id)}/move`, 'POST', target),

  metadata: (id: string) => request<ObjectMetadata>(`${path(id)}/metadata`),

  patchMetadata: (id: string, custom: Record<string, string>) =>
    request<ObjectMetadata>(`${path(id)}/metadata`, 'PATCH', custom),

  /** Who the file is shared with (uploader, bucket owners and admins only). */
  shares: (id: string) => request<ShareEntry[]>(`${path(id)}/permissions`),

  share: (id: string, user: string, permission: Permission) =>
    request<void>(`${path(id)}/permissions`, 'POST', { user, permission }),

  unshare: (id: string, userId: string) =>
    request<void>(`${path(id)}/permissions/${encodeURIComponent(userId)}`, 'DELETE'),
}
