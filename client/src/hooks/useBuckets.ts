import { useCallback, useEffect, useState } from 'react'
import { bucketApi } from '../api/bucketApi'
import type { Bucket } from '../models/types'

const fetchBuckets = () => bucketApi.list().catch(() => [] as Bucket[])

/** The buckets the user can access, shared by the sidebar and pages. */
export function useBuckets() {
  const [buckets, setBuckets] = useState<Bucket[]>([])

  useEffect(() => {
    let active = true
    fetchBuckets().then((list) => active && setBuckets(list))
    return () => {
      active = false
    }
  }, [])

  const reload = useCallback(() => {
    fetchBuckets().then(setBuckets)
  }, [])

  return { buckets, reload }
}
