import { apiClient } from './client'
import type { MediaConfigRecord, MediaPricingStatus } from './media'
import { mediaPreviewTimeoutMs } from '@/utils/mediaPreview'

export { mediaPreviewTimeoutMs } from '@/utils/mediaPreview'

export type ProtocolKind = 'templates' | 'bindings'
export interface ProtocolListQuery { q?: string; status?: string; media_type?: string; operation?: string; mode?: string; account_id?: number | string; group_id?: number | string; page?: number; page_size?: number }
export interface ProtocolListPage { items: MediaConfigRecord[]; total: number; page: number; page_size: number; pages: number }
async function fetchProtocolList(kind: ProtocolKind, params: ProtocolListQuery = {}): Promise<ProtocolListPage> {
  const payload = (await apiClient.get<ProtocolListPage | MediaConfigRecord[]>(`/admin/media/${kind}`, { params })).data
  if (Array.isArray(payload)) return { items: payload, total: payload.length, page: 1, page_size: payload.length || 20, pages: 1 }
  return payload
}
export interface ProtocolTemplate {
  id: string; name: string; version: string; status: string; schema_version: number
  media_types: string[]; operations: string[]; mode: string; poll_seconds: number
  auth: { mode: string; name?: string; prefix?: string }
  submit: { method: string; path: string; encoding?: string }
  [key: string]: unknown
}
export const mediaProtocolsAPI = {
  async updateTemplate(body: Record<string, unknown>) { return (await apiClient.post<MediaConfigRecord>('/admin/media/templates/current', body)).data },
 async effective(group_id: number) {return (await apiClient.get(`/admin/media/bindings/effective`,{params:{group_id}})).data},
  async pricingStatus(group_id: number, account_id: number) { return (await apiClient.get<MediaPricingStatus[]>('/admin/media/pricing-status', { params: { group_id, account_id } })).data },
  async listPage(kind: ProtocolKind, params: ProtocolListQuery = {}) {
    return fetchProtocolList(kind, params)
  },
  async list(kind: ProtocolKind, params: ProtocolListQuery = {}) { return (await fetchProtocolList(kind, params)).items },
  async save(kind: ProtocolKind, body: Record<string, unknown>) { return (await apiClient.post<MediaConfigRecord>(`/admin/media/${kind}`, body)).data },
  async import(kind: ProtocolKind, body: Record<string, unknown>) { return (await apiClient.post<MediaConfigRecord>(`/admin/media/${kind}/import`, body)).data },
  async publish(kind: ProtocolKind, body: Record<string, unknown>) { return (await apiClient.post<MediaConfigRecord>(`/admin/media/${kind}/publish`, body)).data },
  async rollback(kind: ProtocolKind, body: Record<string, unknown>) { return (await apiClient.post<MediaConfigRecord>(`/admin/media/${kind}/rollback`, body)).data },
  async archive(kind: ProtocolKind, id: string, expected_version: number) { return (await apiClient.post(`/admin/media/${kind}/archive`, { id, expected_version })).data },
  async export(kind: ProtocolKind, id: string) { return (await apiClient.get(`/admin/media/${kind}/${encodeURIComponent(id)}/export`)).data },
  async preview(body: Record<string, unknown>) { return (await apiClient.post('/admin/media/templates/preview', body, { timeout: mediaPreviewTimeoutMs(body) })).data },
  async discover(body: Record<string, unknown>) { return (await apiClient.post<{ models: string[] }>('/admin/media/templates/discover', body)).data },
  async test(body: Record<string, unknown>, idempotencyKey: string) { return (await apiClient.post('/admin/media/templates/test', body, { timeout: mediaPreviewTimeoutMs(body), headers: { 'Idempotency-Key': idempotencyKey } })).data }
}
