<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useStepUp } from '@/composables/useStepUp'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import { mediaAPI, type MediaTaskQuery, type MediaTaskRecord } from '@/api/media'
import BaseDialog from '@/components/common/BaseDialog.vue'

const stepUp = useStepUp()
const props = defineProps<{ rows: MediaTaskRecord[]; total: number; query: MediaTaskQuery; selected: string[] }>()
const emit = defineEmits<{ change: [value: string[]]; done: [] }>()
const { locale } = useI18n()
const tr = (zh: string, en: string) => locale.value.startsWith('zh') ? zh : en
type Preview = { ticket: string; count: number; skipped: Record<string,string>; reserved: string; previous: string; debit: string; refund: string; final: string }
const options = computed(() => ({
  query: tr('只读查询原上游任务','Query original job'),
  failed: tr('确认失败并退回','Fail and refund'),
  reserved: tr('按每笔原预留额核账','Charge original reserve'),
  amount: tr('统一最终实收额','Set final charge per task')
}))
const reason = ref(''), amount = ref(''), action = ref<keyof typeof options.value>('query')
const busy = ref(false), error = ref(''), opened = ref(false)
const preview = ref<Preview>(), results = ref<Record<string,string>>({})
const failed = computed(() => Object.keys(results.value).filter(id => results.value[id] === 'failed'))
const conflicts = computed(() => Object.keys(results.value).filter(id => results.value[id] === 'conflict'))
const success = computed(() => Object.values(results.value).filter(status => status === 'ok').length)
const finished = computed(() => preview.value && Object.keys(results.value).length === preview.value.count)
const pageIDs = computed(() => props.rows.filter(row => row.task.billing.state === 'manual_review').map(row => row.task.id))
const pageSelected = computed(() => pageIDs.value.length > 0 && pageIDs.value.every(id => props.selected.includes(id)))
const scope = computed(() => JSON.stringify({...props.query, page: 1, page_size: 1}))
watch(scope, () => { if (!busy.value) emit('change', []) })
function selectPage() {
  emit('change', pageSelected.value ? props.selected.filter(id => !pageIDs.value.includes(id)) : [...new Set([...props.selected, ...pageIDs.value])])
}
async function selectAll() {
  const snapshot = scope.value
  const ids = new Set<string>()
  busy.value = true
  error.value = ''
  try {
    for (let page = 1; page <= Math.ceil(props.total / 500); page++) {
      const result = await mediaAPI.taskPage(true, {...props.query, settlement_state: 'manual_review', page, page_size: 500})
      if (scope.value !== snapshot || result.total !== props.total) throw new Error(tr('筛选结果已变化，请刷新。','Selection changed. Refresh first.'))
      result.items.forEach(row => { if (row.task.billing.state === 'manual_review') ids.add(row.task.id) })
    }
    if (ids.size !== props.total) throw new Error(tr('数据已变化，请重新选择。','Data changed. Please reselect.'))
    emit('change', [...ids])
  } catch (err) { error.value = (err as Error).message }
  finally { busy.value = false }
}
async function prepare() {
  busy.value = true
  error.value = ''
  try {
    const body = { ids: [...props.selected], action: action.value, amount: amount.value, reason: reason.value.trim() }
    preview.value = (await apiClient.post<Preview>('/admin/media/reviews/preview', body)).data
    results.value = {}
    opened.value = true
  } catch (err) { error.value = (err as Error).message }
  finally { busy.value = false }
}
async function execute() {
  const batch = preview.value
  if (!batch || busy.value || !window.confirm(tr('确认按预览执行？资金操作不可自动撤销。','Confirm this preview? Financial changes cannot be automatically undone.'))) return
  const retry = finished.value ? failed.value : []
  busy.value = true
  error.value = ''
  try {
    for (let offset = 0; offset < batch.count; offset += 25) {
      const result = await stepUp.run(() => apiClient.post<Record<string,string>>('/admin/media/reviews/execute', { ticket: batch.ticket, offset, retry }))
      Object.assign(results.value, result.data)
    }
    emit('change', [...failed.value])
    emit('done')
  } catch (err) { error.value = (err as Error).message }
  finally { busy.value = false }
}
</script>

