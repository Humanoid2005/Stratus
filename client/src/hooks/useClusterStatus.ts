import { useEffect, useState } from 'react'
import { adminApi } from '../api/adminApi'
import type { SystemStatus } from '../models/types'

const REFRESH_MS = 3000

/** Polls cluster status every few seconds so failures and repairs show up live. */
export function useClusterStatus() {
  const [status, setStatus] = useState<SystemStatus | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [tick, setTick] = useState(0)

  useEffect(() => {
    let active = true
    const refresh = () =>
      adminApi.status()
        .then((next) => {
          if (!active) return
          setStatus(next)
          setError(null)
          setTick((t) => t + 1)
        })
        .catch((e: Error) => active && setError(e.message))
    refresh()
    const timer = window.setInterval(refresh, REFRESH_MS)
    return () => {
      active = false
      window.clearInterval(timer)
    }
  }, [])

  return { status, error, tick }
}
