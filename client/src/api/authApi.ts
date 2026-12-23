import type { ApiKeyCreated, ApiKeyInfo, AuthUser, SessionCreated, SignUpDetails, User } from '../models/types'
import { request } from './http'

export const authApi = {
  signUp: (details: SignUpDetails) => request<User>('/auth/signup', 'POST', details),

  /** `login` is a username or email; the server sets the HttpOnly session cookie. */
  login: (login: string, password: string) => request<SessionCreated>('/auth/login', 'POST', { login, password }),

  logout: () => request<void>('/auth/logout', 'POST'),

  me: () => request<AuthUser>('/auth/me'),

  listKeys: () => request<ApiKeyInfo[]>('/auth/keys'),

  /** API keys are only created here, by the signed-in user; the password is re-checked. */
  createKey: (password: string) => request<ApiKeyCreated>('/auth/keys', 'POST', { password }),

  revokeKey: (keyId: string) => request<void>(`/auth/keys/${encodeURIComponent(keyId)}`, 'DELETE'),
}
