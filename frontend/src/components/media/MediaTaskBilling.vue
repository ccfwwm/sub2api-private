<script setup lang="ts">
import { computed } from 'vue'
import type { MediaTask } from '@/api/media'
import Icon from '@/components/icons/Icon.vue'
import { money, useMediaTaskDisplay } from './mediaTaskDisplay'

const props = defineProps<{ billing: MediaTask['billing'] }>()
const { tr } = useMediaTaskDisplay()
const fields = computed(() => ({
  reserved: tr('预留', 'Reserved'), accepted: tr('受理费', 'Acceptance fee'),
  settled: tr('结算费', 'Settled'), refunded: tr('退款', 'Refunded'),
  released: tr('已释放', 'Released'), maximum_charge: tr('最高收费', 'Maximum charge')
}))
const labels = computed<Record<string, string>>(() => ({
  generation: tr('生成', 'Generation'), request: tr('次', 'request'), output: tr('份', 'output'),
  second: tr('秒', 'second'), minute: tr('分钟', 'minute'), token: 'Token',
  input_character: tr('输入字符', 'input character'), input_image: tr('输入图片', 'input image'),
  input_video_second: tr('输入视频秒数', 'input video second'), input_audio_second: tr('输入音频秒数', 'input audio second'),
  input_characters: tr('输入字符数', 'Characters'), task_count: tr('任务数', 'Tasks'),
  successful_outputs: tr('成功产物数', 'Successful outputs'), accepted_input_images: tr('受理图片数', 'Accepted images'),
  request_duration: tr('请求时长', 'Requested duration'), fixed_duration: tr('固定时长', 'Fixed duration'),
  artifact_duration: tr('成品时长', 'File duration'), provider_duration: tr('上游时长', 'Provider duration'),
  provider_tokens: tr('上游 Token 数', 'Provider tokens'), accepted_input_video_duration: tr('受理视频时长', 'Accepted video duration'),
  accepted_input_audio_duration: tr('受理音频时长', 'Accepted audio duration')
}))
const label = (key: unknown) => labels.value[String(key)] || String(key ?? '—')
const summary = computed(() => {
  const lines = props.billing.calculation?.items
  if (!lines?.length) return ''
  if (lines.length > 1) return tr(`${lines.length} 项费用`, `${lines.length} charges`)
  const [line] = lines
  if (line.unit_price == null || line.quantity == null) return label(line.name)
  return `${label(line.name)} · ${line.quantity} ${label(line.unit)} × $${line.unit_price}`
})
</script>

<template>
  <details class="group rounded-xl border border-gray-200 dark:border-dark-600" data-testid="media-bill">
    <summary class="flex cursor-pointer list-none flex-wrap items-center gap-x-3 gap-y-1 rounded-xl p-4">
      <Icon name="creditCard" size="md" class="text-primary-600 dark:text-primary-400" />
      <span class="font-semibold">{{ tr('费用明细', 'Charge breakdown') }}</span>
      <span class="max-w-full break-words text-xs text-gray-600 dark:text-gray-300">{{ summary }}</span>
      <Icon name="chevronDown" size="sm" class="ml-auto group-open:rotate-180" />
    </summary>
    <div class="space-y-4 px-4 pb-4">
      <p class="text-xs text-gray-600 dark:text-gray-300">
        {{ tr('实付 = 受理费 + 结算费 − 退款。预留金额不重复计费。', 'Net charge = acceptance fee + settled amount − refunds. Holds are not charged again.') }}
      </p>
      <dl class="grid grid-cols-2 gap-3 text-xs sm:grid-cols-3 lg:grid-cols-6">
        <div v-for="(name, key) in fields" :key="key" class="min-w-0">
          <dt class="text-gray-500 dark:text-gray-400">{{ name }}</dt>
          <dd class="mt-1 break-all text-sm font-medium tabular-nums" :title="billing[key]">{{ money(billing[key]) }}</dd>
        </div>
      </dl>
      <div v-if="billing.calculation?.items?.length" class="overflow-x-auto rounded-lg border border-gray-100 dark:border-dark-700">
        <table class="w-full min-w-max text-left text-xs tabular-nums">
          <thead class="bg-gray-50 text-gray-600 dark:bg-dark-800 dark:text-gray-300">
            <tr>
              <th>{{ tr('收费项', 'Charge') }}</th><th>{{ tr('单位', 'Unit') }}</th>
              <th>{{ tr('原始数量', 'Original quantity') }}</th><th>{{ tr('收费数量', 'Billed quantity') }}</th>
              <th>{{ tr('单价 USD', 'Price USD') }}</th><th>{{ tr('金额 USD', 'Amount USD') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(line, index) in billing.calculation.items" :key="index" class="border-t border-gray-100 dark:border-dark-700">
              <td :title="String(line.name)">{{ label(line.name) }}</td>
              <td :title="String(line.unit)">{{ label(line.unit) }}</td>
              <td>{{ Array.isArray(line.original) ? line.original.join(' + ') : line.original ?? '—' }}</td>
              <td>{{ line.quantity ?? '—' }}</td><td>{{ line.unit_price ?? '—' }}</td><td>{{ line.raw_amount ?? '—' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="flex flex-wrap gap-2 break-all text-xs text-gray-600 dark:text-gray-300">
        <span v-for="(values, key) in billing.quantities" :key="key" class="rounded bg-gray-50 p-1.5 dark:bg-dark-800" :title="String(key)">
          {{ label(key) }} · {{ values.join(' + ') }}
        </span>
      </div>
      <div class="space-y-1 break-all text-xs text-gray-500 dark:text-gray-400">
        <p v-if="billing.multiplier != null">{{ tr('媒体倍率 / 分时倍率', 'Media / time multiplier') }} ×{{ billing.multiplier }} / ×{{ billing.time_multiplier }}</p>
        <p v-if="billing.price_version">{{ tr('价格版本', 'Price version') }} <code>{{ billing.price_version }}</code></p>
      </div>
    </div>
  </details>
</template>

<style scoped>
th, td { @apply px-3 py-2.5; }
th { @apply font-medium; }
summary::-webkit-details-marker { display: none; }
</style>
