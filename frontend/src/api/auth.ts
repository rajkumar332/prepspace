import { api } from './client'
import { User } from '../store/authStore'

export interface RegisterInput {
  email: string
  password: string
  displayName: string
}

export interface LoginInput {
  email: string
  password: string
}

export const authApi = {
  register: (data: RegisterInput) => api.post<User>('/auth/register', data),
  login: (data: LoginInput) => api.post<User>('/auth/login', data),
  logout: () => api.post<void>('/auth/logout', {}),
}
