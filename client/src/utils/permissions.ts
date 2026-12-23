import type { Permission } from '../models/types'

/** READ lets you view and download. */
export const canRead = (permission: Permission | null | undefined) => !!permission

/** WRITE and OWNER also let you upload, rename, move and delete. */
export const canWrite = (permission: Permission | null | undefined) => permission === 'WRITE' || permission === 'OWNER'
