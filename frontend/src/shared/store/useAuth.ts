import { create } from 'zustand'

export interface User {
  id: string
  name: string
  email: string
}

interface AuthStore {
  token: string | null
  user: User | null
  setAuth: (token: string, user: User | null) => void
  logout: () => void
}

const isNumericId = (id: unknown): boolean =>
  typeof id === 'string' && /^\d+$/.test(id.trim()) && id.trim().length > 0

const getStoredToken = () => localStorage.getItem('token')

const getStoredUser = (): User | null => {
  try {
    const raw = localStorage.getItem('auth_user')
    if (!raw) return null
    const parsed = JSON.parse(raw) as User
    if (!isNumericId(parsed?.id)) {
      localStorage.removeItem('auth_user')
      localStorage.removeItem('token')
      return null
    }
    return parsed
  } catch {
    localStorage.removeItem('auth_user')
    return null
  }
}

export const useAuth = create<AuthStore>((set) => ({
  token: getStoredToken(),
  user: getStoredUser(),
  setAuth: (token, user) => {
    if (token) {
      localStorage.setItem('token', token)
    } else {
      localStorage.removeItem('token')
    }
    if (user && isNumericId(user.id)) {
      localStorage.setItem('auth_user', JSON.stringify(user))
    } else {
      localStorage.removeItem('auth_user')
      user = null
    }
    set({ token, user })
  },
  logout: () => {
    localStorage.removeItem('token')
    localStorage.removeItem('auth_user')
    set({ token: null, user: null })
  },
}))
