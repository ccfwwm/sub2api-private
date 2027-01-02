<script setup lang="ts">
import { computed, ref, onUnmounted, watch, nextTick } from 'vue'
import { protocolModes, englishModes, protocolName, incompatibility } from '@/components/media/protocolDisplay'
import { mediaProtocolsAPI } from '@/api/media-protocols'
import type { MediaConfigRecord } from '@/api/media'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { mediaAPI } from '@/api/media'
import BaseDialog from '@/components/common/BaseDialog.vue'
import AccountTestModal from '@/components/admin/account/AccountTestModal.vue'
import MediaFieldAdvice from '@/components/media/MediaFieldAdvice.vue'
import MediaBindingAdvice from '@/components/media/MediaBindingAdvice.vue'
import { samePublication } from '@/components/media/mediaAdvice'
import MediaParameterRulesEditor from '@/components/media/MediaParameterRulesEditor.vue'
import { accountMediaCapabilities, newMediaCapability, type MediaCapability } from '@/types/media'
import type { Account } from '@/types'
type GroupOption = { id: number; name?: string; status?: string }
const props = defineProps<{ modelValue: MediaCapability[]; accountId?: number; account?: Account; groupIds?: number[]; groupOptions?: GroupOption[]; baseUrl: string; apiKey?: string }>()
const emit = defineEmits<{ 'update:modelValue': [MediaCapability[]] }>()
const { locale } = useI18n()
const tr = (zh: string, en: string) => (locale?.value ?? 'zh').startsWith('zh') ? zh : en
const sourceLabels = ref<Record<string, string>>({})
const syncWarning = ref('')
const undoDraft = ref<{ before: MediaCapability; after: string }>()
const candidates = ref<string[]>([]), error = ref(''), loading = ref(false), selected = ref(''), manualModel = ref(''), manualUpstreamModel = ref('')
const modelSearch = ref(''), modelStatusFilter = ref(''), modelTypeFilter = ref(''), modelTemplateFilter = ref(''), modelPage = ref(1), modelPageSize = 10
const retryAfterRemaining = ref(0)
let retryTimer: ReturnType<typeof setInterval> | undefined
const advancedModel = ref<string | null>(null), testingModel = ref<string | null>(null)
const templates = ref<MediaConfigRecord[]>([])
const importNotice = ref(''), bulkTemplate = ref(''), selectedModels = ref<string[]>([]), directorySelection = ref<string[]>([])
const effectiveTemplates = ref<Record<string, string>>({})
const effectiveTemplateState = ref<'idle' | 'loading' | 'loaded' | 'error'>('idle')
const effectiveCatalog = ref<Record<number, Array<Record<string, unknown>>>>({})
const pricingRows = ref<Record<number, Array<{ model: string; matched: boolean; operation: string }>>>({})
const selectedGroup = ref<number>(Number(props.groupIds?.[0] || props.account?.group_ids?.[0] || 0))
const groupIDs = computed(() => [...new Set((props.groupIds?.length ? props.groupIds : props.account?.group_ids || []).map(Number).filter(id => id > 0))])
const availableGroups = computed(() => groupIDs.value.map(id => {
  const group = props.groupOptions?.find(item => item.id === id)
  return { id, name: group?.name || `#${id}`, status: group?.status }
}))
const modelDirectory = computed(() => {
  const rows = effectiveCatalog.value[selectedGroup.value] || []
  const prices = pricingRows.value[selectedGroup.value] || []
  const priced = new Set(prices.filter(item => item.matched).map(item => JSON.stringify([item.model, item.operation])))
  const byName = new Map<string, string>()
  const conflicts = new Set<string>()
  const existing = new Set(props.modelValue.map(cap => cap.model))
  return rows.filter(cap => !existing.has(String(cap.model || ''))).map(cap => {
    const model = String(cap.model || ''), ref = cap.template_ref as { id?: string; version?: number } | undefined
    const execution = cap.execution_template as { name?: string; status?: string } | undefined
    const operations = Array.isArray(cap.operations) ? cap.operations.map(String) : []
    const hasPrice = operations.every(op => priced.has(JSON.stringify([model, op])))
    const enabled = cap.enabled !== false && !!ref && execution?.status === 'enabled' && operations.length > 0 && hasPrice
    return { model, upstream: String(cap.upstream_model || model), mediaType: String(cap.media_type || ''), operations, template: ref, templateName: execution?.name || ref?.id || '', enabled, reason: !ref ? tr('缺少模板', 'Missing template') : execution?.status === 'disabled' ? tr('模板已停用', 'Disabled template') : !operations.length ? tr('缺少操作', 'Missing operations') : !hasPrice ? tr('操作价格不完整', 'Missing operation price') : !enabled ? tr('不可用', 'Unavailable') : '' }
  }).filter(item => {
    if (!item.model) return false
    const previous = byName.get(item.model)
    const signature = JSON.stringify(item)
    if (previous && previous !== signature) conflicts.add(item.model)
    byName.set(item.model, signature)
    return !previous
  }).map(item => conflicts.has(item.model)
    ? { ...item, enabled: false, reason: tr('同名配置冲突，请手动核对', 'Conflicting configurations') }
    : item)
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
const selectedVisibleModels = computed(() => filteredModels.value.filter(c => selectedModels.value.includes(c.model)).length)
const allVisibleSelected = computed(() => filteredModels.value.length > 0 && selectedVisibleModels.value === filteredModels.value.length)
const someVisibleSelected = computed(() => selectedVisibleModels.value > 0 && !allVisibleSelected.value)
const selectedCount = computed(() => selectedModels.value.filter(model => props.modelValue.some(cap => cap.model === model)).length)
const templateSearch = ref('')
const picker = ref<string | null>(null)
const pickerRows = computed(() => templates.value.filter(row => [row.id, protocolName(row, true, locale?.value === 'en'), modeLabel(row), row.config.description].join(' ').toLowerCase().includes(templateSearch.value.toLowerCase().trim())))
const targets = computed(() => props.modelValue.filter(model => picker.value ? model.model === picker.value : selectedModels.value.includes(model.model)))
const modeLabel = (row: MediaConfigRecord) => (locale?.value === 'en' ? englishModes : protocolModes)[String((row.published_config ?? row.config).mode)] || '—'
const bulkTemplateName = (row: MediaConfigRecord) => protocolName(row, true, locale?.value === 'en') + ' · ' + modeLabel(row) + ' · v' + (row.published_version ?? '—')
function previewBinding(row: MediaConfigRecord) {
  const skipped = targets.value.map(model => incompatibility(row, model, locale?.value === 'en')).filter(Boolean)
  const same = skipped.filter(why => why === tr('已绑定同版本', 'Already bound')).length
  return { count: targets.value.length - skipped.length, same, incompatible: skipped.length - same, reasons: [...new Set(skipped)].join('、') }
}
const bulkPreview = computed(() => {
  const row = templates.value.find(item => item.id === bulkTemplate.value)
  return row && previewBinding(row)
})
function openPicker(name = '') {
  templateSearch.value = ''
  picker.value = name
}
function pickTemplate(row: MediaConfigRecord) {
  if (picker.value) edit(picker.value, model => chooseTemplate(model,row.id))
  else bulkTemplate.value = row.id
  picker.value = null
}
function edit(modelName: string, fn: (c: MediaCapability) => void) {
  const actual = props.modelValue.findIndex(item => item.model === modelName)
  const all: MediaCapability[] = JSON.parse(JSON.stringify(props.modelValue))
  if (actual < 0 || !all[actual]) return
  fn(all[actual])
  emit('update:modelValue', all)
}
function renameModel(previousName: string, nextName: string) {
  const model = nextName.trim()
  if (!model) {
    error.value = tr('公开模型名称不能为空。', 'Public model ID cannot be empty.')
    return
  }
  if (model !== previousName && props.modelValue.some(cap => cap.model === model)) {
    error.value = tr('公开模型名称不能重复。', 'Public model IDs must be unique.')
    return
  }
  const all: MediaCapability[] = JSON.parse(JSON.stringify(props.modelValue))
  const actual = all.findIndex(cap => cap.model === previousName)
  if (actual < 0) return
  if (all[actual].upstream_model === previousName) all[actual].upstream_model = model
  all[actual].model = model
  selectedModels.value = selectedModels.value.map(value => value === previousName ? model : value)
  if (advancedModel.value === previousName) advancedModel.value = model
  if (effectiveTemplates.value[previousName]) {
    effectiveTemplates.value[model] = effectiveTemplates.value[previousName]
    delete effectiveTemplates.value[previousName]
  }
  error.value = ''
  emit('update:modelValue', all)
}
function removeModel(model: string) {
  selectedModels.value = selectedModels.value.filter(item => item !== model)
  if (advancedModel.value === model) advancedModel.value = null
  emit('update:modelValue', props.modelValue.filter(item => item.model !== model))
}
function add(model = '') {
  const value = model.trim()
  if (!value || props.modelValue.some(c => c.model === value)) return
  emit('update:modelValue', [...props.modelValue, newMediaCapability(value)])
  selected.value = ''
  advancedModel.value = null
  error.value = ''
}
function toggleVisibleSelection() {
  const visible = filteredModels.value.map(c => c.model)
  selectedModels.value = allVisibleSelected.value
    ? selectedModels.value.filter(model => !visible.includes(model))
    : [...new Set([...selectedModels.value, ...visible])]
}
function toggleDirectorySelection() {
  const enabled = modelDirectory.value.filter(item => item.enabled).map(item => item.model)
  directorySelection.value = directorySelection.value.length === enabled.length ? [] : enabled
}
watch([modelSearch, modelStatusFilter, modelTypeFilter, modelTemplateFilter], () => { modelPage.value = 1 })
watch(modelPages, pages => { if (modelPage.value > pages) modelPage.value = pages })
function refreshLocalCandidates() {
  candidates.value = [...new Set([
    ...modelDirectory.value.map(item => item.model),
    ...props.modelValue.map(item => item.model),
  ])].filter(Boolean)
}
function copyModel(modelName: string) {
  const source = props.modelValue.find(item => item.model === modelName)
  if (!source) return
  const names = new Set(props.modelValue.map(item => item.model))
  const base = `${source.model}-copy`
  let next = base
  let index = 2
  while (names.has(next)) next = `${base}-${index++}`
  const copied = JSON.parse(JSON.stringify(source)) as MediaCapability
  copied.model = next
  copied.upstream_model = source.upstream_model || source.model
  copied.enabled = false
  emit('update:modelValue', [...props.modelValue, copied])
  selected.value = next
  advancedModel.value = next
  importNotice.value = tr(`已复制模型 ${source.model}，新模型已停用，请确认映射和模板后保存。`, `Copied ${source.model}. The new model is disabled until you verify its mapping and template.`)
  refreshLocalCandidates()
}
async function sync() {
  loading.value = true; error.value = ''
  try {
    let discovered: string[]
    sourceLabels.value = {}
    syncWarning.value = ''
    if (props.accountId && !props.apiKey && props.baseUrl === String(props.account?.credentials?.base_url || '') && typeof adminAPI.accounts.getMediaModelCandidates === 'function') {
      const result = typeof adminAPI.accounts.getMediaModelCandidatesResult === 'function'
        ? await adminAPI.accounts.getMediaModelCandidatesResult(props.accountId, selectedGroup.value || undefined)
        : { items: await adminAPI.accounts.getMediaModelCandidates(props.accountId, selectedGroup.value || undefined) }
      discovered = result.items.map(row => row.model_id)
      sourceLabels.value = Object.fromEntries(result.items.map(item => [item.model_id, item.sources?.map(source =>
        source === 'upstream' ? tr('上游', 'Upstream') : source === 'account' ? tr('账号', 'Account') : source).join(' / ') || '']))
      if (result.warnings?.length) syncWarning.value = result.warnings.map(item => item.message).join(' · ')
      if (!discovered.length && result.empty_reason) syncWarning.value = result.empty_reason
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
function acceptAdvice(before: MediaCapability, after: MediaCapability) {
  undoDraft.value = { before: JSON.parse(JSON.stringify(before)), after: JSON.stringify(after) }
  edit(before.model, model => Object.assign(model, after))
}
function undoAdvice() {
  const undo = undoDraft.value
  if (!undo) return
  emit('update:modelValue', props.modelValue.map(cap =>
    cap.model === undo.before.model && JSON.stringify(cap) === undo.after ? undo.before : cap))
  undoDraft.value = undefined
}
watch(saved, () => { undoDraft.value = undefined })
async function verifyBindings(submitted: MediaCapability[]) {
  const changed = submitted.filter(cap => cap.template_ref &&
    JSON.stringify(saved.value?.find(item => item.model === cap.model)) !== JSON.stringify(cap))
  if (!changed.length) return
  const current = await mediaProtocolsAPI.list('templates')
  for (const model of changed) {
    const ref = model.template_ref!
    const previous = templates.value.find(item => item.id === ref.id)
    const next = current.find(item => item.id === ref.id)
    if (!samePublication(previous, next) || next?.published_version !== ref.version ||
        incompatibility(next, { ...model, template_ref: undefined })) {
      throw new Error(tr('模板已变更或不兼容，请重新打开账号并核对后保存。', 'Template changed or incompatible. Reopen the account and review before saving.'))
    }
  }
}
defineExpose({ verifyBindings })

function chooseTemplate(c: MediaCapability, id: string) {
  const row=templates.value.find(item=>item.id===id)
  if (!row?.published_version || incompatibility(row,c)) return
  c.enabled = false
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
  const row = templates.value.find(item => item.id === bulkTemplate.value)
  if (!row || !bulkPreview.value?.count) return
  for (const cap of all) if (selectedModels.value.includes(cap.model) && !incompatibility(row,cap)) chooseTemplate(cap, bulkTemplate.value)
  importNotice.value = '已绑定 ' + bulkPreview.value.count + ' 个模型，跳过 ' + (bulkPreview.value.same + bulkPreview.value.incompatible) + ' 个。保存账号后生效。'
  selectedModels.value = []
  bulkTemplate.value = ''
  emit('update:modelValue', all)
}
function selectedTemplate(c: MediaCapability): Record<string, unknown> | undefined {
  const row = templates.value.find(item => item.id === c.template_ref?.id)
  if (!row?.published_version || row.status === 'disabled' || row.status === 'archived') return undefined
  return row.published_config ?? row.config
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
let effectiveLoadGeneration = 0
watch(groupIDs, async ids => {
  if (!ids.includes(selectedGroup.value)) selectedGroup.value = ids[0] || 0
  directorySelection.value = []
  try {
    if (!templates.value.length) templates.value = await mediaProtocolsAPI.list('templates')
    const generation = ++effectiveLoadGeneration
    await loadEffectiveTemplates()
    refreshLocalCandidates()
    if (generation !== effectiveLoadGeneration) return
  } catch (e) {
    effectiveTemplateState.value = 'error'
    error.value = (e as Error).message
  }
}, { immediate: true })
watch(selectedGroup, () => {
  directorySelection.value = []
  refreshLocalCandidates()
})
watch(() => props.modelValue.map(model => model.model), modelNames => {
  const valid = new Set(modelNames)
  selectedModels.value = selectedModels.value.filter(model => valid.has(model))
  directorySelection.value = directorySelection.value.filter(model => modelDirectory.value.some(item => item.model === model && item.enabled))
})
function addDirectorySelection() {
  const selected = new Set(directorySelection.value)
  const additions = modelDirectory.value.filter(item => selected.has(item.model) && item.enabled)
  if (!additions.length) return
  const models = [...props.modelValue]
  for (const item of additions) {
    const cap = newMediaCapability(item.model)
    cap.upstream_model = item.upstream
    cap.template_ref = item.template ? { id: item.template.id || '', version: Number(item.template.version || 0) } : undefined
    cap.adapter = 'template'; cap.request_format = 'unified'; cap.media_type = item.mediaType
    cap.operations = [...item.operations]; cap.duration.required = item.mediaType === 'video'; cap.enabled = false
    models.push(cap)
  }
  directorySelection.value = []
  emit('update:modelValue', models)
}
function addManual() {
  const model = manualModel.value.trim()
  if (!model || props.modelValue.some(cap => cap.model === model)) return
  const cap = newMediaCapability(model)
  cap.upstream_model = manualUpstreamModel.value.trim() || model
  emit('update:modelValue', [...props.modelValue, cap])
  manualModel.value = ''; manualUpstreamModel.value = ''; advancedModel.value = model
  void nextTick(() => { modelPage.value = modelPages.value })
  error.value = ''
}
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
function setUpstreamModel(c: MediaCapability, value: string) {
  c.upstream_model = value.trim() || c.model
}
function selectOperation(c: MediaCapability, operation: string, enabled: boolean) {
  if (!templateOptions(c, 'operations').includes(operation)) return
  c.operations = enabled ? [...new Set([...c.operations, operation])] : c.operations.filter(value => value !== operation)
}
function setRules(modelName: string, event: Event) {
  try {
    const rules = JSON.parse(val(event))
    if (!Array.isArray(rules) || rules.some(rule => !rule || typeof rule !== 'object' || Array.isArray(rule))) throw new Error('invalid')
    edit(modelName, c => { c.template_rules = rules }); error.value = ''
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
  <section class="space-y-4 rounded-xl border border-gray-200 bg-white p-3 dark:border-dark-600 dark:bg-dark-900 sm:p-5">
    <div class="flex flex-wrap items-center justify-between gap-2"><h3 class="font-semibold">{{ tr('模型配置','Model configuration') }}</h3><div class="flex gap-2"><button class="btn btn-secondary" type="button" :disabled="loading || retryAfterRemaining > 0" @click="sync">{{ loading ? tr('同步中…','Syncing…') : retryAfterRemaining > 0 ? `${tr('等待','Wait')} ${retryAfterRemaining}s` : tr('一键拉取全部模型','Import all models') }}</button></div></div>
    <p class="text-xs text-gray-500">{{ tr('拉取模型后，在账号内选择协议模板、配置请求能力并保存。测试通过后启用；业务调用需要匹配分组或渠道定价。','Import models, bind a template, configure request capabilities and save this account. Test before enabling; requests require matching group or channel pricing.') }}</p>
    <p v-if="mappingConflict" class="text-xs text-amber-600">{{ tr('旧映射与媒体能力不一致：当前按本表路由，保存后统一映射。','Legacy mappings differ from capabilities. This table determines routing; saving reconciles mappings.') }}</p>
    <p v-if="!canTest" class="text-xs text-gray-500">{{ tr('测试使用已保存的账号配置，请先保存新账号或配置修改。','Tests use saved settings. Save new accounts or changes first.') }}</p>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <p v-if="syncWarning" role="alert" class="text-sm text-amber-700 dark:text-amber-300">{{ syncWarning }}</p>
    <p v-if="importNotice" role="status" class="text-sm text-green-700">{{ importNotice }}</p>
    <div v-if="modelValue.length" class="flex flex-wrap items-center gap-2 rounded-lg bg-gray-50 p-3 dark:bg-dark-800"><label class="inline-flex items-center gap-2 text-sm"><input type="checkbox" :checked="allVisibleSelected" :indeterminate="someVisibleSelected" @change="toggleVisibleSelection" />{{ filteredModels.length === modelValue.length ? tr('全选模型', 'Select all') : tr('全选当前筛选', 'Select filtered') }}</label><span class="text-xs text-gray-500">{{ tr('已选 ' + selectedCount + ' 个（跨页）', selectedCount + ' selected across pages') }}</span><button type="button" class="btn btn-secondary" :disabled="!selectedCount" @click="openPicker()">{{ tr('搜索模板', 'Search templates') }}</button><select v-model="bulkTemplate" class="input min-w-0 sm:max-w-sm" aria-label="批量协议模板"><option value="">{{ tr('选择批量绑定模板', 'Select a template for the batch') }}</option><option v-for="row in templates" :disabled="!previewBinding(row).count" :key="row.id" :value="row.id">{{ bulkTemplateName(row) }}</option></select><button type="button" class="btn btn-secondary" :disabled="selectedCount === 0 || !bulkPreview?.count" @click="bindSelected">{{ tr('绑定所选', 'Bind selected') }} ({{ selectedCount }})</button><span class="text-xs text-gray-500"><span v-if="bulkPreview">{{ tr('可绑定','Eligible') }} {{ bulkPreview.count }} · {{ tr('不兼容','Incompatible') }} {{ bulkPreview.incompatible }} · {{ tr('已绑定','Bound') }} {{ bulkPreview.same }} · {{ bulkPreview.reasons }}</span> {{ tr('仅变更兼容模型并保持停用，其他模型不变。','Only compatible models change. They remain disabled.') }}</span></div>
    <details v-if="groupIDs.length" class="rounded-lg border border-gray-200 p-3 dark:border-dark-600" :open="!modelValue.length">
      <summary class="cursor-pointer text-sm font-medium">{{ tr('从分组目录添加', 'Add from group directory') }} · {{ modelDirectory.length }}</summary>
      <div class="mt-3"><div class="flex flex-wrap items-center justify-between gap-3"><label class="text-sm">{{ tr('模型分组','Model group') }}<select v-model.number="selectedGroup" class="input mt-1 sm:min-w-56" aria-label="选择模型分组"><option v-for="group in availableGroups" :key="group.id" :value="group.id">{{ group.name }}{{ group.name === `#${group.id}` ? '' : ` (#${group.id})` }}{{ group.status === 'inactive' ? '（已停用）' : '' }}</option></select></label><div class="flex items-center gap-2 text-xs text-gray-500"><span>{{ modelDirectory.filter(item=>item.enabled).length }} {{ tr('个可添加', 'available') }}</span><button type="button" class="btn btn-secondary btn-sm" :disabled="!modelDirectory.some(item=>item.enabled)" @click="toggleDirectorySelection">{{ directorySelection.length && directorySelection.length === modelDirectory.filter(item=>item.enabled).length ? tr('取消全选', 'Clear selection') : tr('全选可添加', 'Select available') }}</button><button type="button" class="btn btn-primary btn-sm" :disabled="!directorySelection.length" @click="addDirectorySelection">{{ tr('添加选中', 'Add selected') }} ({{ directorySelection.length }})</button></div></div><div v-if="modelDirectory.length" class="mt-3 grid max-h-64 gap-2 overflow-auto sm:grid-cols-2 xl:grid-cols-3"><label v-for="item in modelDirectory" :key="item.model" class="flex min-w-0 items-start gap-2 rounded-lg border p-2 text-sm dark:border-dark-600" :class="item.enabled ? 'cursor-pointer' : 'opacity-60'"><input v-model="directorySelection" type="checkbox" :value="item.model" :disabled="!item.enabled" :aria-label="'按分组选择模型 ' + item.model" /><span class="min-w-0"><span class="block break-all font-medium">{{ item.model }}</span><span class="block text-xs text-gray-500">{{ item.mediaType || tr('未分类', 'Uncategorized') }} · {{ item.reason || item.operations.join('/') }}</span></span></label></div><p v-else class="mt-3 text-sm text-gray-500">{{ tr('当前分组没有可添加的模型。','No more models in this group.') }}</p><p class="mt-2 text-xs text-gray-500">{{ tr('候选目录来自分组有效配置，已绑定模型会被隐藏。模板、操作或价格不完整的模型会保留原因并禁止添加。', 'Group candidates exclude existing models. Incomplete templates, operations or prices are marked and skipped.') }}</p></div>
    </details>
    <div class="grid gap-2 rounded-lg border p-3 dark:border-dark-600 xl:grid-cols-2" aria-label="手动添加模型"><div class="flex min-w-0 flex-wrap gap-2"><select v-model="selected" class="input min-w-0 basis-full sm:min-w-44 sm:flex-1" aria-label="模型候选"><option value="">{{ tr('选择同步候选模型','Select imported model') }}</option><option v-for="m in candidates" :key="m" :value="m">{{ m }}{{ sourceLabels[m] ? ' · ' + sourceLabels[m] : '' }}</option></select><button type="button" class="btn btn-secondary" :disabled="!selected || modelValue.some(c => c.model === selected)" @click="add(selected)">{{ tr('添加到账号','Add to account') }}</button></div><div class="flex min-w-0 flex-wrap gap-2"><input v-model="manualModel" class="input min-w-0 basis-full sm:min-w-32 sm:flex-1" :placeholder="tr('手动输入公开模型 ID','Public model ID')" @keyup.enter="addManual" /><input v-model="manualUpstreamModel" class="input min-w-0 basis-full sm:min-w-32 sm:flex-1" :placeholder="tr('上游模型 ID（可选）','Upstream model ID (optional)')" @keyup.enter="addManual" /><button type="button" class="btn btn-secondary" :disabled="!manualModel.trim()" @click="addManual">{{ tr('手动添加','Add manually') }}</button></div></div>
    <p v-if="!modelValue.length" class="text-sm text-gray-500">{{ tr('先同步候选模型或手动添加。','Discover models or add one manually.') }}</p>
    <div v-else class="space-y-4">
      <div class="flex flex-wrap items-end gap-2 rounded-lg border p-3 dark:border-dark-600">
        <label class="min-w-0 grow basis-full text-xs text-gray-500 sm:basis-48">{{ tr('搜索', 'Search') }}<input v-model="modelSearch" class="input mt-1 w-full" aria-label="搜索账号模型" :placeholder="tr('公开模型或上游模型','Public or upstream model')" /></label>
        <label class="text-xs text-gray-500">{{ tr('启用状态', 'Status') }}<select v-model="modelStatusFilter" class="input mt-1"><option value="">{{ tr('全部', 'All') }}</option><option value="enabled">{{ tr('已启用', 'Enabled') }}</option><option value="disabled">{{ tr('已停用', 'Disabled') }}</option></select></label>
        <label class="text-xs text-gray-500">{{ tr('媒体类型', 'Media type') }}<select v-model="modelTypeFilter" class="input mt-1"><option value="">{{ tr('全部', 'All') }}</option><option value="image">{{ tr('图片', 'Image') }}</option><option value="video">{{ tr('视频', 'Video') }}</option><option value="audio">{{ tr('音频', 'Audio') }}</option></select></label>
        <label class="text-xs text-gray-500">{{ tr('模板状态', 'Template status') }}<select v-model="modelTemplateFilter" class="input mt-1"><option value="">{{ tr('全部', 'All') }}</option><option value="bound">{{ tr('已绑定', 'Bound') }}</option><option value="missing">{{ tr('缺少模板', 'Missing template') }}</option></select></label>
        <span class="text-xs text-gray-500">{{ filteredModels.length }} {{ tr('个模型', 'models') }} · {{ modelPage }} / {{ modelPages }}</span>
        <button type="button" class="btn btn-secondary" :disabled="modelPage <= 1" @click="modelPage--">{{ tr('上一页', 'Previous') }}</button><button type="button" class="btn btn-secondary" :disabled="modelPage >= modelPages" @click="modelPage++">{{ tr('下一页', 'Next') }}</button>
      </div>
      <template v-for="c in pagedModels" :key="c.model">
      <article class="min-w-0 rounded-xl border p-4 shadow-sm transition-colors dark:border-dark-600" :class="c.enabled ? 'border-teal-200 bg-teal-50/30 dark:bg-teal-950/10' : 'border-gray-200 dark:bg-dark-800/50'">
        <div class="grid min-w-0 gap-4 md:grid-cols-2 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(180px,0.7fr)]">
          <div class="min-w-0 text-xs text-gray-500"><span class="mb-1.5 flex items-center gap-2"><input v-model="selectedModels" type="checkbox" :value="c.model" :aria-label="'选择模型 ' + c.model" /><span>{{ tr('公开模型名称','Public model') }}</span></span><p class="break-all rounded border px-2 py-1.5 font-medium text-gray-700 dark:border-dark-600 dark:text-gray-200">{{ c.model }}</p></div>
          <div class="min-w-0 text-xs text-gray-500"><span class="mb-1.5 block">{{ tr('上游映射（实际发送）','Upstream model (sent to provider)') }}</span><p class="break-all rounded border px-2 py-1.5 text-gray-700 dark:border-dark-600 dark:text-gray-200">{{ c.upstream_model || c.model }}</p></div>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs"><span class="break-words">{{ c.media_type || tr('待选接口','Choose interface') }}</span><label class="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap"><input type="checkbox" :aria-label="tr('启用模型','Enable model')" :checked="c.enabled" :disabled="!c.template_ref || !c.media_type || !c.operations.length" @change="edit(c.model,c => c.enabled = ($event.target as HTMLInputElement).checked)" />{{ tr('启用','Enabled') }}</label></div>
        </div>
        <div class="mt-3 flex flex-wrap items-center justify-between gap-3 border-t pt-3 dark:border-dark-600">
          <div class="min-w-0 space-y-1 text-xs"><p class="break-words text-gray-600 dark:text-gray-300">{{ effectiveTemplateLabel(c) }}</p><p class="text-gray-400">{{ testStatus(c) }}</p></div>
          <div class="flex flex-wrap gap-3 text-sm dark:[&_button]:text-primary-300"><button v-if="!c.template_ref && !c.adapter" type="button" class="rounded-md bg-primary-50 px-2 py-1 text-xs font-medium text-primary-700 dark:bg-primary-950/60" @click="advancedModel = c.model">{{ tr('智能推荐', 'Suggestions') }}</button><button type="button" data-testid="media-model-test" class="text-primary-600 disabled:opacity-40" :disabled="!canTest" @click="testingModel = c.model">{{ tr('测试 / 查看','Test / view') }}</button><button type="button" data-testid="media-model-edit" class="text-primary-600" @click="advancedModel = advancedModel === c.model ? null : c.model">{{ tr('配置请求能力','Configure capabilities') }}</button><button type="button" class="text-primary-600" @click="copyModel(c.model)">{{ tr('复制','Copy') }}</button><button type="button" class="text-red-600" @click="removeModel(c.model)">{{ tr('移除','Remove') }}</button></div>
        </div>
      <BaseDialog :show="advancedModel === c.model" :title="tr('编辑媒体模型','Edit media model') + ' · ' + c.model" width="extra-wide" close-on-click-outside @close="advancedModel = null">
        <MediaBindingAdvice v-if="advancedModel === c.model" :model="c" :templates="templates" @apply="acceptAdvice(c, $event)" />
        <div v-if="undoDraft?.before.model === c.model && undoDraft.after === JSON.stringify(c)" class="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-lg bg-teal-50 p-3 text-sm text-teal-800 dark:bg-teal-950/40 dark:text-teal-200">
          {{ tr('已采纳到草稿，尚未保存。', 'Suggestion applied to draft. Not saved yet.') }}
          <button type="button" class="btn btn-secondary" data-testid="advice-undo" @click="undoAdvice">{{ tr('撤销采纳', 'Undo suggestion') }}</button>
        </div>
        <div class="min-w-0 rounded-lg bg-gray-50 p-4 dark:bg-dark-800"><div class="grid min-w-0 gap-4 sm:grid-cols-2 [&>label]:min-w-0 [&_input:not([type=checkbox])]:w-full [&_select]:w-full">
        <label class="text-xs">{{ tr('公开模型名称','Public model') }}<input class="input mt-1" :value="c.model" :aria-label="tr('模型名称','Model')" @change="renameModel(c.model,val($event))" /></label>
        <label class="text-xs">{{ tr('上游映射（实际发送）','Upstream model (sent to provider)') }}<input class="input mt-1" :value="c.upstream_model" :aria-label="tr('上游映射','Upstream mapping')" @change="edit(c.model,c => setUpstreamModel(c,val($event)))" /></label>
        <label class="text-xs">{{ tr('协议模板', 'Protocol template') }}<select class="input mt-1" aria-label="协议模板" :value="c.template_ref?.id || ''" @change="edit(c.model,c => chooseTemplate(c,val($event))); advancedModel = c.model"><option value="">{{ tr('请选择模板', 'Choose template') }}</option><option v-for="row in templates" :disabled="!!incompatibility(row,c)" :key="row.id" :value="row.id">{{ bulkTemplateName(row) }}</option></select><button class="mr-3 mt-2 text-primary-600" type="button" @click.prevent="openPicker(c.model)">{{ tr('搜索并选择模板', 'Search templates') }}</button><a class="text-primary-600" :href="'/admin/media?tab=templates&account_id=' + (accountId || '')">{{ tr('管理协议模板', 'Manage templates') }}</a><span class="mt-2 block text-amber-700 dark:text-amber-300">{{ tr('改绑后将停用此模型，保存账号后生效。', 'Rebinding disables this model when the account is saved.') }}</span></label>
        <p v-if="selectedTemplate(c)?.description" class="text-xs text-gray-500">{{ selectedTemplate(c)?.description }}</p>
         <label v-if="c.template_ref" class="text-xs">{{ tr('输出媒体类型','Output media type') }}<select class="input mt-1" :aria-label="tr('输出媒体类型','Output media type')" :value="c.media_type" @change="edit(c.model,c => selectMediaType(c,val($event)))"><option value="">{{ tr('请选择输出媒体类型','Choose output media type') }}</option><option v-if="c.media_type && !templateOptions(c,'media_types').includes(c.media_type)" :value="c.media_type">{{ c.media_type }} · {{ tr('当前配置','Current configuration') }}</option><option v-for="mediaType in templateOptions(c,'media_types')" :key="mediaType" :value="mediaType">{{ mediaType }}</option></select></label>
         <fieldset v-if="c.template_ref" class="text-xs"><legend>{{ tr('启用操作','Enabled operations') }}</legend><label v-for="operation in templateOptions(c,'operations')" :key="operation" class="mr-3 inline-flex items-center gap-1"><input type="checkbox" :aria-label="tr('启用操作 ','Enable operation ') + operation" :checked="c.operations.includes(operation)" @change="edit(c.model,c => selectOperation(c,operation,($event.target as HTMLInputElement).checked))" />{{ operation }}</label><p v-if="!c.media_type || !c.operations.length" class="mt-1 text-amber-600">{{ tr('请明确选择输出媒体类型及至少一项操作。','Choose an output media type and at least one operation.') }}</p></fieldset>
         <MediaFieldAdvice v-if="c.template_ref && selectedTemplate(c) && c.operations.length" :key="c.template_ref.id" class="sm:col-span-2 [&_input[type=checkbox]]:!w-auto" :config="selectedTemplate(c)!" :legacy="c.field_mapping" :operations="c.operations" :model-value="c.template_rules || []" @update:model-value="rules => edit(c.model,c=>c.template_rules=rules)" />
         <MediaParameterRulesEditor v-if="c.template_ref" class="sm:col-span-2" :model-value="c.template_rules || []" @update:model-value="rules => edit(c.model,c=>c.template_rules=rules)" />
         <label v-if="c.template_ref" class="text-xs sm:col-span-2">{{ tr('高级规则 JSON','Advanced rules JSON') }}<textarea class="input mt-1 w-full font-mono text-xs" :aria-label="tr('账号模板规则覆盖','Account template rule overrides')" :value="JSON.stringify(c.template_rules || [],null,2)" @change="setRules(c.model,$event)" /></label>
        <template v-if="c.media_type === 'video'"><label class="text-xs">{{ tr('时长规则','Duration rule') }}<select class="input" :value="c.duration.mode" @change="edit(c.model,c => c.duration.mode = val($event))"><option value="fixed">{{ tr('固定','Fixed') }}</option><option value="enum">{{ tr('档位','Options') }}</option><option value="range">{{ tr('范围','Range') }}</option><option value="unknown">{{ tr('未知','Unknown') }}</option></select></label><label v-if="['fixed','enum'].includes(c.duration.mode)" class="text-xs">{{ tr('秒数','Seconds') }}<input class="input" :value="c.duration.values.join(', ')" @change="edit(c.model,c => c.duration.values = csv(val($event)).map(Number))" /></label><template v-if="c.duration.mode === 'range'"><label class="text-xs">{{ tr('最短秒数','Minimum seconds') }}<input type="number" min="1" class="input" :value="c.duration.min" @change="edit(c.model,c => c.duration.min = Number(val($event)))" /></label><label class="text-xs">{{ tr('最长秒数','Maximum seconds') }}<input type="number" min="1" class="input" :value="c.duration.max" @change="edit(c.model,c => c.duration.max = Number(val($event)))" /></label></template><label class="text-xs">{{ tr('默认秒数','Default seconds') }}<input type="number" min="1" class="input" :value="c.duration.default" @change="edit(c.model,c => c.duration.default = val($event) ? Number(val($event)) : null)" /></label><label class="flex items-center gap-2 text-xs"><input type="checkbox" :checked="c.duration.required" @change="edit(c.model,c => c.duration.required = ($event.target as HTMLInputElement).checked)" />{{ tr('请求必须指定时长','Explicit duration required') }}</label></template>
        <label v-if="c.media_type === 'image'" class="text-xs">{{ tr('图片像素尺寸','Image sizes') }}<input class="input" :value="c.sizes.join(', ')" @change="edit(c.model,c => c.sizes = csv(val($event)))" /></label>
        <template v-if="c.media_type && c.media_type !== 'audio'"><label v-for="field in ['resolutions','aspect_ratios','qualities'] as const" :key="field" class="text-xs">{{ ({resolutions:tr('分辨率档位','Resolution tiers'),aspect_ratios:tr('宽高比','Aspect ratios'),qualities:tr('质量','Quality')})[field] }}<input class="input" :value="c[field]?.join(', ')" @change="edit(c.model,c => c[field] = csv(val($event)))" /></label><label class="text-xs">{{ tr('分辨率规则','Resolution policy') }}<select class="input" :value="c.resolution_policy" @change="edit(c.model,c => c.resolution_policy = val($event))"><option value="optional">{{ tr('可选','Optional') }}</option><option value="required">{{ tr('必填','Required') }}</option><option value="omit">{{ tr('省略','Omit') }}</option></select></label></template>
      </div><details class="mt-3 text-xs"><summary class="cursor-pointer">{{ tr('协议与执行限制覆盖','Protocol and execution overrides') }}</summary><div class="mt-3 grid gap-3 sm:grid-cols-2"><label>{{ tr('请求格式','Request formats') }}<input class="input" :value="c.formats.join(', ')" @change="edit(c.model,c => c.formats = csv(val($event)))" /></label><label>{{ tr('接口用途','Operations') }}<input class="input" :value="c.operations.join(', ')" @change="edit(c.model,c => c.operations = csv(val($event)))" /></label><label>{{ tr('允许产物域名','Allowed artifact hosts') }}<input class="input" :value="c.artifact_hosts.join(', ')" @change="edit(c.model,c => c.artifact_hosts = csv(val($event)))" /></label><label v-for="field in ['max_request_bytes','max_concurrent_tasks','observation_seconds'] as const" :key="field">{{ ({max_request_bytes:tr('请求上限 bytes','Request limit bytes'),max_concurrent_tasks:tr('任务并发','Task concurrency'),observation_seconds:tr('观察期限秒','Observation seconds')})[field] }}<input class="input" type="number" min="1" :value="c.limits[field]" @change="edit(c.model,c => c.limits[field] = Number(val($event)))" /></label><label>{{ tr('查询间隔秒','Poll interval seconds') }}<input class="input" type="number" min="1" max="300" :value="c.delivery.poll_seconds" @change="edit(c.model,c => c.delivery.poll_seconds = Number(val($event)))" /></label><label v-for="(_,target) in c.usage_fields" :key="target">{{ target }}<input class="input" :value="c.usage_fields[target]" @change="edit(c.model,c => c.usage_fields[target] = val($event))" /></label><template v-for="(material,kind) in c.materials" :key="kind"><label>{{ kind }} · {{ tr('素材数量上限','Maximum reference count') }}<input class="input" type="number" min="0" :value="material.max_count" @change="edit(c.model,c => c.materials[kind].max_count = Number(val($event)))" /></label><label>{{ tr('素材文件上限 bytes','Reference file limit bytes') }}<input class="input" type="number" min="1" :value="material.max_file_bytes" @change="edit(c.model,c => c.materials[kind].max_file_bytes = Number(val($event)))" /></label></template></div></details></div>
      </BaseDialog>
    </article></template></div>
    <BaseDialog :show="picker !== null" width="extra-wide" :title="tr('选择协议模板','Choose protocol') + ' · ' + (picker || selectedCount)" @close="picker=null">
      <input v-model="templateSearch" type="search" class="input mb-3" :placeholder="tr('搜索名称、模式、ID 或说明','Search by name, mode, ID or description')" />
      <div class="max-h-[60vh] space-y-2 overflow-y-auto">
        <button v-for="row in pickerRows" :key="row.id" type="button" :disabled="!previewBinding(row).count" class="block w-full space-y-1 rounded-xl border p-3 text-left text-sm hover:border-primary-500 disabled:cursor-not-allowed disabled:bg-gray-100 disabled:text-gray-500 dark:border-dark-600 dark:disabled:bg-dark-800" @click="pickTemplate(row)">
          <strong>{{ bulkTemplateName(row) }}</strong>
          <span class="ml-2">{{ row.status }} · {{ ((row.published_config ?? row.config).media_types as string[] || []).join(' / ') }} · {{ ((row.published_config ?? row.config).operations as string[] || []).join(' / ') }}</span>
          <span class="block text-xs text-gray-500">{{ row.config.description || row.id }}</span>
          <span class="block text-xs">{{ tr('可绑定','Eligible') }} {{ previewBinding(row).count }} · {{ tr('已绑定','Bound') }} {{ previewBinding(row).same }} · {{ tr('不兼容','Incompatible') }} {{ previewBinding(row).incompatible }} {{ previewBinding(row).reasons }}</span>
        </button>
        <p v-if="!pickerRows.length" class="p-6 text-center text-sm text-gray-500">{{ tr('没有匹配的模板', 'No matching templates') }}</p>
      </div>
    </BaseDialog>
    <AccountTestModal v-if="account && testingModel !== null" :show="true" :account="account" :initial-model-id="testingModel" @close="testingModel = null" />
  </section>
</template>
