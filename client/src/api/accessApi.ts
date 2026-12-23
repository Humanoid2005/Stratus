import type { Permission } from '../models/types'
import { query, request } from './http'

export interface AccessInfo {
  bucket: string
  /** null when the caller has no access. Counts bucket, folder and file shares; admins get OWNER. */
  permission: Permission | null
}

export const accessApi = {
  /** My permission on a bucket (default: my personal bucket), a path inside it, or one object. */
  get: (target: { bucket?: string; path?: string; objectId?: string }) =>
    request<AccessInfo>(`/access${query({ bucket: target.bucket, path: target.path, object_id: target.objectId })}`),
}
