import { apiClient } from './client'

export interface WeChatSupport {
  enabled: boolean
  wechat_id: string
  qr_code: string
}

const userPath = '/user/wechat-support'
const adminPath = '/admin/settings/wechat-support'

export const wechatSupportAPI = {
  async enabled() {
    const { data } = await apiClient.get<{ enabled: boolean }>(userPath)
    return data.enabled
  },
  async details(signal: AbortSignal) {
    const { data } = await apiClient.get<WeChatSupport | { enabled: false }>(userPath, {
      params: { details: true }, signal
    })
    return data
  },
  async settings() {
    const { data } = await apiClient.get<WeChatSupport>(adminPath)
    return data
  },
  async save(settings: WeChatSupport) {
    await apiClient.put(adminPath, settings)
  }
}
