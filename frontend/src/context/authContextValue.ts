import { createContext } from 'react'
import type { User } from '../types/finance'

export interface AuthContextValue {
  token: string | null
  user: User | null
  isAuthenticated: boolean
  login: (token: string, user: User) => void
  updateUser: (user: User) => void
  logout: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)
