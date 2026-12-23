import { useCallback, useEffect, useMemo, useState } from 'react'
import { objectApi } from '../api/objectApi'
import type { ObjectPage, ObjectSummary } from '../models/types'
import { isFolderMarker } from '../utils/files'

const PAGE = 1000

/**
 * Loads objects (optionally in one bucket / under one prefix, or only those shared with me),
 * following cursors on demand. Folder views need every object under the prefix, so pages are large.
 * `items` leaves out folder markers; `all` keeps them for the folder view.
 */
export function useObjects(bucket?: string, prefix?: string, shared = false) {
  const [all, setAll] = useState<ObjectSummary[]>([])
  const [cursor, setCursor] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchPage = useCallback((next: string | null) =>
    objectApi.list({ bucket, prefix, shared, cursor: next, limit: PAGE }), [bucket, prefix, shared])

  const apply = useCallback((page: ObjectPage, appended: boolean) => {
    setAll((current) => (appended ? [...current, ...page.items] : page.items))
    setCursor(page.next_cursor)
    setError(null)
    setLoading(false)
  }, [])

  const fail = useCallback((e: unknown) => {
    setError(e instanceof Error ? e.message : String(e))
    setLoading(false)
  }, [])

  useEffect(() => {
    let active = true
    fetchPage(null).then((page) => active && apply(page, false)).catch((e) => active && fail(e))
    return () => {
      active = false
    }
  }, [fetchPage, apply, fail])

  const reload = useCallback(() => {
    fetchPage(null).then((page) => apply(page, false)).catch(fail)
  }, [fetchPage, apply, fail])

  const loadMore = useCallback(() => {
    if (!cursor) return
    setLoading(true)
    fetchPage(cursor).then((page) => apply(page, true)).catch(fail)
  }, [cursor, fetchPage, apply, fail])

  const items = useMemo(() => all.filter((item) => !isFolderMarker(item)), [all])

  return { items, all, loading, error, reload, loadMore, hasMore: cursor !== null }
}
