export interface User {
  id: string
  username: string
  email?: string
  role: string
  department?: string
  status: string
  created_at: string
}

export interface LoginResponse {
  token: string
  user: User
}

export interface AccessRequest {
  id: string
  user_id?: string | null
  requested_by?: string | null
  approved_by?: string | null
  purpose?: string
  requested_resources?: string[] | null
  valid_from?: string | null
  valid_until?: string | null
  status: string
  created_at: string
}

export interface Policy {
  id: number
  name: string
  allowed_networks: string[]
  description?: string
}

export interface XrayClient {
  id: string
  user_id?: string | null
  username?: string
  client_uuid: string
  email?: string
  flow: string
  short_id?: string
  status: string
  subscription_url?: string
  subscription_token?: string
  issued_at: string
  revoked_at?: string | null
}

export interface AuditEvent {
  event_id: string
  event_time: string
  actor?: string
  target_user_id?: string | null
  event_type: string
  result: string
  details?: Record<string, unknown> | null
}

export interface AuditListResponse {
  events: AuditEvent[]
  total: number
  limit: number
  offset: number
}

export interface AuditFilter {
  event_type?: string
  actor?: string
  target_user_id?: string
  from?: string
  to?: string
  limit?: number
  offset?: number
}
