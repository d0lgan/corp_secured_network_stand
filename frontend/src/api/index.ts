import client from './client'
import type {
  AccessRequest,
  AuditFilter,
  AuditListResponse,
  LoginResponse,
  Policy,
  User,
  XrayClient,
} from '@/types/api'

export const auth = {
  async login(username: string, password: string): Promise<LoginResponse> {
    const { data } = await client.post('/auth/login', { username, password })
    return data
  },
  async me(): Promise<{ user: User }> {
    const { data } = await client.get('/auth/me')
    return data
  },
  async logout(): Promise<void> {
    await client.post('/auth/logout')
  },
}

export const users = {
  async list(): Promise<User[]> {
    const { data } = await client.get('/users')
    return data.users
  },
  async get(id: string): Promise<User> {
    const { data } = await client.get(`/users/${id}`)
    return data.user
  },
  async create(payload: {
    username: string
    email?: string
    password: string
    role: string
    department?: string
  }): Promise<User> {
    const { data } = await client.post('/users', payload)
    return data.user
  },
  async updateStatus(id: string, status: string): Promise<void> {
    await client.patch(`/users/${id}`, { status })
  },
  async delete(id: string): Promise<void> {
    await client.delete(`/users/${id}`)
  },
}

export const access = {
  async list(status?: string): Promise<AccessRequest[]> {
    const { data } = await client.get('/access-requests', { params: status ? { status } : {} })
    return data.requests
  },
  async create(payload: {
    purpose: string
    requested_resources: string[]
    valid_from?: string
    valid_until?: string
  }): Promise<AccessRequest> {
    const { data } = await client.post('/access-requests', payload)
    return data.request
  },
  async approve(id: string): Promise<AccessRequest> {
    const { data } = await client.post(`/access-requests/${id}/approve`)
    return data.request
  },
  async reject(id: string): Promise<AccessRequest> {
    const { data } = await client.post(`/access-requests/${id}/reject`)
    return data.request
  },
}

export const xray = {
  async list(): Promise<XrayClient[]> {
    const { data } = await client.get('/xray/clients')
    return data.clients
  },
  async mine(): Promise<XrayClient | null> {
    try {
      const { data } = await client.get('/xray/clients/me')
      return data.client
    } catch (err: any) {
      if (err?.response?.status === 404) return null
      throw err
    }
  },
  async issue(userId: string, payload: { policy_id?: number } = {}): Promise<XrayClient> {
    const body = payload.policy_id ? { policy_id: payload.policy_id } : undefined
    const { data } = await client.post(`/xray/clients/issue/${userId}`, body)
    return data.client
  },
  async revoke(id: string): Promise<void> {
    await client.post(`/xray/clients/${id}/revoke`)
  },
  async getUrl(id: string): Promise<string> {
    const { data } = await client.get(`/xray/clients/${id}/url`, { responseType: 'text' })
    return data as string
  },
  async getQrBlob(id: string): Promise<string> {
    const res = await client.get(`/xray/clients/${id}/qr`, { responseType: 'blob' })
    return URL.createObjectURL(res.data as Blob)
  },
}

export const policies = {
  async list(): Promise<Policy[]> {
    const { data } = await client.get('/policies')
    return data.policies
  },
  async create(payload: {
    name: string
    allowed_networks: string[]
    description?: string
  }): Promise<Policy> {
    const { data } = await client.post('/policies', payload)
    return data.policy
  },
  async update(
    id: number,
    payload: { name?: string; allowed_networks?: string[]; description?: string },
  ): Promise<Policy> {
    const { data } = await client.patch(`/policies/${id}`, payload)
    return data.policy
  },
}

export const audit = {
  async list(filter: AuditFilter = {}): Promise<AuditListResponse> {
    const { data } = await client.get('/audit', { params: filter })
    return data
  },
}
