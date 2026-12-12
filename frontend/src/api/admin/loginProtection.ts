import { apiClient } from '../client'

export interface LoginProtectionSettings {
  cooldown_enabled: boolean
  auto_ban_enabled: boolean
  failure_threshold: number
  failure_retention_minutes: number
  cooldown_minutes: number[]
  reset_idle_minutes: number
}

export interface LoginIPBan {
  ip: string
  active: boolean
  reason: string
  banned_at: string
  updated_at: string
  revision: number
  firewall_status: 'pending' | 'applied' | 'failed'
  nginx_status: 'pending' | 'applied' | 'failed'
}

const path = '/admin/settings/login-protection'

export async function getSettings() {
  const { data } = await apiClient.get<LoginProtectionSettings>(path)
  return data
}

export async function saveSettings(settings: LoginProtectionSettings) {
  const { data } = await apiClient.put<LoginProtectionSettings>(path, settings)
  return data
}

export async function listBans(page: number, pageSize: number) {
  const { data } = await apiClient.get<{
    items: LoginIPBan[]
    total: number
    summary: { outstanding: number; failed: number; delayed: number }
  }>(`${path}/bans`, {
    params: { page, page_size: pageSize }
  })
  return data
}

export async function unban(ip: string, revision: number) {
  const { data } = await apiClient.delete<{ queued: boolean }>(`${path}/bans/${encodeURIComponent(ip)}`, { params: { revision } })
  return data.queued
}

export async function syncIP(ip: string, revision: number) {
  const { data } = await apiClient.post<{ queued: boolean }>(`${path}/bans/${encodeURIComponent(ip)}/sync`, null, { params: { revision } })
  return data.queued
}

export async function retryOutstanding() {
  const { data } = await apiClient.post<{ queued: number }>(`${path}/bans/retry`)
  return data.queued
}
