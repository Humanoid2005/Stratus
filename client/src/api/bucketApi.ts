import type { Bucket, Permission, ShareEntry } from '../models/types'
import { request } from './http'

const path = (name: string) => `/buckets/${encodeURIComponent(name)}`

export const bucketApi = {
  list: () => request<Bucket[]>('/buckets'),

  details: (name: string) => request<Bucket>(path(name)),

  create: (name: string) => request<Bucket>(path(name), 'PUT'),

  remove: (name: string) => request<void>(path(name), 'DELETE'),

  /** Everyone with access to the bucket (owners only). */
  shares: (name: string) => request<ShareEntry[]>(`${path(name)}/permissions`),

  /** Share with a user by username or email. */
  share: (name: string, user: string, permission: Permission) =>
    request<void>(`${path(name)}/permissions`, 'POST', { user, permission }),

  revoke: (name: string, userId: string) =>
    request<void>(`${path(name)}/permissions/${encodeURIComponent(userId)}`, 'DELETE'),
}
