// FIXME(security): JWT хранится в localStorage — упрощение для стенда.
// Направление развития: бэкенд должен отдавать токен в Set-Cookie
// (HttpOnly + Secure + SameSite=Strict), а здесь — убрать обращения
// к localStorage и доверять автоматической отправке cookie. Симметрично —
// см. FIXME в internal/handlers/auth.go.
import { defineStore } from 'pinia'
import { auth as authApi } from '@/api'
import type { User } from '@/types/api'

interface State {
  token: string | null
  user: User | null
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    token: localStorage.getItem('vpn_token'),
    user: null,
  }),
  getters: {
    isAuthenticated: (s) => !!s.token,
    role: (s) => s.user?.role ?? null,
    isAdmin: (s) => s.user?.role === 'admin',
    isManager: (s) => s.user?.role === 'manager',
    isAuditor: (s) => s.user?.role === 'auditor',
    isUser: (s) => s.user?.role === 'user',
  },
  actions: {
    async login(username: string, password: string) {
      const res = await authApi.login(username, password)
      this.token = res.token
      this.user = res.user
      localStorage.setItem('vpn_token', res.token)
      localStorage.setItem('vpn_user', JSON.stringify(res.user))
    },
    async fetchMe() {
      const res = await authApi.me()
      this.user = res.user
      localStorage.setItem('vpn_user', JSON.stringify(res.user))
    },
    async logout() {
      try {
        await authApi.logout()
      } catch (_) {
        // ignore
      }
      this.token = null
      this.user = null
      localStorage.removeItem('vpn_token')
      localStorage.removeItem('vpn_user')
    },
    hydrate() {
      const u = localStorage.getItem('vpn_user')
      if (u) {
        try {
          this.user = JSON.parse(u)
        } catch (_) {
          this.user = null
        }
      }
    },
    defaultRoute(): string {
      switch (this.user?.role) {
        case 'admin':
          return '/users'
        case 'manager':
          return '/access-requests'
        case 'auditor':
          return '/audit'
        default:
          return '/my-client'
      }
    },
  },
})
