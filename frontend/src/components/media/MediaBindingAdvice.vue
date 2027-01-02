<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { MediaConfigRecord } from '@/api/media'
import type { MediaCapability } from '@/types/media'
import { adviceFor, applyAdvice } from './mediaAdvice'
import { protocolName } from './protocolDisplay'
import { useMediaText } from './useMediaText'

const props = defineProps<{ model: MediaCapability; templates: MediaConfigRecord[] }>()
const emit = defineEmits<{ apply: [model: MediaCapability] }>()
const tr = useMediaText()
const criteria = reactive({ operation: '', encoding: '', frames: false })
const chosen = ref('')
const advice = computed(() => adviceFor(props.model, props.templates, criteria))
const active = computed(() => advice.value.choices.find(item => item.row.id === chosen.value))
const recommended = computed(() => advice.value.eligible && advice.value.choices.length === 1)
const labels = computed(() => ({
  image: tr('图片生成', 'Image generation'), image_edit: tr('图片编辑', 'Image editing'),
  video: tr('视频生成', 'Video generation'), audio: tr('音频生成', 'Audio generation'),
  speech: tr('语音合成', 'Speech synthesis'), chat_music: tr('音乐生成', 'Music generation'), gemini_image: 'Gemini Image'
}))
watch(advice, () => { chosen.value = '' })
function apply() {
  if (!active.value) return
  const draft = applyAdvice(props.model, active.value.row, criteria)
  if (draft) emit('apply', draft)
}
</script>

<template>
  <section class="mb-4 space-y-3 rounded-xl border border-primary-200 bg-gradient-to-br from-primary-50 via-white to-teal-50/60 p-4 text-sm dark:border-primary-800 dark:from-primary-950/40 dark:via-dark-800 dark:to-teal-950/20">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h4 class="flex items-center gap-2 font-semibold text-primary-800 dark:text-primary-200">
        <svg class="h-5 w-5" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><path d="M10 3q1 9 9 9-8 1-9 9-1-8-9-9 8 0 9-9ZM19 2v6m-3-3h6"/></svg>
        {{ tr('智能推荐', 'Template suggestions') }}
      </h4>
      <span class="text-xs text-gray-500 dark:text-gray-300">{{ tr('本地匹配 · 不发送请求', 'Local matching · No requests') }}</span>
    </div>
    <p v-if="model.template_ref || model.adapter" class="text-xs leading-5">
      {{ tr('已配置协议。智能推荐会保留现有设置，如需改绑请手动选择模板。', 'An existing protocol is configured. To replace it, select a template manually.') }}
    </p>
    <template v-else>
      <div class="flex flex-wrap items-end gap-3">
        <label class="min-w-0 grow text-xs">{{ tr('请求操作', 'Operation') }}
          <select v-if="!model.operations.length" v-model="criteria.operation" class="input mt-1 w-full" data-testid="advice-operation">
            <option value="">{{ tr('选择操作来匹配协议', 'Select an operation') }}</option>
            <option v-for="(label, op) in labels" :key="op" :value="op">{{ label }}</option>
          </select>
          <span v-else class="mt-1 block py-2 font-medium">{{ model.operations.join(' / ') }}</span>
        </label>
        <label class="min-w-0 grow text-xs">{{ tr('上游提交格式', 'Upstream encoding') }}
          <select v-model="criteria.encoding" class="input mt-1 w-full" data-testid="advice-encoding" :disabled="!advice.operations.length">
            <option value="">{{ tr('未指定', 'Any') }}</option>
            <option value="json">JSON</option><option value="multipart">multipart</option><option value="form">form</option>
          </select>
        </label>
        <label class="inline-flex items-center gap-2 py-2 text-xs"><input v-model="criteria.frames" type="checkbox" />{{ tr('首尾帧分字段传送', 'Separate first and last frames') }}</label>
      </div>
      <p class="text-xs leading-5 text-gray-600 dark:text-gray-300" aria-live="polite">
        {{ !advice.eligible ? tr('信息不足，请核对操作和媒体类型。模型名不能确定协议。', 'Check the operation and output type. Model names alone cannot identify the protocol.')
          : !advice.choices.length ? tr('没有兼容的已发布模板，请核对格式或手动配置。', 'No matching published templates. Check the encoding or configure manually.')
          : recommended ? tr('仅一个已发布模板符合所选条件，请核对字段后确认。', 'One published template matches. Review its fields before applying.')
          : tr('多个已发布模板符合条件，请对照上游文档手动选择。', 'Multiple published templates match. Compare with your upstream documentation.') }}
      </p>
      <div v-if="advice.eligible" class="grid max-h-48 gap-2 overflow-y-auto sm:grid-cols-2">
        <label v-for="item of advice.choices" :key="item.row.id" class="flex min-w-0 cursor-pointer items-start gap-2 rounded-lg border bg-white p-3 dark:bg-dark-800"
          :class="chosen === item.row.id ? 'border-primary-500 ring-1 ring-primary-500' : 'border-gray-200 dark:border-dark-600'">
          <input v-model="chosen" type="radio" name="advice-template" :value="item.row.id" class="mt-1 shrink-0" />
          <span class="min-w-0 break-words">
            <strong class="block text-sm">{{ protocolName(item.row, true, tr('zh', 'en') === 'en') }}</strong>
            <span class="block text-xs text-primary-700 dark:text-primary-300">{{ advice.mediaType }} · {{ advice.operations.join(' / ') }} · {{ item.encodings.join(' / ') || '—' }}</span>
            <span v-for="(rule, i) of item.materials" :key="i" class="mt-1 block text-xs text-gray-500 dark:text-gray-300">
              {{ rule.role || rule.kind }} → {{ rule.target }} · {{ rule.shape || 'preserve' }} / {{ rule.encoding || 'preserve' }}
            </span>
          </span>
        </label>
      </div>
      <div v-if="active" class="space-y-2 rounded-lg border border-primary-200 bg-white p-3 dark:border-primary-800 dark:bg-dark-900">
        <p class="break-all font-medium">{{ tr('未绑定', 'Unbound') }} → {{ active.row.id }} · v{{ active.row.published_version }}</p>
        <p class="text-xs">{{ model.media_type || '—' }} → {{ advice.mediaType }} · {{ model.operations.join(' / ') || '—' }} → {{ advice.operations.join(' / ') }}</p>
        <p class="text-xs text-gray-600 dark:text-gray-300">{{ tr('仅更新此账号的模型草稿，保持停用。保留上游映射、已有规则和定价，保存后分组规则仍可覆盖。', 'Updates this account draft only. The model stays disabled. Existing mapping, rules and prices are preserved. Group overrides may still apply.') }}</p>
        <button type="button" class="btn btn-primary" data-testid="advice-apply" @click="apply">{{ tr('确认采纳到草稿', 'Apply to draft') }}</button>
      </div>
    </template>
  </section>
</template>
