import React, { createContext, useContext, useState, useMemo } from 'react'
import { TOKEN_KEY } from '../api/client'

const AuthContext = createContext(null)

function decodeJwtUsername(token) {
  try {
    if (!token) return null
    const parts = token.split('.')
    if (parts.length !== 3) return null
    // Base64url → Base64 → decode
    const payload = parts[1].replace(/-/g, '+').replace(/_/g, '/')
    const json = atob(payload)
    const data = JSON.parse(json)
    return data.sub ?? null
  } catch {
    return null
  }
}

export function AuthProvider({ children }) {
  const [token, setToken] = useState(() => localStorage.getItem(TOKEN_KEY))

  const login = (newToken) => {
    localStorage.setItem(TOKEN_KEY, newToken)
    setToken(newToken)
  }

  const logout = () => {
    localStorage.removeItem(TOKEN_KEY)
    setToken(null)
  }

  const isAuthenticated = Boolean(token)
  const username = useMemo(() => decodeJwtUsername(token), [token])

  return (
    <AuthContext.Provider value={{ token, isAuthenticated, login, logout, username }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  return useContext(AuthContext)
}