<template>
  <section class="space-y-3 border-y border-amber-200 bg-amber-50/50 p-4 text-sm dark:border-amber-800 dark:bg-amber-950/20">
    <div class="flex flex-wrap items-center gap-3">
      <button class="btn btn-secondary" :disabled="busy" @click="selectPage">{{ pageSelected ? tr('取消本页','Unselect page') : tr('选择本页','Select page') }}</button>
      <button class="btn btn-secondary" :disabled="busy || total > 5000" @click="selectAll">{{ tr('选择全部筛选结果','Select all results') }} ({{ total }})</button>
      <span>{{ tr('已选','Selected') }} {{ selected.length }} / 5000</span>
      <button :disabled="busy" class="text-primary-600" @click="emit('change',[])">{{ tr('清空','Clear') }}</button>
    </div>
    <div v-if="selected.length" class="flex flex-wrap gap-2">
      <select v-model="action" :disabled="busy" class="input !w-auto"><option v-for="(label,key) in options" :key="key" :value="key">{{ label }}</option></select>
      <input v-if="action==='amount'" v-model="amount" :disabled="busy" class="input !w-44" :placeholder="tr('每笔实收 USD','USD per task')" inputmode="decimal" />
      <input v-model="reason" :disabled="busy" class="input min-w-44 flex-1" :placeholder="tr('必填：核对原因及凭据说明','Required: reason and evidence')" maxlength="2000" />
      <button class="btn btn-primary" :disabled="busy || !reason.trim() || (action==='amount' && !amount)" @click="prepare">{{ tr('核对预览','Preview') }}</button>
    </div>
    <p v-if="error && !opened" role="alert" class="text-red-600">{{ error }}</p>
    <BaseDialog :show="opened" :title="tr('批量核对预览','Batch review')" @close="!busy && (opened=false)">
      <div v-if="preview" class="space-y-4 text-sm">
        <p class="font-medium">{{ options[action] }} · {{ preview.count }} {{ tr('笔可处理','eligible') }} · {{ Object.keys(preview.skipped).length }} {{ tr('笔跳过','skipped') }}</p>
        <p class="break-words">{{ reason }}</p>
        <div class="grid grid-cols-2 gap-2 rounded-lg bg-gray-50 p-4 tabular-nums dark:bg-dark-800">
          <span>{{ tr('原预留','Reserved') }}</span><b>${{ preview.reserved }}</b>
          <span>{{ tr('已收取','Received') }}</span><b>${{ preview.previous }}</b>
          <span>{{ tr('补扣','Debit') }}</span><b>${{ preview.debit }}</b>
          <span>{{ tr('退回已扣','Refund charges') }}</span><b>${{ preview.refund }}</b>
          <span>{{ tr('最终实收','Final') }}</span><b>${{ preview.final }}</b>
        </div>
        <p>{{ action==='query' ? tr('只查询原任务，不重新生成。后续按原有规则处理实际结果。','No resubmission. Original settlement rules apply to the result.') : tr('核账不代表成品已交付。任务变更将被跳过。','Settlement does not imply delivery. Changed tasks are skipped.') }}</p>
        <div class="max-h-40 overflow-y-auto break-all text-xs">
          <p v-for="(why,id) in preview.skipped" :key="id">{{ id }} · {{ why }}</p>
          <p v-for="id in conflicts" :key="id">{{ id }} · {{ tr('状态冲突','Conflict') }}</p>
          <p v-for="id in failed" :key="id">{{ id }} · {{ tr('处理失败','Failed') }}</p>
        </div>
        <p role="status">{{ tr('成功','Succeeded') }} {{ success }} · {{ tr('冲突','Conflicts') }} {{ conflicts.length }} · {{ tr('失败','Failed') }} {{ failed.length }}</p>
        <p v-if="error" role="alert" class="text-red-600">{{ error }}</p>
        <button v-if="!finished || failed.length" class="btn btn-primary" :disabled="busy || preview.count===0" @click="execute">{{ finished ? tr('只重试失败项','Retry failed only') : tr('确认并执行','Confirm and execute') }}</button>
      </div>
    </BaseDialog>
    <TotpStepUpDialog :controller="stepUp" />
  </section>
</template>
