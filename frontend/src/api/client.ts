import { useAuthStore } from '../store/authStore'

const API_BASE = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? ''

interface ApiOptions extends RequestInit {
  json?: unknown
}

async function apiFetch<T>(path: string, options: ApiOptions = {}): Promise<T> {
  const { json, ...rest } = options
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(rest.headers as Record<string, string>),
  }

  const response = await fetch(`${API_BASE}/api${path}`, {
    ...rest,
    headers,
    credentials: 'include',
    body: json !== undefined ? JSON.stringify(json) : rest.body,
  })

  if (response.status === 401 && path !== '/auth/login' && path !== '/auth/register') {
    useAuthStore.getState().clearUser()
    window.location.href = '/login'
    throw new Error('Unauthorized')
  }

  if (!response.ok) {
    let message = `Request failed: ${response.status}`
    try {
      const data = await response.json() as { error?: string }
      if (data.error) message = data.error
    } catch {
      // ignore parse errors
    }
    throw new Error(message)
  }

  if (response.status === 204) return undefined as T
  return response.json() as Promise<T>
}

export const api = {
  get: <T>(path: string) => apiFetch<T>(path, { method: 'GET' }),
  post: <T>(path: string, body: unknown) => apiFetch<T>(path, { method: 'POST', json: body }),
  put: <T>(path: string, body: unknown) => apiFetch<T>(path, { method: 'PUT', json: body }),
  delete: <T>(path: string) => apiFetch<T>(path, { method: 'DELETE' }),
}
