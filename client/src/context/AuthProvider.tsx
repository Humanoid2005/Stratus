import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { authApi } from '../api/authApi'
import { SESSION_EXPIRED_EVENT } from '../api/http'
import type { AuthUser, SignUpDetails } from '../models/types'
import { AuthContext } from './authContext'

/**
 * Keeps the signed-in user. The session itself is an HttpOnly cookie set by the server at login,
 * so this code never sees the token; on load it asks /auth/me whether the cookie is still valid.
 * The web app never uses API keys; those exist only if the user creates them on the API keys page.
 */
export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    authApi.me()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setLoading(false))
  }, [])

  // An expired session on any request sends the user back to the login page.
  useEffect(() => {
    const onExpired = () => setUser(null)
    window.addEventListener(SESSION_EXPIRED_EVENT, onExpired)
    return () => window.removeEventListener(SESSION_EXPIRED_EVENT, onExpired)
  }, [])

  const login = useCallback(async (login: string, password: string) => {
    const session = await authApi.login(login, password)
    setUser({ user_id: session.user.user_id, username: session.user.username, email: session.user.email,
      role: session.user.role })
  }, [])

  const signUp = useCallback(async (details: SignUpDetails) => {
    await authApi.signUp(details)
    await login(details.username, details.password)
  }, [login])

  const logout = useCallback(() => {
    authApi.logout().catch(() => undefined).finally(() => setUser(null))
  }, [])

  const value = useMemo(() => ({ user, loading, login, signUp, logout }), [user, loading, login, signUp, logout])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
