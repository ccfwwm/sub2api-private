<script setup lang="ts">
import { computed } from 'vue'
import { useMediaText } from './useMediaText'

const props = defineProps<{ result: unknown; draft?: boolean }>()
const tr = useMediaText()
type Row = Record<string, unknown>
function object(value: unknown): Row {
  return value && typeof value === 'object' && !Array.isArray(value) ? value as Row : {}
}
const rows = (value: unknown) => Array.isArray(value) ? value.map(object) : []
const response = computed(() => object(props.result))
const effective = computed(() => object(response.value.effective))
const changes = computed(() => rows(response.value.override_diff))
const plan = computed(() => rows(response.value.material_plan))
const unresolved = computed(() => response.value.request_complete === false || rows(response.value.measurement_required).length > 0)
const limit = computed(() => object(response.value.pricing).maximum_charge)
const sources = computed(() => {
  const names: Record<string, string> = {
    template: tr('模板', 'Template'), account_model: tr('账号模型', 'Account model'),
    group_default: tr('分组默认', 'Group default'), group_model: tr('分组与模型', 'Group and model'),
    group_model_account: tr('指定账号', 'Account override')
  }
  return rows(response.value.rule_provenance).map(row => names[String(row.scope || row.source)] || tr('其他规则', 'Other rule'))
})
// Do not repeat prompts, signed URLs, or encoded media in the compact view.
function summarize(path: unknown, value: unknown, present: unknown) {
  if (present === false) return '—'
  if (Array.isArray(value)) return '[' + value.length + ']'
  if (value === null) return 'null'
  if (typeof value === 'object') return '{…}'
  if (typeof value === 'boolean' || typeof value === 'number') return String(value)
  if (/^(seconds|duration|n|resolution|quality|ratio|size|aspect_ratio)$/.test(String(path)) && /^[\w.:/-]{1,32}$/.test(String(value))) return String(value)
  return tr('已设置', 'Set')
}
</script>

<template>
  <section class="space-y-3 rounded-xl border border-teal-200 bg-teal-50/40 p-4 text-sm dark:border-teal-800 dark:bg-teal-950/20" data-testid="conversion-summary">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h4 class="font-semibold text-teal-800 dark:text-teal-200">{{ draft ? tr('草稿转换预览', 'Draft conversion') : tr('已生效规则预览', 'Active configuration preview') }}</h4>
      <span class="text-xs text-gray-500 dark:text-gray-300">{{ tr('未创建任务 · 未扣费', 'No task created · No charge') }}</span>
    </div>
    <p v-if="unresolved" class="text-amber-700 dark:text-amber-300">{{ tr('素材尚待验证，请求和估价不完整。', 'Some materials still need verification. Request and pricing are incomplete.') }}</p>
    <dl class="grid gap-2 sm:grid-cols-3">
      <div class="min-w-0 rounded-lg bg-white p-3 dark:bg-dark-800">
        <dt class="text-xs text-gray-500 dark:text-gray-300">{{ tr('公开模型 → 上游模型', 'Public → upstream model') }}</dt>
        <dd class="mt-1 break-all font-medium">{{ effective.model || object(response.normalized).model || '—' }} → {{ effective.upstream_model || object(response.request).model || '—' }}</dd>
      </div>
      <div class="min-w-0 rounded-lg bg-white p-3 dark:bg-dark-800">
        <dt class="text-xs text-gray-500 dark:text-gray-300">{{ tr('规则来源', 'Rule sources') }}</dt>
        <dd class="mt-1 break-words">{{ sources.join(' → ') || (draft ? tr('编辑中的模板', 'Draft template') : '—') }}</dd>
      </div>
      <div class="min-w-0 rounded-lg bg-white p-3 dark:bg-dark-800">
        <dt class="text-xs text-gray-500 dark:text-gray-300">{{ tr('最高费用 · 未锁价', 'Maximum · Estimate only') }}</dt>
        <dd class="mt-1 font-semibold tabular-nums">{{ draft ? tr('草稿不估价', 'No draft quote') : unresolved || limit == null ? tr('待验证', 'Not verified') : '$' + limit }}</dd>
      </div>
    </dl>
    <ul v-if="changes.length" class="max-h-52 divide-y divide-teal-100 overflow-auto text-xs dark:divide-dark-600">
      <li v-for="(change, i) of changes" :key="i" class="flex flex-wrap items-center gap-2 py-2">
        <span class="rounded bg-teal-100 px-2 py-1 text-teal-800 dark:bg-teal-950 dark:text-teal-200">{{ change.phase === 'wire' ? tr('发送前', 'Before sending') : tr('计价前', 'Before pricing') }}</span>
        <code class="min-w-0 break-all">{{ change.path }}</code>
        <span class="ml-auto">{{ summarize(change.path, change.before, change.before_present) }} → {{ summarize(change.path, change.after, change.after_present) }}</span>
      </li>
    </ul>
    <ul v-if="plan.length" class="flex flex-wrap gap-2 text-xs">
      <li v-for="(item, i) of plan" :key="i" class="rounded bg-white px-2 py-1 dark:bg-dark-800">{{ item.kind }} · {{ item.source }} → {{ item.will_r2 ? tr('私有存储', 'Private storage') : tr('保留来源', 'Original source') }}</li>
    </ul>
  </section>
</template>
