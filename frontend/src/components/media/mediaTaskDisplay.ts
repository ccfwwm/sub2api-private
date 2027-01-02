import { useI18n } from 'vue-i18n'
import type { MediaArtifact, MediaTask, MediaTaskRecord } from '@/api/media'
import { amountText, ledgerUnits, netUnits } from './mediaBilling'
import { mediaPhase } from './mediaPhase'

export const money = (value?: string | null) => value == null ? '—' : '$' + amountText(ledgerUnits(value))
export const netChargeText = (task: MediaTask) => '$' + amountText(netUnits(task))
export const iconForArtifact = (type?: string) =>
  type === 'image' ? 'image' : type === 'video' ? 'video' : type === 'audio' ? 'music' : 'document'
export const canAccessArtifact = (row: MediaTaskRecord, file: MediaArtifact, admin: boolean) =>
  file.available && (admin || row.task.status === 'completed')
export const appendDownload = (url: string) => url + (url.includes('?') ? '&' : '?') + 'download=1'

export function useMediaTaskDisplay() {
  const { locale } = useI18n()
  const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
  const dateTime = (value: string | number) => new Date(value).toLocaleString(locale.value, { hour12: false })
  const mediaType = (type?: string) => ({
    image: tr('图片', 'Image'), video: tr('视频', 'Video'), audio: tr('音频', 'Audio')
  }[type || ''] || type || tr('媒体', 'Media'))
  const settlementLabel = (state: string) => ({
    held: tr('预留中', 'Held'), pending_usage: tr('待结算', 'Pending settlement'),
    settled: tr('已结算', 'Settled'), released: tr('已释放', 'Released'),
    manual_review: tr('人工核对', 'Manual review')
  }[state] || state)
  const statusLabel = (status: string) => ({
    queued: tr('待提交 / 提交中', 'Pending / submitting'), in_progress: tr('上游处理中', 'Processing'),
    completed: tr('生成完成', 'Completed'), failed: tr('失败', 'Failed'), unknown: tr('待核对', 'Unconfirmed')
  }[status] || status)
  const generationLabel = (task: MediaTask) => {
    if (task.status === 'queued') {
      return {
        local_pending: tr('本站待提交', 'Local pending'), submitting: tr('提交上游中', 'Submitting'),
        upstream_accepted: tr('上游处理中', 'Processing'), reconciling: tr('受理核对中', 'Reconciling')
      }[task.submission_phase || 'local_pending']
    }
    return task.delivery_state === 'processing' ? tr('处理中', 'Processing') : statusLabel(task.status)
  }
  const deliveryLabel = (task: MediaTask) => {
    if (task.delivery_state === 'ready' || (!task.delivery_state && task.status === 'completed' && task.data.length)) {
      const count = task.data.filter(file => file.available).length
      if (count === task.data.length && count) return tr('成品可用', 'Ready')
      if (count) return tr('部分可用', 'Partially available')
      return tr('成品不可用', 'Unavailable')
    }
    return mediaPhase(task.delivery_state || task.runtime_phase, tr)
  }
  const fileState = (file: MediaArtifact) => file.available ? tr('可用', 'Available') : ({
    missing_at_migration: tr('历史文件未迁移', 'Historical file not migrated'),
    expired: tr('文件已过期', 'File expired'),
    expired_after_download: tr('下载后已到期', 'Expired after download')
  }[file.unavailable_reason || ''] || tr('文件不可用', 'File unavailable'))
  const taskStatusLabel = (row: MediaTaskRecord) => [generationLabel(row.task), deliveryLabel(row.task)].filter(Boolean).join(' · ')
  return { tr, mediaType, dateTime, statusLabel, generationLabel, deliveryLabel, settlementLabel, fileState, taskStatusLabel }
}
