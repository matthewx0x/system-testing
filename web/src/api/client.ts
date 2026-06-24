import {
  ApiClientError,
  LoginResponse,
  LogoutResponse,
  UserResponse,
} from '../types'

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...init?.headers,
    },
  })

  if (response.status === 204) {
    return undefined as T
  }

  const payload = await response.json().catch(() => null)

  if (!response.ok) {
    const message =
      payload && typeof payload.message === 'string'
        ? payload.message
        : 'Request failed'
    const code =
      payload && typeof payload.code === 'number'
        ? payload.code
        : response.status
    throw new ApiClientError(message, code)
  }

  return payload as T
}

export function login(email: string, password: string) {
  return request<LoginResponse>('/api/v1/account/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })
}

export function getMyself() {
  return request<UserResponse>('/api/v1/account/myself')
}

export function logout() {
  return request<LogoutResponse>('/api/v1/account/logout', {
    method: 'POST',
  })
}
