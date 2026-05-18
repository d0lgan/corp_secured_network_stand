// Листинг А.13 — HTTP-клиент с интерсепторами (axios)
// Из файла: frontend/src/api/client.ts
// Версия проекта: a5426e9

import axios, { type AxiosInstance } from 'axios'

const client: AxiosInstance = axios.create({
  baseURL: '/api/v1',
  headers: { 'Content-Type': 'application/json' },
})

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('vpn_token')
  if (token) {
    config.headers = config.headers ?? {}
    ;(config.headers as Record<string, string>)['Authorization'] = `Bearer ${token}`
  }
  return config
})

client.interceptors.response.use(
  (r) => r,
  (err) => {
    if (err?.response?.status === 401) {
      const path = window.location.pathname
      if (path !== '/login') {
        localStorage.removeItem('vpn_token')
        localStorage.removeItem('vpn_user')
        window.location.href = '/login'
      }
    }
    return Promise.reject(err)
  },
)

export default client
