import { createContext, useContext } from 'react'
import type { AuthUser, SignUpDetails } from '../models/types'

export interface AuthState {
  user: AuthUser | null
  loading: boolean
  /** Logs in with username or email and password; throws if they are wrong. */
  login: (login: string, password: string) => Promise<void>
  /** Creates the account and logs straight in. */
  signUp: (details: SignUpDetails) => Promise<void>
  logout: () => void
}

export const AuthContext = createContext<AuthState | null>(null)

export function useAuth(): AuthState {
  const state = useContext(AuthContext)
  if (!state) throw new Error('useAuth must be used inside AuthProvider')
  return state
}
