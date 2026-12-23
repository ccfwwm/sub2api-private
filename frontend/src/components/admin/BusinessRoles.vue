<template>
  <div class="space-y-2">
    <input v-model="value" class="input" :placeholder="placeholder" :aria-label="placeholder" />
    <div class="flex flex-wrap gap-1.5">
      <button v-for="role in choices" :key="role" type="button" :aria-pressed="selected.includes(role)"
        :class="['badge', selected.includes(role) ? 'badge-primary' : 'badge-gray']" @click="toggle(role)">
        {{ selected.includes(role) ? '✓' : '+' }} {{ role }}
      </button>
    </div>
    <template v-if="expiries">
      <label v-for="role in selected" :key="role" class="flex flex-wrap items-center gap-2 text-xs">
        <span class="min-w-24">{{ role }}</span>
        <input type="datetime-local" class="input w-auto" :value="localTime(expiries[role])"
          @change="setExpiry(role, ($event.target as HTMLInputElement).value)" />
        <span v-if="!expiries[role]">{{ t('admin.users.form.permanent') }}</span>
      </label>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { parseBusinessRoles, localTime, toExpiry } from './businessRoles'
const { t } = useI18n()
const props = defineProps<{ placeholder: string; options?: string[] }>()
const value = defineModel<string>({ required: true })
const expiries = defineModel<Record<string,string>>('expiries')
const selected = computed(() => parseBusinessRoles(value.value))
const choices = computed(() => [...new Set(['zerowallscience', 'compainexus', 'vip', 'student', 'free', 'special', ...(props.options ?? []), ...selected.value])])
function toggle(role: string) {
  const roles = new Set(selected.value)
  if (roles.has(role)) roles.delete(role)
  else roles.add(role)
  value.value = [...roles].join(', ')
}
function setExpiry(role: string, date: string) {
  const result = { ...expiries.value }
  if (date) result[role] = toExpiry(date)
  else delete result[role]
  expiries.value = result
}
</script>
