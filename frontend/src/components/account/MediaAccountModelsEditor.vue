<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { mediaProtocolsAPI } from '@/api/media-protocols'
import type { MediaConfigRecord } from '@/api/media'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { mediaAPI } from '@/api/media'
import AccountTestModal from '@/components/admin/account/AccountTestModal.vue'
import MediaParameterRulesEditor from '@/components/media/MediaParameterRulesEditor.vue'
import { accountMediaCapabilities, newMediaCapability, type MediaCapability } from '@/types/media'
import type { Account } from '@/types'
const props = defineProps<{ modelValue: MediaCapability[]; accountId?: number; account?: Account; groupIds?: number[]; baseUrl: string; apiKey?: string }>()
const emit = defineEmits<{ 'update:modelValue': [MediaCapability[]] }>()
const { locale } = useI18n()
const tr = (zh: string, en: string) => (locale?.value ?? 'zh').startsWith('zh') ? zh : en
const candidates = ref<string[]>([]), error = ref(''), loading = ref(false), selected = ref(''), manualModel = ref('')
const modelSearch = ref(''), modelStatusFilter = ref(''), modelTypeFilter = ref(''), modelTemplateFilter = ref(''), modelPage = ref(1), modelPageSize = 10
const retryAfterRemaining = ref(0)
let retryTimer: ReturnType<typeof setInterval> | undefined
const advanced = ref<number | null>(null), testingModel = ref<string | null>(null)
const templates = ref<MediaConfigRecord[]>([])
const importNotice = ref(''), bulkTemplate = ref(''), selectedModels = ref<string[]>([])
const effectiveTemplates = ref<Record<string, string>>({})
const effectiveTemplateState = ref<'idle' | 'loading' | 'loaded' | 'error'>('idle')
const effectiveCatalog = ref<Record<number, Array<Record<string, unknown>>>>({})
const pricingRows = ref<Record<number, Array<{ model: string; matched: boolean; operation: string }>>>({})
const selectedGroup = ref<number>(Number(props.groupIds?.[0] || props.account?.group_ids?.[0] || 0))
const groupIDs = computed(() => [...new Set((props.groupIds?.length ? props.groupIds : props.account?.group_ids || []).map(Number).filter(id => id > 0))])
const modelDirectory = computed(() => {
  const rows = effectiveCatalog.value[selectedGroup.value] || []
  const prices = pricingRows.value[selectedGroup.value] || []
  const priced = new Set(prices.filter(item => item.matched).map(item => item.model))
  return rows.map(cap => {
    const model = String(cap.model || ''), ref = cap.template_ref as { id?: string; version?: number } | undefined
    const execution = cap.execution_template as { name?: string; status?: string } | undefined
    const operations = Array.isArray(cap.operations) ? cap.operations.map(String) : []
    const enabled = cap.enabled !== false && !!ref && execution?.status !== 'disabled' && operations.length > 0 && priced.has(model)
    return { model, upstream: String(cap.upstream_model || model), mediaType: String(cap.media_type || ''), operations, template: ref, templateName: execution?.name || ref?.id || '', enabled, reason: !ref ? '缺少模板' : execution?.status === 'disabled' ? '模板已停用' : !operations.length ? '缺少操作' : !priced.has(model) ? '缺少有效价格' : '' }
  }).filter(item => item.model)
})
onMounted(async () => {
  try {
    templates.value = await mediaProtocolsAPI.list('templates')
    await loadEffectiveTemplates()
  } catch (e) {
    effectiveTemplateState.value = 'error'
    error.value = (e as Error).message
  }
})
onUnmounted(() => { if (retryTimer) clearInterval(retryTimer) })
const val = (e: Event) => (e.target as HTMLInputElement).value
const csv = (s: string) => s.split(/[,，\n]/).map(v => v.trim()).filter(Boolean)
const saved = computed(() => props.account && accountMediaCapabilities(props.account.extra, props.account.credentials))
const canTest = computed(() => !!props.account && JSON.stringify(saved.value) === JSON.stringify(props.modelValue) && props.baseUrl === String(props.account.credentials?.base_url || '') && (!props.apiKey || props.apiKey === props.account.credentials?.api_key))
const mappingConflict = computed(() => props.account && props.modelValue.some(c => {
  const mapping = props.account?.credentials?.model_mapping as Record<string, string> | undefined
  return mapping?.[c.model] && mapping[c.model] !== c.upstream_model
}))
const filteredModels = computed(() => props.modelValue.filter(c => {
  const query = modelSearch.value.trim().toLowerCase()
  const templateState = c.template_ref ? 'bound' : 'missing'
  return (!query || `${c.model} ${c.upstream_model}`.toLowerCase().includes(query)) &&
    (!modelStatusFilter.value || (modelStatusFilter.value === 'enabled' ? c.enabled : !c.enabled)) &&
    (!modelTypeFilter.value || c.media_type === modelTypeFilter.value) &&
    (!modelTemplateFilter.value || templateState === modelTemplateFilter.value)
}))
const modelPages = computed(() => Math.max(1, Math.ceil(filteredModels.value.length / modelPageSize)))
const pagedModels = computed(() => filteredModels.value.slice((modelPage.value - 1) * modelPageSize, modelPage.value * modelPageSize))
function edit(index: number, fn: (c: MediaCapability) => void) { const model = pagedModels.value[index]; const actual = model ? props.modelValue.findIndex(item => item.model === model.model) : index; const all: MediaCapability[] = JSON.parse(JSON.stringify(props.modelValue)); if (actual < 0 || !all[actual]) return; fn(all[actual]); emit('update:modelValue', all) }
function removeModel(model: string) { emit('update:modelValue', props.modelValue.filter(item => item.model !== model)) }
function add(model = '') { if (model && props.modelValue.some(c => c.model === model)) return; emit('update:modelValue', [...props.modelValue, newMediaCapability(model)]); advanced.value = null }
function modelID(c: MediaCapability, value: string) { c.model = value }
watch([modelSearch, modelStatusFilter, modelTypeFilter, modelTemplateFilter], () => { modelPage.value = 1 })
watch(modelPages, pages => { if (modelPage.value > pages) modelPage.value = pages })
async function sync() {
  loading.value = true; error.value = ''
  try {
    let discovered: string[]
    if (props.accountId && !props.apiKey && props.baseUrl === String(props.account?.credentials?.base_url || '') && typeof adminAPI.accounts.getMediaModelCandidates === 'function') {
      const rows = await adminAPI.accounts.getMediaModelCandidates(props.accountId)
      discovered = rows.map(row => row.model_id)
    } else {
      const result = props.accountId && !props.apiKey && props.baseUrl === String(props.account?.credentials?.base_url || '') ? await adminAPI.accounts.syncUpstreamModels(props.accountId) : await adminAPI.accounts.syncUpstreamModelsPreview({platform:'imagevideo',type:'apikey',base_url:props.baseUrl,api_key:props.apiKey || String(props.account?.credentials?.api_key || '')})
      discovered = result.models
    }
    candidates.value = [...new Set([...discovered, ...modelDirectory.value.map(item => item.model), ...props.modelValue.map(item => item.model)])].filter(Boolean)
    importNotice.value = tr(`发现 ${discovered.length} 个模型，候选列表已刷新。请选择后再添加，未自动写入账号。`, `Found ${discovered.length} models. The candidate list was refreshed. Choose models to add; nothing was written automatically.`)
  } catch (e) {
    const failure = e as { status?: number; code?: string | number; reason?: string; retryAfterSeconds?: number; message?: string }
    const retrySeconds = Math.max(0, Math.min(24 * 60 * 60, Number(failure.retryAfterSeconds) || 0))
    if (retrySeconds > 0) {
      retryAfterRemaining.value = retrySeconds
      if (retryTimer) clearInterval(retryTimer)
      retryTimer = setInterval(() => {
        retryAfterRemaining.value = Math.max(0, retryAfterRemaining.value - 1)
        if (retryAfterRemaining.value === 0 && retryTimer) {
          clearInterval(retryTimer)
          retryTimer = undefined
        }
      }, 1000)
    }
    if (failure.reason === 'UPSTREAM_RATE_LIMITED') {
      error.value = retrySeconds > 0
        ? tr(`上游模型列表接口触发 429 限流，请 ${retrySeconds} 秒后手动重试。未自动重试。`, `The upstream model-list endpoint returned 429. Retry manually in ${retrySeconds} seconds; no automatic retry was sent.`)
        : tr('上游模型列表接口触发 429 限流，请稍后手动重试。未自动重试。', 'The upstream model-list endpoint returned 429. Retry manually later; no automatic retry was sent.')
    } else if (failure.code === 'RATE_LIMITED') {
      error.value = retrySeconds > 0
        ? tr(`Sub2API 管理接口触发限流，请 ${retrySeconds} 秒后重试。`, `Sub2API admin API is rate-limited. Retry in ${retrySeconds} seconds.`)
        : tr('Sub2API 管理接口触发限流，请稍后重试。', 'Sub2API admin API is rate-limited. Retry later.')
    } else {
      error.value = failure.message || tr('同步失败','Sync failed')
    }
  }
  finally { loading.value = false }
}
function chooseTemplate(c: MediaCapability, id: string) {
  const row=templates.value.find(item=>item.id===id)
  if (!row?.published_version) return
  c.template_ref={id,version:row.published_version};c.adapter='template';c.request_format='unified'
  const published=row.published_config ?? row.config
  const mediaTypes = published.media_types as string[], operations = published.operations as string[]
  c.media_type = mediaTypes.includes(c.media_type) ? c.media_type : mediaTypes.length === 1 ? mediaTypes[0] : ''
  c.operations = c.operations.filter(operation => operations.includes(operation))
  if (!c.operations.length && operations.length === 1) c.operations = [...operations]
  c.formats=['json','multipart'];c.duration.required=c.media_type==='video'
}
function bindSelected() {
  const all: MediaCapability[] = JSON.parse(JSON.stringify(props.modelValue))
  for (const cap of all) if (selectedModels.value.includes(cap.model)) { chooseTemplate(cap, bulkTemplate.value); cap.enabled = false }
  emit('update:modelValue', all)
}
function selectedTemplate(c: MediaCapability): Record<string, unknown> | undefined {
  const row = templates.value.find(item => item.id === c.template_ref?.id)
  return row?.published_config ?? row?.config
}
function templateOptions(c: MediaCapability, field: 'media_types' | 'operations'): string[] {
  return (selectedTemplate(c)?.[field] as string[] | undefined) ?? []
}
async function loadEffectiveTemplates() {
  const accountID = props.accountId ?? props.account?.id
  const groupList = groupIDs.value
  if (groupList.length === 0) {
    effectiveTemplateState.value = 'loaded'
    return
  }
  effectiveTemplateState.value = 'loading'
  const [bindings, resolvedGroups] = await Promise.all([
    mediaProtocolsAPI.list('bindings'),
    Promise.all(groupList.map(async groupID => ({
      groupID,
      caps: await mediaProtocolsAPI.effective(groupID) as Array<Record<string, unknown>>
    })))
  ])
  effectiveCatalog.value = Object.fromEntries(resolvedGroups.map(({ groupID, caps }) => [groupID, caps]))
  if (accountID) {
    await Promise.all(groupList.map(async (groupID: number) => {
      try { pricingRows.value[groupID] = await mediaAPI.pricingStatus(groupID, accountID) } catch { pricingRows.value[groupID] = [] }
    }))
  }
  const sourceFor = (cap: Record<string, unknown>, groupID: number) => {
    const versions = cap.binding_versions as Array<{ id: string; version: number }> | undefined
    const latest = versions?.at(-1)
    if (!latest) return tr('账号模型', 'Account model')
    const binding = bindings.find(row => row.id === latest.id)
    const config = (binding?.config || {}) as Record<string, unknown>
    if (config.account_id && config.model) return tr('账号+模型绑定', 'Account + model binding')
    if (config.account_id) return tr('账号绑定', 'Account binding')
    if (config.model) return tr(`分组 ${groupID} 模型绑定`, `Group ${groupID} model binding`)
    return tr(`分组 ${groupID} 默认绑定`, `Group ${groupID} default binding`)
  }
  for (const model of props.modelValue) {
    const matches = resolvedGroups.flatMap(({ groupID, caps }) => caps
      .filter(cap => cap.model === model.model)
      .filter(cap => {
        const accountIDs = cap.account_ids as number[] | undefined
        if (!accountIDs?.length || accountID == null) return true
        return accountIDs.includes(accountID)
      })
      .map(cap => {
        const ref = cap.template_ref as { id: string; version: number } | undefined
        const execution = cap.execution_template as { name?: string; status?: string } | undefined
        const validationStatus = String(cap.validation_status || '')
        if (!ref) {
          return validationStatus
            ? `${validationStatus} · ${tr(`分组 ${groupID}`, `Group ${groupID}`)}`
            : tr(`分组 ${groupID}：未配置模板`, `Group ${groupID}: no template`)
        }
        if (!execution || execution.status && execution.status !== 'enabled') {
          return `${execution?.name || ref.id} · ${tr('模板不可用', 'Template unavailable')}`
        }
        return `${execution?.name || ref.id} · ${sourceFor(cap, groupID)}`
      }))
    effectiveTemplates.value[model.model] = matches.length > 0
      ? [...new Set(matches)].join(' / ')
      : tr('未解析到有效模板', 'No effective template resolved')
  }
  effectiveTemplateState.value = 'loaded'
}
function addFromDirectory(item?: (typeof modelDirectory.value)[number]) {
  if (!item || !item.enabled || props.modelValue.some(cap => cap.model === item.model)) return
  const cap = newMediaCapability(item.model)
  cap.upstream_model = item.upstream
  cap.template_ref = item.template ? { id: item.template.id || '', version: Number(item.template.version || 0) } : undefined
  cap.adapter = 'template'; cap.request_format = 'unified'; cap.media_type = item.mediaType
  cap.operations = [...item.operations]; cap.duration.required = item.mediaType === 'video'; cap.enabled = false
  emit('update:modelValue', [...props.modelValue, cap]); advanced.value = null
}
function addManual() { const model = manualModel.value.trim(); if (!model || props.modelValue.some(cap => cap.model === model)) return; add(model); manualModel.value = '' }
function effectiveTemplateLabel(c: MediaCapability) {
  if (effectiveTemplateState.value === 'loading') return tr('正在解析当前生效模板', 'Resolving effective template')
  if (effectiveTemplateState.value === 'error') return tr('模板来源解析失败', 'Template source could not be resolved')
  const resolved = effectiveTemplates.value[c.model]
  if (resolved) return resolved
  if (c.template_ref) return `${(selectedTemplate(c)?.name as string) || c.template_ref.id} · ${tr('账号模型', 'Account model')}`
  return tr('未绑定模板', 'No template bound')
}
function selectMediaType(c: MediaCapability, mediaType: string) {
  if (!templateOptions(c, 'media_types').includes(mediaType)) return
  c.media_type = mediaType; c.duration.required = mediaType === 'video'
}
function selectOperation(c: MediaCapability, operation: string, enabled: boolean) {
  if (!templateOptions(c, 'operations').includes(operation)) return
  c.operations = enabled ? [...new Set([...c.operations, operation])] : c.operations.filter(value => value !== operation)
}
function setRules(index: number, event: Event) {
  try {
    const rules = JSON.parse(val(event))
    if (!Array.isArray(rules) || rules.some(rule => !rule || typeof rule !== 'object' || Array.isArray(rule))) throw new Error('invalid')
    edit(index, c => { c.template_rules = rules }); error.value = ''
  } catch { error.value = tr('模板规则需要 JSON 对象数组。','Template rules require a JSON array of objects.') }
}
function testStatus(c: MediaCapability) {
  const results = props.account?.extra?.media_test_results as Record<string, {status:string;started_at:string;test_kind?:string}> | undefined
  const result = results?.[c.model]
  if (!result) return tr('未实测','Not tested')
  const state = ({completed:tr(result.test_kind === 'connection' ? '连接通过' : '生成通过',result.test_kind === 'connection' ? 'Connection passed' : 'Generation passed'),failed:tr('失败','Failed'),unknown:tr('结果待确认','Uncertain'),submitting:tr('提交中','Submitting'),in_progress:tr('进行中','Running')} as Record<string,string>)[result.status] || result.status
  return state + ' · ' + new Date(result.started_at).toLocaleString()
}
</script>
<template>
  <section class="space-y-3 rounded-xl border p-4 dark:border-dark-600">
    <div class="flex flex-wrap items-center justify-between gap-2"><h3 class="font-semibold">{{ tr('模型配置','Model configuration') }}</h3><div class="flex gap-2"><button class="btn btn-secondary" type="button" :disabled="loading || retryAfterRemaining > 0" @click="sync">{{ loading ? tr('同步中…','Syncing…') : retryAfterRemaining > 0 ? `${tr('等待','Wait')} ${retryAfterRemaining}s` : tr('一键拉取全部模型','Import all models') }}</button></div></div>
    <p class="text-xs text-gray-500">{{ tr('拉取模型后，在账号内选择协议模板、配置请求能力并保存。测试通过后启用；业务调用需要匹配分组或渠道定价。','Import models, bind a template, configure request capabilities and save this account. Test before enabling; requests require matching group or channel pricing.') }}</p>
    <p v-if="mappingConflict" class="text-xs text-amber-600">{{ tr('旧映射与媒体能力不一致：当前按本表路由，保存后统一映射。','Legacy mappings differ from capabilities. This table determines routing; saving reconciles mappings.') }}</p>
    <p v-if="!canTest" class="text-xs text-gray-500">{{ tr('测试使用已保存的账号配置，请先保存新账号或配置修改。','Tests use saved settings. Save new accounts or changes first.') }}</p>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <p v-if="importNotice" role="status" class="text-sm text-green-700">{{ importNotice }}</p>
    <div v-if="modelValue.length" class="flex flex-wrap items-center gap-2 rounded-lg bg-gray-50 p-3 dark:bg-dark-800"><label class="text-sm"><input type="checkbox" :checked="selectedModels.length === modelValue.length" @change="selectedModels = ($event.target as HTMLInputElement).checked ? modelValue.map(c=>c.model) : []" /> 全选模型</label><select v-model="bulkTemplate" class="input min-w-0 sm:max-w-sm" aria-label="批量协议模板"><option value="">选择批量绑定模板</option><option v-for="row in templates.filter(row=>row.published_version)" :key="row.id" :value="row.id">{{ row.config.name }}</option></select><button type="button" class="btn btn-secondary" :disabled="!selectedModels.length || !bulkTemplate" @click="bindSelected">绑定所选（{{ selectedModels.length }}）</button><span class="text-xs text-gray-500">批量绑定后请检查请求能力，模型保持停用。</span></div>
    <div v-if="groupIDs.length" class="rounded-lg border border-dashed p-3 dark:border-dark-600"><div class="flex flex-wrap items-end gap-3"><label class="text-sm">{{ tr('模型分组','Model group') }}<select v-model.number="selectedGroup" class="input mt-1 min-w-56" aria-label="选择模型分组"><option v-for="id in groupIDs" :key="id" :value="id">#{{ id }}</option></select></label><label class="min-w-64 flex-1 text-sm">{{ tr('按分组添加模型','Add from group directory') }}<select class="input mt-1 w-full" aria-label="按分组选择模型" @change="addFromDirectory(modelDirectory.find(item => item.model === ($event.target as HTMLSelectElement).value)!)"><option value="">{{ modelDirectory.length ? '选择已启用且有模板和价格的模型' : '当前分组暂无可添加模型' }}</option><option v-for="item in modelDirectory" :key="item.model" :value="item.model" :disabled="!item.enabled">{{ item.model }} · {{ item.mediaType || '未分类' }} · {{ item.operations.join('/') || item.reason }}</option></select></label></div><p class="mt-2 text-xs text-gray-500">候选目录来自分组有效配置，已绑定模型会被忽略。模板、操作或价格不完整的模型会显示原因并禁止添加。</p></div>
    <div class="flex flex-wrap gap-2"><select v-model="selected" class="input max-w-md" aria-label="模型候选"><option value="">{{ tr('选择同步候选模型','Select imported model') }}</option><option v-for="m in candidates" :key="m">{{ m }}</option></select><button type="button" class="btn btn-secondary" :disabled="!selected || modelValue.some(c => c.model === selected)" @click="add(selected)">{{ tr('添加到账号','Add to account') }}</button><input v-model="manualModel" class="input max-w-xs" :placeholder="tr('手动输入模型 ID','Enter model ID manually')" @keyup.enter="addManual" /><button type="button" class="btn btn-secondary" :disabled="!manualModel.trim()" @click="addManual">{{ tr('手动添加','Add manually') }}</button></div>
    <p v-if="!modelValue.length" class="text-sm text-gray-500">{{ tr('先同步候选模型或手动添加。','Discover models or add one manually.') }}</p>
    <div v-else class="space-y-4">
      <div class="flex flex-wrap items-end gap-2 rounded-lg border p-3 dark:border-dark-600">
        <label class="min-w-56 flex-1 text-xs text-gray-500">搜索<input v-model="modelSearch" class="input mt-1 w-full" aria-label="搜索账号模型" placeholder="公开模型或上游模型" /></label>
        <label class="text-xs text-gray-500">启用状态<select v-model="modelStatusFilter" class="input mt-1"><option value="">全部</option><option value="enabled">已启用</option><option value="disabled">已停用</option></select></label>
        <label class="text-xs text-gray-500">媒体类型<select v-model="modelTypeFilter" class="input mt-1"><option value="">全部</option><option value="image">图片</option><option value="video">视频</option><option value="audio">音频</option></select></label>
        <label class="text-xs text-gray-500">模板状态<select v-model="modelTemplateFilter" class="input mt-1"><option value="">全部</option><option value="bound">已绑定</option><option value="missing">缺少模板</option></select></label>
        <span class="text-xs text-gray-500">{{ filteredModels.length }} 个模型 · 第 {{ modelPage }} / {{ modelPages }} 页</span>
        <button type="button" class="btn btn-secondary" :disabled="modelPage <= 1" @click="modelPage--">上一页</button><button type="button" class="btn btn-secondary" :disabled="modelPage >= modelPages" @click="modelPage++">下一页</button>
      </div>
      <template v-for="(c,i) in pagedModels" :key="c.model">
      <article class="min-w-0 rounded-xl border p-4 dark:border-dark-600">
        <div class="grid min-w-0 gap-4 md:grid-cols-2 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(180px,0.7fr)]">
          <label class="min-w-0 text-xs text-gray-500"><span class="mb-1.5 flex items-center gap-2"><input v-model="selectedModels" type="checkbox" :value="c.model" :aria-label="'选择模型 ' + c.model" />{{ tr('公开模型名称','Public model') }}</span><input class="input w-full min-w-0" :title="c.model" :aria-label="tr('模型名称','Model')" :value="c.model" @change="edit(i,c => modelID(c,val($event)))" /></label>
          <label class="min-w-0 text-xs text-gray-500">{{ tr('上游映射（实际发送）','Upstream model (sent to provider)') }}<input class="input mt-1.5 w-full min-w-0" :title="c.upstream_model" :aria-label="tr('上游映射','Upstream mapping')" :value="c.upstream_model" @change="edit(i,c => c.upstream_model = val($event).trim())" /></label>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs"><span class="break-words">{{ c.media_type || tr('待选接口','Choose interface') }}</span><label class="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap"><input type="checkbox" :aria-label="tr('启用模型','Enable model')" :checked="c.enabled" :disabled="!c.template_ref || !c.media_type || !c.operations.length" @change="edit(i,c => c.enabled = ($event.target as HTMLInputElement).checked)" />{{ tr('启用','Enabled') }}</label></div>
        </div>
        <div class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t pt-3 dark:border-dark-600">
          <div class="min-w-0 space-y-1 text-xs"><p class="break-words text-gray-600 dark:text-gray-300">{{ effectiveTemplateLabel(c) }}</p><p class="text-gray-400">{{ testStatus(c) }}</p></div>
          <div class="flex flex-wrap gap-3 text-sm"><button type="button" data-testid="media-model-test" class="text-primary-600 disabled:opacity-40" :disabled="!canTest" @click="testingModel = c.model">{{ tr('测试 / 查看','Test / view') }}</button><button type="button" data-testid="media-model-edit" class="text-primary-600" @click="advanced = advanced === i ? null : i">{{ tr('配置请求能力','Configure capabilities') }}</button><button type="button" class="text-red-600" @click="removeModel(c.model)">{{ tr('移除','Remove') }}</button></div>
        </div>
      <div v-if="advanced === i" class="fixed inset-0 z-40 flex items-start justify-center overflow-y-auto bg-black/50 p-4" role="dialog" aria-label="编辑媒体模型" @click.self="advanced = null"><div class="my-8 max-h-[90vh] w-full max-w-6xl overflow-y-auto rounded-xl bg-white p-4 shadow-2xl dark:bg-dark-800"><div class="mb-3 flex items-center justify-between"><h4 class="font-semibold">{{ tr('编辑媒体模型','Edit media model') }} · {{ c.model }}</h4><button type="button" class="text-gray-500" @click="advanced = null">×</button></div><div class="min-w-0 rounded-lg bg-gray-50 p-4 dark:bg-dark-800"><div class="grid min-w-0 gap-4 sm:grid-cols-2 [&>label]:min-w-0 [&_input]:w-full [&_select]:w-full">
        <label class="text-xs">协议模板<select class="input mt-1" aria-label="协议模板" :value="c.template_ref?.id || ''" @change="edit(i,c => chooseTemplate(c,val($event))); advanced = i"><option value="">请选择模板</option><option v-for="row in templates.filter(row => row.published_version)" :key="row.id" :value="row.id">{{ row.config.name }}</option></select><a class="block text-primary-600" :href="'/admin/media?tab=templates&account_id=' + (accountId || '')">管理协议模板</a></label>
        <p v-if="selectedTemplate(c)?.description" class="text-xs text-gray-500">{{ selectedTemplate(c)?.description }}</p>
        <label v-if="c.template_ref" class="text-xs">{{ tr('输出媒体类型','Output media type') }}<select class="input mt-1" :aria-label="tr('输出媒体类型','Output media type')" :value="c.media_type" @change="edit(i,c => selectMediaType(c,val($event)))"><option value="">{{ tr('请选择输出媒体类型','Choose output media type') }}</option><option v-if="c.media_type && !templateOptions(c,'media_types').includes(c.media_type)" :value="c.media_type">{{ c.media_type }} · {{ tr('当前配置','Current configuration') }}</option><option v-for="mediaType in templateOptions(c,'media_types')" :key="mediaType" :value="mediaType">{{ mediaType }}</option></select></label>
        <fieldset v-if="c.template_ref" class="text-xs"><legend>{{ tr('启用操作','Enabled operations') }}</legend><label v-for="operation in templateOptions(c,'operations')" :key="operation" class="mr-3 inline-flex items-center gap-1"><input type="checkbox" :aria-label="tr('启用操作 ','Enable operation ') + operation" :checked="c.operations.includes(operation)" @change="edit(i,c => selectOperation(c,operation,($event.target as HTMLInputElement).checked))" />{{ operation }}</label><p v-if="!c.media_type || !c.operations.length" class="mt-1 text-amber-600">{{ tr('请明确选择输出媒体类型及至少一项操作。','Choose an output media type and at least one operation.') }}</p></fieldset>
        <MediaParameterRulesEditor v-if="c.template_ref" class="sm:col-span-2" :model-value="c.template_rules || []" @update:model-value="rules => edit(i,c=>c.template_rules=rules)" />
        <label v-if="c.template_ref" class="text-xs sm:col-span-2">{{ tr('高级规则 JSON','Advanced rules JSON') }}<textarea class="input mt-1 w-full font-mono text-xs" :aria-label="tr('账号模板规则覆盖','Account template rule overrides')" :value="JSON.stringify(c.template_rules || [],null,2)" @change="setRules(i,$event)" /></label>
        <template v-if="c.media_type === 'video'"><label class="text-xs">{{ tr('时长规则','Duration rule') }}<select class="input" :value="c.duration.mode" @change="edit(i,c => c.duration.mode = val($event))"><option value="fixed">{{ tr('固定','Fixed') }}</option><option value="enum">{{ tr('档位','Options') }}</option><option value="range">{{ tr('范围','Range') }}</option><option value="unknown">{{ tr('未知','Unknown') }}</option></select></label><label v-if="['fixed','enum'].includes(c.duration.mode)" class="text-xs">{{ tr('秒数','Seconds') }}<input class="input" :value="c.duration.values.join(', ')" @change="edit(i,c => c.duration.values = csv(val($event)).map(Number))" /></label><template v-if="c.duration.mode === 'range'"><label class="text-xs">{{ tr('最短秒数','Minimum seconds') }}<input type="number" min="1" class="input" :value="c.duration.min" @change="edit(i,c => c.duration.min = Number(val($event)))" /></label><label class="text-xs">{{ tr('最长秒数','Maximum seconds') }}<input type="number" min="1" class="input" :value="c.duration.max" @change="edit(i,c => c.duration.max = Number(val($event)))" /></label></template><label class="text-xs">{{ tr('默认秒数','Default seconds') }}<input type="number" min="1" class="input" :value="c.duration.default" @change="edit(i,c => c.duration.default = val($event) ? Number(val($event)) : null)" /></label><label class="flex items-center gap-2 text-xs"><input type="checkbox" :checked="c.duration.required" @change="edit(i,c => c.duration.required = ($event.target as HTMLInputElement).checked)" />{{ tr('请求必须指定时长','Explicit duration required') }}</label></template>
        <label v-if="c.media_type === 'image'" class="text-xs">{{ tr('图片像素尺寸','Image sizes') }}<input class="input" :value="c.sizes.join(', ')" @change="edit(i,c => c.sizes = csv(val($event)))" /></label>
        <template v-if="c.media_type && c.media_type !== 'audio'"><label v-for="field in ['resolutions','aspect_ratios','qualities'] as const" :key="field" class="text-xs">{{ ({resolutions:tr('分辨率档位','Resolution tiers'),aspect_ratios:tr('宽高比','Aspect ratios'),qualities:tr('质量','Quality')})[field] }}<input class="input" :value="c[field]?.join(', ')" @change="edit(i,c => c[field] = csv(val($event)))" /></label><label class="text-xs">{{ tr('分辨率规则','Resolution policy') }}<select class="input" :value="c.resolution_policy" @change="edit(i,c => c.resolution_policy = val($event))"><option value="optional">{{ tr('可选','Optional') }}</option><option value="required">{{ tr('必填','Required') }}</option><option value="omit">{{ tr('省略','Omit') }}</option></select></label></template>
      </div><details class="mt-3 text-xs"><summary class="cursor-pointer">{{ tr('协议与执行限制覆盖','Protocol and execution overrides') }}</summary><div class="mt-3 grid gap-3 sm:grid-cols-2"><label>{{ tr('请求格式','Request formats') }}<input class="input" :value="c.formats.join(', ')" @change="edit(i,c => c.formats = csv(val($event)))" /></label><label>{{ tr('接口用途','Operations') }}<input class="input" :value="c.operations.join(', ')" @change="edit(i,c => c.operations = csv(val($event)))" /></label><label>{{ tr('允许产物域名','Allowed artifact hosts') }}<input class="input" :value="c.artifact_hosts.join(', ')" @change="edit(i,c => c.artifact_hosts = csv(val($event)))" /></label><label v-for="field in ['max_request_bytes','max_concurrent_tasks','observation_seconds'] as const" :key="field">{{ ({max_request_bytes:tr('请求上限 bytes','Request limit bytes'),max_concurrent_tasks:tr('任务并发','Task concurrency'),observation_seconds:tr('观察期限秒','Observation seconds')})[field] }}<input class="input" type="number" min="1" :value="c.limits[field]" @change="edit(i,c => c.limits[field] = Number(val($event)))" /></label><label>{{ tr('查询间隔秒','Poll interval seconds') }}<input class="input" type="number" min="1" max="300" :value="c.delivery.poll_seconds" @change="edit(i,c => c.delivery.poll_seconds = Number(val($event)))" /></label><label v-for="(_,target) in c.usage_fields" :key="target">{{ target }}<input class="input" :value="c.usage_fields[target]" @change="edit(i,c => c.usage_fields[target] = val($event))" /></label><template v-for="(material,kind) in c.materials" :key="kind"><label>{{ kind }} · {{ tr('素材数量上限','Maximum reference count') }}<input class="input" type="number" min="0" :value="material.max_count" @change="edit(i,c => c.materials[kind].max_count = Number(val($event)))" /></label><label>{{ tr('素材文件上限 bytes','Reference file limit bytes') }}<input class="input" type="number" min="1" :value="material.max_file_bytes" @change="edit(i,c => c.materials[kind].max_file_bytes = Number(val($event)))" /></label></template></div></details></div></div></div>
    </article></template></div>
    <AccountTestModal v-if="account && testingModel !== null" :show="true" :account="account" :initial-model-id="testingModel" @close="testingModel = null" />
  </section>
</template>
