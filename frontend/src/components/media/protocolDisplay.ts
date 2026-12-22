import type { MediaConfigRecord } from '@/api/media'
import type { MediaCapability } from '@/types/media'

const titles: Record<string,string> = {
  'video-arrays':'通用 · 视频生成 · 多素材数组',
  'video-reference-arrays':'通用 · 视频生成 · reference 数组',
  'foxrouter-video-base64-image-strings':'Foxrouter · 视频生成 · Base64 图片数组',
  'video-single-image':'通用 · 图生视频 · 单图 URL',
  'video-frame-roles':'通用 · 首尾帧视频 · 角色数组',
  'video-frame-fields':'通用 · 首尾帧视频 · 独立字段',
  'media-content-blocks':'通用 · 多媒体生成 · 内容块',
  'image-json':'通用 · 图片生成 · JSON',
  'image-edit-json':'通用 · 图片编辑 · JSON 参考图',
  'image-edit-multipart':'通用 · 图片编辑 · 表单上传',
  'gemini-parts':'Gemini · 图片 / 音频生成 · Parts',
  'gemini-audio-parts':'Gemini · 音频生成 · Parts',
  'music-chat-json':'通用 · 音乐生成 · Chat',
  'audio-async':'通用 · 音频生成',
  'speech-binary':'通用 · 语音合成',
  'image-json-multipart':'通用 · 图片生成与编辑 · JSON / 表单',
  'v6k-video-reference-string':'V6K · 视频生成 · 参考图字符串',
  'video-sync-json':'通用 · 视频生成 · 直接返回',
  'sub2api-media-task':'Sub2API · 媒体任务',
  'sub2api-image-task':'Sub2API · 图片生成 · OpenAI / Grok'
}
export const protocolModes: Record<string,string> = { async: '异步轮询', sync_json: '同步 JSON', sync_binary: '同步二进制' }
export function protocolName(row: MediaConfigRecord, published = false) {
  const config = published ? row.published_config ?? row.config : row.config
  if (row.builtin_current?.name && row.builtin_current.name === config.name && titles[row.id]) return titles[row.id]
  return String(config.name || config.model || row.id)
}
export function incompatibility(row: MediaConfigRecord, model: MediaCapability): string {
  const config = row.published_config ?? row.config
  if (row.status === 'disabled' || row.status === 'archived' || config.status === 'disabled') return '已停用'
  if (!row.published_version || (config.status && config.status !== 'enabled') || (!row.published_config && row.status === 'draft')) return '尚未发布'
  if (!Array.isArray(config.media_types) || !config.media_types.length || !Array.isArray(config.operations) || !config.operations.length) return '协议范围为空'
  if (model.media_type && !config.media_types.includes(model.media_type)) return '媒体类型不兼容'
  if (model.operations.some(op => !(config.operations as string[]).includes(op))) return '操作不兼容'
  if (model.template_ref?.id === row.id && model.template_ref.version === row.published_version) return '已绑定同版本'
  return ''
}
