export interface User {
  id: string
  email: string
  name?: string
  role: 'admin' | 'operator'
}

export interface ApiError {
  message: string
  code: number
}

export interface LoginResponse {
  data: {
    user: User
    sessionTimeoutMs: number
  }
}

export interface UserResponse {
  data: User
}

export interface LogoutResponse {
  data: null
}

export class ApiClientError extends Error {
  code: number

  constructor(message: string, code: number) {
    super(message)
    this.code = code
  }
}
