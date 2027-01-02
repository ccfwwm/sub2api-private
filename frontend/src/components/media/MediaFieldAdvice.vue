<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { suggestRenames } from './mediaAdvice'
import { useMediaText } from './useMediaText'

type Rule = Record<string, unknown>
const props = defineProps<{
  config: Rule; modelValue: Rule[]; operations: string[]; legacy?: unknown; shared?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [rules: Rule[]] }>()
const tr = useMediaText()
const fields = ref('')
const selected = ref<string[]>([])
const undo = ref<{ previous: Rule[]; next: string }>()
const matches = computed(() => suggestRenames(fields.value.trim().split(/[\s,，]+/), props.operations, props.config, props.modelValue, props.legacy))
const pending = computed(() => matches.value.filter(item => !item.conflict && selected.value.includes(item.target)))
watch(matches, () => { selected.value = [] })
function apply() {
  if (!pending.value.length) return
  const additions = pending.value.map(({ source, target }) => ({ phase: 'wire', op: 'rename', source, target }))
  const next = [...props.modelValue, ...additions]
  undo.value = { previous: props.modelValue.slice(), next: JSON.stringify(next) }
  emit('update:modelValue', next)
}
function reverse() {
  if (undo.value && undo.value.next === JSON.stringify(props.modelValue)) emit('update:modelValue', undo.value.previous)
  undo.value = undefined
}
</script>

<template>
  <section class="min-w-0 space-y-2 rounded-xl border border-teal-200 bg-teal-50/50 p-4 text-xs dark:border-teal-800 dark:bg-teal-950/20">
    <h4 class="text-sm font-semibold text-teal-800 dark:text-teal-200">{{ tr('字段映射建议', 'Field mapping suggestions') }}</h4>
    <label class="block leading-5 text-gray-600 dark:text-gray-300">
      {{ tr('填写上游文档中的字段名，用逗号分隔。仅在发送前重命名，保留原始值与计价参数。', 'Enter upstream field names separated by commas. Renames apply after pricing and keep original values.') }}
      <input v-model="fields" type="text" autocomplete="off" data-testid="mapping-fields" class="input mt-1.5 w-full" placeholder="duration, aspect_ratio, output_resolution" />
    </label>
    <div v-if="undo && undo.next === JSON.stringify(modelValue)" class="flex flex-wrap items-center justify-between gap-2" role="status">
      {{ tr('已添加到草稿，尚未保存。', 'Added to the unsaved draft.') }}
      <button type="button" class="btn btn-sm btn-secondary" data-testid="mapping-undo" @click="reverse">{{ tr('撤销映射', 'Undo mapping') }}</button>
    </div>
    <template v-else-if="fields.trim()">
      <p v-if="!matches.length" class="text-amber-800 dark:text-amber-200">{{ tr('当前操作、字段或自定义请求体无法安全推断，请手动配置。', 'No safe match for this operation, field or custom body. Configure manually.') }}</p>
      <label v-for="match in matches" :key="match.target" class="flex flex-wrap items-center gap-2 rounded-lg bg-white p-2 dark:bg-dark-800">
        <input v-model="selected" type="checkbox" :value="match.target" :disabled="match.conflict" />
        <code>{{ match.source }} → {{ match.target }}</code>
        <span v-if="match.conflict" class="text-amber-700 dark:text-amber-300">{{ tr('字段或已有规则冲突，不会覆盖。', 'Field or rule conflict. No overwrite.') }}</span>
        <span v-else class="text-gray-500 dark:text-gray-300">{{ tr('示例', 'Example') }} · {{ match.example }} → {{ match.example }}</span>
      </label>
      <div v-if="pending.length" class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ shared ? tr('保存后影响引用此模板的新请求。', 'Saving affects new requests using this template.') : tr('仅此账号模型。分组规则仍可覆盖。', 'This account model only. Group overrides may still apply.') }}</span>
        <button type="button" class="btn btn-sm btn-primary" data-testid="mapping-apply" @click="apply">{{ tr('确认添加映射', 'Add selected mappings') }}</button>
      </div>
    </template>
  </section>
</template>
