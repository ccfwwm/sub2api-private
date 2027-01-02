<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminAPI } from '@/api/admin'
import { mediaAPI, type MediaPricingStatus } from '@/api/media'
import type { Account, AccountListItem, AdminGroup } from '@/types'
import { accountMediaCapabilities, type MediaCapability } from '@/types/media'
import MediaAccountModelsEditor from '@/components/account/MediaAccountModelsEditor.vue'
import { useMediaText } from './useMediaText'
import BaseDialog from '@/components/common/BaseDialog.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useStepUp, isStepUpCancelled } from '@/composables/useStepUp'

const tr = useMediaText()
const modelEditor = ref<InstanceType<typeof MediaAccountModelsEditor>>()
const route = useRoute(), router = useRouter(), stepUp = useStepUp()
const accounts = ref<AccountListItem[]>([]), account = ref<Account | null>(null)
const models = ref<MediaCapability[]>([]), search = ref(''), page = ref(1), total = ref(0)
const loading = ref(false), saving = ref(false), error = ref(''), notice = ref(''), listError = ref('')
const pricing = ref<MediaPricingStatus[]>([]), pricingError = ref(''), pricingLoading = ref(false)
const group = ref(''), scopeGroup = ref(String(route.query.group_id || ''))
const groups = ref<AdminGroup[]>([]), groupsError = ref(''), listLoading = ref(false)
const editorOpen = ref(false)
const toggling = ref<number | null>(null)
const dirty = computed(() => account.value && JSON.stringify(models.value) !== JSON.stringify(accountMediaCapabilities(account.value.extra, account.value.credentials)))
let generation = 0, listGeneration = 0, priceGeneration = 0, loadingId = 0
async function list() {
  const version = ++listGeneration
  listError.value = ''; listLoading.value = true
  try {
    const result = await adminAPI.accounts.list(page.value, 20, { platform: 'imagevideo', search: search.value, ...(scopeGroup.value ? { group: scopeGroup.value } : {}) })
    if (version !== listGeneration) return
    accounts.value = result.items; total.value = result.total
  } catch (cause) { if (version === listGeneration) listError.value = (cause as Error).message }
  finally { if (version === listGeneration) listLoading.value = false }
}
async function load(id: number) {
  if (loading.value && loadingId === id) return
  const version = ++generation
  editorOpen.value = true
  loadingId = id
  loading.value = true; account.value = null; error.value = ''; notice.value = ''; models.value = []; pricing.value = []; ++priceGeneration
  if (!Number.isSafeInteger(id) || id <= 0) { loading.value = false; error.value = '无效的账号 ID'; return }
  try {
    const loaded = await adminAPI.accounts.getById(id)
    if (version !== generation) return
    if (loaded.platform !== 'imagevideo') throw new Error('请选择图片音频视频账号。')
    account.value = loaded; models.value = accountMediaCapabilities(loaded.extra, loaded.credentials)
    group.value = loaded.group_ids?.includes(Number(scopeGroup.value)) ? scopeGroup.value : String(loaded.group_ids?.[0] || '')
    if (!accounts.value.length && !scopeGroup.value) scopeGroup.value = group.value
    void loadPricing()
  } catch (cause) { if (version === generation) error.value = (cause as Error).message }
  finally { if (version === generation) loading.value = false }
}
function closeEditor() {
  if (saving.value || (dirty.value && !window.confirm(tr('模型配置尚未保存，确定放弃修改？', 'Discard unsaved model changes?')))) return
  ++generation; ++priceGeneration
  editorOpen.value = false; loading.value = false; account.value = null; models.value = []
  void router.replace({ query: { ...route.query, account_id: undefined } })
}
function choose(id: number) {
  if (!id) return
  if (dirty.value && !window.confirm(tr('当前模型配置尚未保存，切换账号会放弃这些修改。', 'Switch accounts and discard model changes?'))) return
  void router.replace({ query: { ...route.query, group_id: scopeGroup.value || undefined, account_id: String(id) } })
  if (account.value?.id !== id) void load(id)
}
async function toggleActive(row: AccountListItem) {
  const previous = row.status
  toggling.value = row.id
  try { const updated = await adminAPI.accounts.toggleStatus(row.id, previous === 'active' ? 'inactive' : 'active'); accounts.value = accounts.value.map(item => item.id === row.id ? { ...item, status: updated.status } : item); if (account.value?.id === row.id) account.value = { ...account.value, status: updated.status } }
  catch (cause) { listError.value = (cause as Error).message }
  finally { toggling.value = null }
}
async function toggleSchedule(row: AccountListItem) {
  const previous = row.schedulable
  toggling.value = row.id
  try { const updated = await adminAPI.accounts.setSchedulable(row.id, !previous); accounts.value = accounts.value.map(item => item.id === row.id ? { ...item, schedulable: updated.schedulable } : item); if (account.value?.id === row.id) account.value = { ...account.value, schedulable: updated.schedulable } }
  catch (cause) { listError.value = (cause as Error).message }
  finally { toggling.value = null }
}
async function chooseGroup(value: string) {
  if (dirty.value && !window.confirm(tr('当前模型配置尚未保存，切换分组会放弃这些修改。', 'Switch groups and discard model changes?'))) return
  ++generation; ++priceGeneration; ++listGeneration; loading.value = false; account.value = null; models.value = []; pricing.value = []
  scopeGroup.value = value; group.value = value; page.value = 1
  await router.replace({ query: { ...route.query, group_id: value || undefined, account_id: undefined } })
  await list()
}
async function initialize() {
  groupsError.value = ''
  try {
    groups.value = (await adminAPI.groups.getAllIncludingInactive()).filter(item => ['imagevideo', 'composite'].includes(item.platform))
  } catch (cause) { groupsError.value = (cause as Error).message }
  if (route.query.account_id) await load(Number(route.query.account_id))
  else if (!scopeGroup.value) scopeGroup.value = String(groups.value[0]?.id || '')
  await list()
}
async function save() {
  if (!account.value) return
  const id = account.value.id, version = generation
  const original = JSON.stringify(accountMediaCapabilities(account.value.extra, account.value.credentials))
  const submitted = JSON.parse(JSON.stringify(models.value)) as MediaCapability[]
  saving.value = true; error.value = ''; notice.value = ''
  try {
    await stepUp.run(async () => {
      const latest = await adminAPI.accounts.getById(id)
      if (JSON.stringify(accountMediaCapabilities(latest.extra, latest.credentials)) !== original) throw new Error(tr('账号模型已被其他操作更新，请刷新后重新编辑。', 'Account models changed. Reload and review before saving.'))
      if (version !== generation || !editorOpen.value) return
      if (JSON.stringify(latest.group_ids) !== JSON.stringify(account.value?.group_ids)) throw new Error(tr('账号所属分组已变更，请刷新后核对。', 'Account groups changed. Refresh to review.'))
      await modelEditor.value?.verifyBindings?.(submitted)
      if (version !== generation || !editorOpen.value) return
      const updated = await adminAPI.accounts.update(id, { extra: { ...latest.extra, media_models: submitted } })
      if (generation !== version) return
      account.value = updated; models.value = accountMediaCapabilities(updated.extra, updated.credentials)
      accounts.value = accounts.value.map(row => row.id === id ? { ...row, extra: updated.extra } : row)
      notice.value = tr('账号模型已保存。', 'Account models saved.'); void loadPricing()
    })
  } catch (cause) { if (generation === version && !isStepUpCancelled(cause)) error.value = (cause as Error).message }
  finally { saving.value = false }
}
async function loadPricing() {
  const version = ++priceGeneration
  pricing.value = []; pricingError.value = ''; pricingLoading.value = false
  if (!account.value || !group.value) return
  pricingLoading.value = true
  try { const rows = await mediaAPI.pricingStatus(Number(group.value), account.value.id); if (version === priceGeneration) pricing.value = rows }
  catch (cause) { if (version === priceGeneration) pricingError.value = (cause as Error).message }
  finally { if (version === priceGeneration) pricingLoading.value = false }
}
const pricesByModel = computed(() => {
  const byModel = new Map<string, MediaPricingStatus[]>()
  for (const row of pricing.value) {
    const entries = byModel.get(row.model) || []
    entries.push(row)
    byModel.set(row.model, entries)
  }
  return byModel
})
function pricingLabel(row: MediaPricingStatus) {
  if (!row.matched) return row.reason === 'price_conflict' ? tr('定价冲突', 'Price conflict') : tr('未匹配价格', 'Missing price')
  const [scope, id] = (row.price_id || '').split(':')
  if (scope === 'group') return tr('分组价', 'Group price') + ' #' + id
  if (scope === 'channel') return tr('渠道价', 'Channel price') + ' #' + id
  return tr('已匹配', 'Matched')
}
function modelSummary(row: AccountListItem) {
  const caps = accountMediaCapabilities(row.extra, row.credentials)
  const latest = (row.extra as Record<string, unknown> | undefined)?.media_last_test as Record<string, unknown> | undefined
  return { total: caps.length, enabled: caps.filter(cap => cap.enabled).length, latest: latest ? `${String(latest.model || '')} · ${String(latest.status || '')}` : tr('未测试', 'Untested') }
}
watch(() => route.query.account_id, id => {
  if (Number(id) > 0 && Number(id) !== account.value?.id) void load(Number(id))
  else if (!id && editorOpen.value) closeEditor()
})
const accountRows = computed(() => accounts.value.map(row => ({ row, ...modelSummary(row) })))
onMounted(() => { void initialize() })
</script>
<template>
  <section class="space-y-4" aria-label="账号媒体模型">
    <div class="card space-y-4 overflow-hidden border-t-2 border-t-primary-400 p-4 sm:p-5">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 class="text-base font-semibold">{{ tr('账号与模型', 'Accounts and models') }}</h2>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-300">{{ tr('选择账号配置公开模型、上游映射与转换规则。点击状态可切换账号或调度。', 'Choose an account to manage model mappings and conversions. Click a status to toggle availability or scheduling.') }}</p>
        </div>
      </div>
      <div class="flex flex-wrap items-end gap-3">
      <label class="min-w-0 basis-full text-sm sm:min-w-44 sm:max-w-sm sm:flex-1">{{ tr('分组', 'Group') }}
        <select class="input mt-1" aria-label="账号模型分组" :value="scopeGroup" :disabled="saving" @change="chooseGroup(($event.target as HTMLSelectElement).value)">
          <option value="">{{ tr('全部媒体分组', 'All media groups') }}</option>
          <option v-for="item in groups" :key="item.id" :value="String(item.id)">{{ item.name }}{{ item.status === 'active' ? '' : tr('（已停用）', ' (Disabled)') }}</option>
        </select>
      </label>
      <form class="flex min-w-0 basis-full items-end gap-2 sm:min-w-52 sm:max-w-md sm:flex-1" @submit.prevent="page = 1; list()">
        <label class="min-w-0 flex-1 text-sm">{{ tr('搜索账号', 'Account search') }}<input v-model="search" type="search" :placeholder="tr('输入账号名称', 'Account name')" class="input mt-1" /></label>
        <button class="btn btn-secondary" :disabled="listLoading">{{ tr('搜索', 'Search') }}</button>
      </form>
      <div class="ml-auto flex flex-wrap items-center gap-2 text-xs text-gray-500">
        <span role="status">{{ listLoading ? tr('加载中…', 'Loading…') : total + tr(' 个账号 · 第 ', ' accounts · ') + page + ' / ' + Math.max(1, Math.ceil(total / 20)) + tr(' 页','') }}</span>
        <button class="btn btn-secondary" :disabled="listLoading || page <= 1" @click="page--; list()">{{ tr('上一页', 'Previous') }}</button>
        <button class="btn btn-secondary" :disabled="listLoading || page * 20 >= total" @click="page++; list()">{{ tr('下一页', 'Next') }}</button>
      </div>
    </div>
    </div>
    <p v-if="groupsError" role="alert" class="text-red-600">分组列表：{{ groupsError }} <button class="underline" @click="initialize">{{ tr('重新加载', 'Reload') }}</button></p>
    <p v-if="!listLoading && !listError && !accounts.length && !account" class="rounded-lg border border-dashed bg-white p-6 text-sm text-gray-500 dark:bg-dark-800">{{ tr('当前分组没有媒体账号。请选择其他分组，或在账号管理中添加图片音频视频账号。', 'No media accounts in this group. Choose another group or add a media account.') }}</p>
    <p v-if="listError" role="alert" class="text-red-600">账号列表：{{ listError }}</p>
    <div v-if="accounts.length" class="card overflow-x-auto" data-testid="media-account-list">
      <table class="w-full text-left text-sm">
        <thead class="bg-gray-50 text-xs text-gray-500 dark:bg-dark-700 dark:text-gray-300">
          <tr><th>{{ tr('账号', 'Name') }}</th><th>{{ tr('账号状态', 'Account') }}</th><th>{{ tr('调度状态', 'Scheduling') }}</th><th>{{ tr('已启用 / 模型数', 'Enabled / Total') }}</th><th>{{ tr('最近测试', 'Last test') }}</th><th>{{ tr('操作', 'Actions') }}</th></tr>
        </thead>
        <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
          <tr v-for="{ row, enabled, total: count, latest } in accountRows" :key="row.id" class="transition-colors hover:bg-primary-50/50 dark:hover:bg-dark-700">
            <td><button class="text-left font-medium text-primary-700 hover:underline dark:text-primary-300" aria-haspopup="dialog" @click="choose(row.id)">{{ row.name }} <span class="ml-1 text-xs text-gray-500">#{{ row.id }}</span></button></td>
            <td><button class="rounded-full px-2.5 py-1 text-xs" :class="row.status === 'active' ? 'bg-green-50 text-green-700 dark:bg-green-950 dark:text-green-300' : 'bg-gray-100 text-gray-600'" :disabled="toggling !== null" :aria-pressed="row.status === 'active'" @click="toggleActive(row)">{{ row.status === 'active' ? tr('已启用', 'Enabled') : row.status === 'inactive' ? tr('已关闭', 'Disabled') : row.status }}</button></td>
            <td><button class="rounded-full px-2.5 py-1 text-xs" :class="row.schedulable ? 'bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-300' : 'bg-gray-100 text-gray-600'" :disabled="toggling !== null" :aria-pressed="row.schedulable" @click="toggleSchedule(row)">{{ row.schedulable ? tr('参与调度', 'Scheduled') : tr('不参与调度', 'Excluded') }}</button></td>
            <td class="tabular-nums">{{ enabled }} <span class="text-gray-500">/ {{ count }}</span>
              <div class="mt-1 h-1 w-16 overflow-hidden rounded bg-gray-100 dark:bg-dark-600" aria-hidden="true"><div class="h-full rounded bg-teal-500" :style="{ width: count ? (enabled / count * 100) + '%' : '0%' }" /></div></td>
            <td class="text-xs">{{ latest }}</td>
            <td><button class="btn btn-sm btn-secondary text-primary-700 dark:text-primary-300" aria-haspopup="dialog" @click="choose(row.id)">{{ tr('编辑模型', 'Edit models') }}</button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <BaseDialog :show="editorOpen" :title="account ? account.name + ' · #' + account.id : tr('账号模型', 'Account models')" width="workspace" close-on-click-outside @close="closeEditor">
      <p v-if="loading" role="status" class="py-8 text-center text-sm text-gray-500">{{ tr('正在读取账号…', 'Loading account…') }}</p>
      <div v-else-if="account" class="space-y-4">
      <fieldset :disabled="saving" class="min-w-0"><MediaAccountModelsEditor ref="modelEditor" :key="account.id" v-model="models" :account="account" :account-id="account.id" :group-options="groups" :base-url="String(account.credentials?.base_url || '')" /></fieldset>
      <section class="space-y-3 rounded-xl border p-4 dark:border-dark-600" aria-label="渠道定价匹配">
        <div class="flex flex-wrap items-center justify-between gap-3"><h3 class="font-semibold">{{ tr('渠道定价匹配', 'Matched pricing') }}</h3><RouterLink class="text-primary-600" to="/admin/channels/pricing">{{ tr('前往渠道定价', 'View channel pricing') }}</RouterLink></div>
        <p class="text-sm text-gray-500">{{ tr('按公开模型名精确匹配，区分大小写；分组价格优先，0 为有效价格。此处展示已保存配置的匹配状态。', 'Exact, case-sensitive public model names. Group prices take precedence. Zero is valid. Only saved settings are shown.') }}</p>
        <label class="text-sm">{{ tr('查看分组', 'Group') }}<select v-model="group" class="input mt-1 block max-w-md" @change="loadPricing"><option value="">{{ tr('请选择分组', 'Select a group') }}</option><option v-for="id in account.group_ids" :key="id" :value="String(id)">{{ account.groups?.find(item=>item.id===id)?.name || '#' + id }}</option></select></label>
        <p v-if="pricingLoading">{{ tr('正在匹配…', 'Matching…') }}</p><p v-else-if="pricingError" role="alert" class="text-red-600">定价状态暂不可用：{{ pricingError }} <button class="underline" @click="loadPricing">{{ tr('重试', 'Retry') }}</button></p>
        <dl v-else class="max-h-80 divide-y overflow-auto dark:divide-dark-600">
          <div v-for="model in models" :key="model.model" class="grid gap-2 py-2.5 text-sm sm:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
            <dt class="break-all font-medium">{{ model.model }}</dt>
            <dd class="flex flex-wrap gap-2 text-xs">
              <span v-if="!group" class="text-gray-500">{{ tr('账号未关联分组', 'No linked group') }}</span>
              <span v-else-if="!pricesByModel.get(model.model)?.length" class="text-gray-500">{{ tr('保存模型并配置请求操作后匹配', 'Save model settings to match prices') }}</span>
              <span v-for="row in pricesByModel.get(model.model)" :key="row.operation" class="rounded-md px-2.5 py-1" :title="row.price_id"
                :class="row.matched ? 'bg-teal-50 text-teal-800 dark:bg-teal-950/40 dark:text-teal-200' : 'bg-amber-50 text-amber-800 dark:bg-amber-950/40 dark:text-amber-200'">
                {{ row.operation }} · {{ pricingLabel(row) }}
              </span>
            </dd>
          </div>
        </dl>
      </section>
      </div>
      <template #footer>
        <p v-if="error" role="alert" class="mr-auto text-sm text-red-600">{{ error }}</p>
        <p v-else-if="dirty" class="mr-auto text-xs text-amber-600">{{ tr('有未保存修改', 'Unsaved changes') }}</p>
        <p v-else-if="notice" role="status" class="mr-auto text-sm text-green-700">{{ notice }}</p>
        <button class="btn btn-secondary" :disabled="saving" @click="closeEditor">{{ tr('关闭', 'Close') }}</button>
        <button v-if="account" class="btn btn-primary" :disabled="saving || !dirty" @click="save">{{ saving ? tr('保存中…', 'Saving…') : tr('保存账号模型', 'Save account models') }}</button>
      </template>
    </BaseDialog>
    <TotpStepUpDialog :controller="stepUp" />
  </section>
</template>

<style scoped>
th, td { padding: .75rem 1rem; white-space: nowrap; }
td:first-child { min-width: 12rem; white-space: normal; overflow-wrap: anywhere; }
@media (prefers-reduced-motion: no-preference) {
  td button { transition: color 150ms, background-color 150ms, transform 150ms cubic-bezier(.22,1,.36,1); }
  td button:active { transform: scale(.98); }
}
@media (max-width: 767px) {
  table, tbody { display: block; }
  thead { display: none; }
  tr { display: grid; grid-template-columns: minmax(0,1fr) auto; align-items: center; gap: .75rem; padding: 1rem; }
  td, td:first-child { padding: 0; min-width: 0; white-space: normal; overflow-wrap: anywhere; }
  td:nth-child(6) { grid-area: 1 / 2; }
  td:nth-child(4)::before { content: '已启用 '; color: #64748b; }
  td:nth-child(5) { grid-column: span 2; }
  td:nth-child(5)::before { content: '最近测试 · '; color: #64748b; }
}
</style>
