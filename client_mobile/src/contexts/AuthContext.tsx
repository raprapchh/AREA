import React, { createContext, useContext, useState, ReactNode } from 'react'
import { openAuthSessionAsync } from 'expo-web-browser'
import * as ExpoLinking from 'expo-linking'
import { apiService, type User, type AuthResponse, withNgrokBypass } from '../services/api'

interface AuthContextType {
  user: User | null
  isAuthenticated: boolean
  loading: boolean
  error: string | null
  setUser: (user: User | null) => void
  login: (email: string, password: string) => Promise<void>
  register: (data: {
    email: string
    username: string
    password: string
    first_name?: string
    last_name?: string
  }) => Promise<void>
  googleAuth: () => Promise<void>
  githubAuth: () => Promise<void>
  logout: () => void
  clearError: () => void
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export const useAuth = () => {
  const context = useContext(AuthContext)
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}

interface AuthProviderProps {
  children: ReactNode
}

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const isAuthenticated = !!user

  const clearError = () => setError(null)
  const setErrorTimed = (message: string) => {
    setError(message)
    setTimeout(() => setError(null), 5000)
  }

  const login = async (email: string, password: string) => {
    setLoading(true)
    setError(null)
    try {
      const response: AuthResponse = await apiService.login({ email, password })
      apiService.setToken(response.token)
      try { (globalThis as any)?.localStorage?.setItem?.('token', response.token) } catch {}
      setUser(response.user)
    } catch (err) {
      setErrorTimed(err instanceof Error ? err.message : 'Login failed')
      throw err
    } finally {
      setLoading(false)
    }
  }

  const register = async (data: {
    email: string
    username: string
    password: string
    first_name?: string
    last_name?: string
  }) => {
    setLoading(true)
    setError(null)
    try {
      const response: AuthResponse = await apiService.register(data)
      apiService.setToken(response.token)
      try { (globalThis as any)?.localStorage?.setItem?.('token', response.token) } catch {}
      setUser(response.user)
    } catch (err) {
      setErrorTimed(err instanceof Error ? err.message : 'Registration failed')
      throw err
    } finally {
      setLoading(false)
    }
  }

  const googleAuth = async () => {
    setLoading(true)
    setError(null)
    try {
      const returnUrl = ExpoLinking.createURL('oauth/google')
      const { auth_url } = await apiService.googleAuth(returnUrl)

      const result = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)

      if (result.type === 'success' && result.url) {
        const url = new URL(result.url)
        const status = url.searchParams.get('status')
        const token = url.searchParams.get('token')
        if (status === 'success' && token) {
          apiService.setToken(token)
          try {
            const me = await apiService.getProfile()
            setUser(me)
          } catch (e) {
          }
          return
        }
        const message = url.searchParams.get('message') || 'OAuth failed'
        throw new Error(message)
      } else if (result.type === 'cancel') {
        throw new Error('Authentication cancelled')
      } else {
        throw new Error('Authentication failed')
      }
    } catch (err) {
      setErrorTimed(err instanceof Error ? err.message : 'Google auth failed')
    } finally {
      setLoading(false)
    }
  }

  const githubAuth = async () => {
    setLoading(true)
    setError(null)
    try {
      const returnUrl = ExpoLinking.createURL('oauth/github')
      const { auth_url } = await apiService.githubAuth(returnUrl)

      const result = await openAuthSessionAsync(withNgrokBypass(auth_url), returnUrl)

      if (result.type === 'success' && result.url) {
        const url = new URL(result.url)
        const status = url.searchParams.get('status')
        const token = url.searchParams.get('token')
        if (status === 'success' && token) {
          apiService.setToken(token)
          try {
            const me = await apiService.getProfile()
            setUser(me)
          } catch (e) {
          }
          return
        }
        const message = url.searchParams.get('message') || 'OAuth failed'
        throw new Error(message)
      } else if (result.type === 'cancel') {
        throw new Error('Authentication cancelled')
      } else {
        throw new Error('Authentication failed')
      }
    } catch (err) {
      setErrorTimed(err instanceof Error ? err.message : 'GitHub auth failed')
    } finally {
      setLoading(false)
    }
  }

  const logout = () => {
    apiService.clearToken()
    try { (globalThis as any)?.localStorage?.removeItem?.('token') } catch {}
    setUser(null)
  }

  const value: AuthContextType = {
    user,
    isAuthenticated,
    loading,
    error,
    setUser,
    login,
    register,
    googleAuth,
    githubAuth,
    logout,
    clearError,
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
