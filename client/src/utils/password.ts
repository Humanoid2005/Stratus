// Same rules as the server (RequestRules.requirePassword / util.RequirePassword).
export const MIN_PASSWORD_CHARS = 8
/** bcrypt only hashes the first 72 bytes. */
export const MAX_PASSWORD_BYTES = 72

/** Why the password would be rejected at sign-up, or null if it is fine. */
export function passwordProblem(password: string, username: string, email: string): string | null {
  if ([...password].length < MIN_PASSWORD_CHARS) return `At least ${MIN_PASSWORD_CHARS} characters`
  if (new TextEncoder().encode(password).length > MAX_PASSWORD_BYTES) return `At most ${MAX_PASSWORD_BYTES} bytes (about ${MAX_PASSWORD_BYTES} letters)`
  const lower = password.toLowerCase()
  if ([username, email].some((id) => id.trim() && id.trim().toLowerCase() === lower)) return 'Must not be your username or email'
  return null
}
