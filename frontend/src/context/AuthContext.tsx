import { useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import {
  clearStoredAuth,
  getStoredToken,
  registerUnauthorizedHandler,
  setStoredToken,
  USER_STORAGE_KEY,
} from '../api/client'
import type { User } from '../types/finance'
import { AuthContext } from './authContextValue'
import type { AuthContextValue } from './authContextValue'

function readStoredUser(): User | null {
  try {
    const raw = window.localStorage.getItem(USER_STORAGE_KEY)
    if (!raw) {
      return null
    }
    const parsed = JSON.parse(raw) as Partial<User>
    if (
      typeof parsed.id_users === 'number' &&
      typeof parsed.name === 'string' &&
      typeof parsed.email === 'string' &&
      typeof parsed.timezone === 'string'
    ) {
      return {
        id_users: parsed.id_users,
        name: parsed.name,
        email: parsed.email,
        avatar_url: typeof parsed.avatar_url === 'string' ? parsed.avatar_url : null,
        timezone: parsed.timezone,
      }
    }
  } catch {
    // Ignore corrupt localStorage entries.
  }
  return null
}

function persistUser(user: User): void {
  try {
    window.localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(user))
  } catch {
    // Ignore storage failures in restricted contexts.
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(() => getStoredToken())
  const [user, setUser] = useState<User | null>(() => {
    return getStoredToken() ? readStoredUser() : null
  })

  const logout = useCallback(() => {
    clearStoredAuth()
    setToken(null)
    setUser(null)
  }, [])

  const login = useCallback((nextToken: string, nextUser: User) => {
    setStoredToken(nextToken)
    persistUser(nextUser)
    setToken(nextToken)
    setUser(nextUser)
  }, [])

  const updateUser = useCallback((nextUser: User) => {
    persistUser(nextUser)
    setUser(nextUser)
  }, [])

  useEffect(() => {
    registerUnauthorizedHandler(logout)
    return () => registerUnauthorizedHandler(null)
  }, [logout])

  const value = useMemo<AuthContextValue>(
    () => ({
      token,
      user,
      isAuthenticated: Boolean(token && user),
      login,
      updateUser,
      logout,
    }),
    [token, user, login, updateUser, logout],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
