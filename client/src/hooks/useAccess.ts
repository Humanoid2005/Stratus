import { useCallback, useEffect, useState } from 'react'
import { accessApi } from '../api/accessApi'
import type { Bucket, Permission } from '../models/types'
import { canWrite } from '../utils/permissions'

/**
 * My permission on a bucket, a path in it, or an object; undefined while loading and null when I
 * have none (or the target does not exist). Used to hide actions I cannot do.
 */
export function useAccess(target: { bucket?: string; path?: string; objectId?: string }, version = 0) {
  const { bucket, path, objectId } = target
  const [result, setResult] = useState<{ key: string; permission: Permission | null } | null>(null)
  const key = `${bucket}|${path}|${objectId}|${version}`

  useEffect(() => {
    let active = true
    accessApi.get({ bucket, path, objectId })
      .then((access) => active && setResult({ key, permission: access.permission }))
      .catch(() => active && setResult({ key, permission: null }))
    return () => {
      active = false
    }
  }, [bucket, path, objectId, key])

  return result?.key === key ? result.permission : undefined
}

/**
 * Which of these paths in the bucket I can open ("" is the bucket itself), e.g. to disable
 * breadcrumbs above a folder that was shared with me. Unknown while loading (empty set).
 */
export function useReadablePaths(bucket: string, paths: string[]) {
  const [result, setResult] = useState<{ key: string; readable: Set<string> } | null>(null)
  const key = `${bucket}|${paths.join('|')}`

  useEffect(() => {
    let active = true
    const list = key.split('|').slice(1)
    Promise.all(list.map((path) => accessApi.get({ bucket, path: path || undefined })
      .then((access) => (access.permission ? path : null)).catch(() => null)))
      .then((found) => active && setResult({ key, readable: new Set(found.filter((p): p is string => p !== null)) }))
    return () => {
      active = false
    }
  }, [bucket, key])

  return result?.key === key ? result.readable : new Set<string>()
}

/** For lists across buckets: whether I may delete a file, from my bucket permissions (admins are no exception). */
export function useBucketWriteCheck(buckets: Bucket[]) {
  return useCallback((file: { bucket: string }) => canWrite(buckets.find((b) => b.name === file.bucket)?.permission),
    [buckets])
}
