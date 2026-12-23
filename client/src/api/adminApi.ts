import type { AdminBucket, ChunkLocation, SystemStatus, User } from '../models/types'
import { query, request } from './http'

export const adminApi = {
  status: () => request<SystemStatus>('/admin/status'),

  /** Where chunk copies live, problem chunks first. Objects appear only as a short ID. */
  chunkMap: (limit = 200) => request<ChunkLocation[]>(`/admin/chunk-map${query({ limit })}`),

  /** Every bucket's owner, size, file count and quota; no contents. */
  buckets: () => request<AdminBucket[]>('/admin/buckets'),

  /** null = unlimited. */
  setQuota: (bucket: string, quotaBytes: number | null) =>
    request<unknown>(`/buckets/${encodeURIComponent(bucket)}`, 'PATCH', { quota_bytes: quotaBytes }),

  listUsers: (limit = 100, offset = 0) => request<User[]>(`/users${query({ limit, offset })}`),

  deleteUser: (userId: string) => request<void>(`/users/${encodeURIComponent(userId)}`, 'DELETE'),

  revokeUserKey: (userId: string, keyId: string) =>
    request<void>(`/users/${encodeURIComponent(userId)}/keys/${encodeURIComponent(keyId)}`, 'DELETE'),
}
