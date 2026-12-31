"use client"

import { createContext, useContext, useEffect, useState, useCallback } from "react"
import Cookies from "js-cookie"

type User = {
  customer_id: string
  email: string
  subscription_status: string
}

type AuthContextType = {
  user: User | null
  token: string | null
  isLoading: boolean
  login: (accessToken: string, refreshToken: string, user: User) => void
  logout: () => void
  refreshToken: () => Promise<void>
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [token, setToken] = useState<string | null>(null)
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const t = Cookies.get("vt_access_token")
    if (t) {
      setToken(t)
      // Decode JWT payload to get user info (client-side only)
      try {
        const payload = t.split(".")[1]
        const decoded = JSON.parse(atob(payload))
        setUser({
          customer_id: decoded.sub || decoded.customer_id,
          email: decoded.email || "",
          subscription_status: "active",
        })
      } catch {
        // ignore decode errors
      }
    }
    setIsLoading(false)
  }, [])

  const login = useCallback((accessToken: string, refreshToken: string, u: User) => {
    Cookies.set("vt_access_token", accessToken, { expires: 1 / 96 }) // 15 min
    Cookies.set("vt_refresh_token", refreshToken, { expires: 7 })
    setToken(accessToken)
    setUser(u)
  }, [])

  const logout = useCallback(() => {
    Cookies.remove("vt_access_token")
    Cookies.remove("vt_refresh_token")
    setToken(null)
    setUser(null)
    window.location.href = "/login"
  }, [])

  const refreshToken = useCallback(async () => {
    const rt = Cookies.get("vt_refresh_token")
    if (!rt) return
    try {
      const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"}/api/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: rt }),
      })
      if (res.ok) {
        const data = await res.json()
        Cookies.set("vt_access_token", data.access_token, { expires: 1 / 96 })
        setToken(data.access_token)
      } else {
        logout()
      }
    } catch {
      logout()
    }
  }, [logout])

  if (isLoading) {
    return null
  }

  return (
    <AuthContext.Provider value={{ user, token, isLoading, login, logout, refreshToken }}>
      {children}
    </AuthContext.Provider>
  )
}

export const useAuth = () => {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider")
  }
  return ctx
}
