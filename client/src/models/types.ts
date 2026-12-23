// Shapes of the Request Service's JSON responses (snake_case, as sent by the API).

export type Role = 'ADMIN' | 'USER'
export type Permission = 'READ' | 'WRITE' | 'OWNER'

export interface AuthUser {
  user_id: string
  username: string
  email: string | null
  role: Role
}

export interface SignUpDetails {
  username: string
  email: string
  phone: string
  password: string
}

/** Login response. The session token itself is only in the HttpOnly cookie. */
export interface SessionCreated {
  expires_at: string
  user: User
}

export interface User {
  user_id: string
  username: string
  email: string | null
  phone: string | null
  role: Role
  personal_bucket: string | null
  created_at: string
  active_keys?: number
}

export interface ApiKeyCreated {
  key_id: string
  api_key: string
  created_at: string
}

export interface ApiKeyInfo {
  key_id: string
  created_at: string
  revoked_at: string | null
}

export interface Bucket {
  name: string
  owner_id: string | null
  created_at: string
  quota_bytes: number | null
  used_bytes: number
  permission: Permission | null
  object_count?: number
}

export interface ObjectSummary {
  object_id: string
  name: string
  bucket: string
  size: number
  content_type: string
  created_at: string
  /** Only in the "Shared with me" listing: who shared the file and when. */
  shared_by?: string | null
  shared_at?: string | null
  /** Only in the "Shared with me" listing: my permission on the file. */
  permission?: Permission | null
}

export interface ObjectPage {
  items: ObjectSummary[]
  count: number
  next_cursor: string | null
  has_more: boolean
}

export interface ObjectMetadata extends ObjectSummary {
  checksum: string | null
  num_chunks: number
  uploaded_by: string | null
  updated_at: string
  custom: Record<string, string>
}

export interface Worker {
  id: string
  address: string
  status: 'ALIVE' | 'DEAD'
  last_heartbeat: string | null
  used_bytes: number
  capacity_bytes: number | null
}

export interface SystemStatus {
  workers: Worker[]
  replication_factor: number
  total_chunks: number
  under_replicated_chunks: number
  corrupt_replicas: number
  stale_replicas: number
  objects: number
  total_bytes: number
}

export interface ChunkLocation {
  /** First 8 characters of the object ID; names are never shown to admins. */
  object_ref: string
  idx: number
  size: number
  stored_size: number
  codec: string
  version: number
  replicas: { worker_id: string; status: string; version: number; worker_status: string }[]
}

/** One user's access to a bucket or a single file. */
export interface ShareEntry {
  user_id: string
  username: string
  email: string | null
  permission: Permission
  created_at?: string
}

/** A folder someone shared with me (FR-U40). */
export interface SharedFolder {
  bucket: string
  path: string
  permission: Permission
  shared_by: string | null
  shared_at: string
}

/** Result of moving or deleting a folder. */
export interface FolderResult {
  bucket: string
  path: string
  objects: number
}

/** Admin bucket overview row: usage and quota only, never file names or contents. */
export interface AdminBucket {
  name: string
  owner: string | null
  created_at: string
  quota_bytes: number | null
  used_bytes: number
  file_count: number
}
