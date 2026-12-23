import { useCallback, useState } from 'react'

/**
 * Runs an async action while tracking busy state, the last error and a success message,
 * so pages do not repeat try/catch/finally around every API call.
 */
export function useAction() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [message, setMessage] = useState<string | null>(null)

  const run = useCallback(async <T,>(action: () => Promise<T>, success?: string): Promise<T | undefined> => {
    setBusy(true)
    setError(null)
    setMessage(null)
    try {
      const result = await action()
      if (success) setMessage(success)
      return result
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      return undefined
    } finally {
      setBusy(false)
    }
  }, [])

  return { busy, error, message, run, setError, setMessage }
}
