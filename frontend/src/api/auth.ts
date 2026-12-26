import type {
  LoginRequest,
  LoginResponseData,
  RegisterRequest,
  RegisterResponseData,
} from '../types/finance'
import { apiFetch } from './client'

export function register(payload: RegisterRequest): Promise<RegisterResponseData> {
  return apiFetch<RegisterResponseData>('/auth/register', {
    method: 'POST',
    body: payload,
    skipAuth: true,
    skipUnauthorizedRedirect: true,
  })
}

export function login(payload: LoginRequest): Promise<LoginResponseData> {
  return apiFetch<LoginResponseData>('/auth/login', {
    method: 'POST',
    body: payload,
    skipAuth: true,
    skipUnauthorizedRedirect: true,
  })
}
