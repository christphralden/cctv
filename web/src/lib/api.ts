export type Camera = {
  id: string
  name: string
  status: 'connecting' | 'online' | 'offline'
  lastError?: string
  streams: string[]
}

export class UnauthorizedError extends Error {}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  if (res.status === 401) throw new UnauthorizedError()
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return res.json()
}

export const getCameras = () => request<Camera[]>('/api/v1/cameras')
export const getSession = () => request<{ status: string }>('/api/v1/session')
export const logout = () => request<unknown>('/api/v1/logout', { method: 'POST' })

export async function login(password: string): Promise<boolean> {
  const res = await fetch('/api/v1/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ password }),
  })
  return res.ok
}
