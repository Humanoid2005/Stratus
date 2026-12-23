// Thin fetch wrapper: parses JSON and turns error bodies into ApiError.
// The login session is an HttpOnly cookie the browser sends by itself; scripts (ours or injected)
// can never read it. Every request carries the CSRF header the Request Service requires for
// cookie-authenticated changes; other sites cannot send that header.

const BASE = '/api/v1'
const CSRF_HEADER = ['X-Requested-With', 'cloudstore'] as const

// Older versions kept the session token in localStorage; remove any leftover copy.
try {
  localStorage.removeItem('cloudstore.session')
} catch {
  // Storage unavailable (private mode): nothing to clean up.
}

/** Fired when the server rejects the session (expired or logged out elsewhere). */
export const SESSION_EXPIRED_EVENT = 'cloudstore:session-expired'

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function send(path: string, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers)
  headers.set(...CSRF_HEADER)
  const response = await fetch(BASE + path, { ...init, headers, credentials: 'same-origin' })
  if (!response.ok) {
    if (response.status === 401 && !path.startsWith('/auth/login')) window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
    const body = await response.json().catch(() => null)
    throw new ApiError(response.status, body?.message ?? `Request failed with status ${response.status}`)
  }
  return response
}

/** JSON request; returns undefined for 204 responses. */
export async function request<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const init: RequestInit = { method }
  if (body !== undefined) {
    init.body = JSON.stringify(body)
    init.headers = { 'Content-Type': 'application/json' }
  }
  const response = await send(path, init)
  return (response.status === 204 ? undefined : await response.json()) as T
}

export async function postForm<T>(path: string, form: FormData): Promise<T> {
  const response = await send(path, { method: 'POST', body: form })
  return (await response.json()) as T
}

/** Multipart POST that reports upload progress (0-1); fetch cannot report upload progress. */
export function postFormWithProgress<T>(path: string, form: FormData, onProgress: (fraction: number) => void): Promise<T> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', BASE + path)
    xhr.setRequestHeader(...CSRF_HEADER)
    xhr.upload.onprogress = (event) => event.lengthComputable && onProgress(event.loaded / event.total)
    xhr.onload = () => {
      const body = (() => {
        try {
          return JSON.parse(xhr.responseText)
        } catch {
          return null
        }
      })()
      if (xhr.status >= 200 && xhr.status < 300) resolve(body as T)
      else reject(new ApiError(xhr.status, body?.message ?? `Upload failed with status ${xhr.status}`))
    }
    xhr.onerror = () => reject(new ApiError(0, 'Network error during upload'))
    xhr.send(form)
  })
}

/** Downloads a binary response and saves it under the given file name. */
export async function downloadFile(path: string, fileName: string): Promise<void> {
  const response = await send(path)
  const url = URL.createObjectURL(await response.blob())
  const link = document.createElement('a')
  link.href = url
  link.download = fileName.split('/').pop() ?? fileName
  link.click()
  URL.revokeObjectURL(url)
}

/** Builds a query string, skipping empty values. */
export function query(params: Record<string, string | number | undefined | null>): string {
  const search = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') search.set(key, String(value))
  })
  const text = search.toString()
  return text ? `?${text}` : ''
}
