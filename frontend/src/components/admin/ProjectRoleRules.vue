<template>
  <details class="mb-3 rounded-xl border border-gray-200 p-3 text-sm dark:border-dark-600" @toggle="load">
    <summary class="cursor-pointer font-medium">{{ t('admin.groups.form.projectRules') }}</summary>
    <p class="my-3 text-gray-500">{{ t('admin.groups.form.ruleHint') }}</p>
    <form v-if="loaded" @submit.prevent="save">
      <div v-for="(rule, i) in rules" :key="i" class="mb-3 grid gap-2 rounded-lg bg-gray-50 p-3 dark:bg-dark-800 sm:grid-cols-3 lg:grid-cols-5">
        <label>{{ t('admin.groups.form.ruleProject') }}
          <select class="input" v-model="rule.project_code">
            <option>zerowallscience</option><option>compainexus</option>
          </select>
        </label>
        <label>{{ t('admin.groups.form.rulePriority') }}<input class="input" type="number" v-model.number="rule.priority" required /></label>
        <label>{{ t('admin.groups.form.ruleSource') }}<input class="input" v-model.trim="rule.signup_source" placeholder="email" /></label>
        <label>{{ t('admin.groups.form.ruleDomain') }}<input class="input" v-model.trim="rule.email_domain" placeholder="example.edu" /></label>
        <label>{{ t('admin.groups.form.ruleAttribute') }}<input class="input" type="number" v-model.number="rule.attribute_id" min="0" /></label>
        <label>{{ t('admin.groups.form.ruleValue') }}<input class="input" v-model="rule.attribute_value" /></label>
        <label class="sm:col-span-2">{{ t('admin.users.form.businessRoles') }}<input class="input" v-model="rule.text" placeholder="project_school, project_trial" required /></label>
        <label>{{ t('admin.groups.form.ruleDays') }}<input class="input" type="number" min="0" max="36500" v-model.number="rule.days" required /></label>
        <button type="button" class="text-red-500" @click="rules.splice(i, 1)">{{ t('common.delete') }}</button>
      </div>
      <button type="button" class="btn btn-secondary mr-2" @click="add">{{ t('admin.groups.form.addRule') }}</button>
      <button class="btn btn-primary" :disabled="saving">{{ t('common.save') }}</button>
    </form>
  </details>
  <TotpStepUpDialog :controller="stepUp" />
</template>
<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useStepUp } from '@/composables/useStepUp'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { parseBusinessRoles } from './businessRoles'

interface Rule {
  project_code: string
  signup_source: string
  email_domain: string
  priority: number
  attribute_id: number
  attribute_value: string
  days: number
  roles: string[]
}
const { t } = useI18n()
const store = useAppStore()
const stepUp = useStepUp()
const endpoint = '/admin/settings/project-role-rules'
const rules = ref<(Rule & { text: string })[]>([])
const loaded = ref(false)
const saving = ref(false)
function add() {
  rules.value.push({ project_code: 'zerowallscience', signup_source: 'email', email_domain: '', priority: 10,
    attribute_id: 0, attribute_value: '', days: 0, roles: [], text: '' })
}
async function load(event: Event) {
  if (loaded.value || !(event.target as HTMLDetailsElement).open) return
  try {
    const { data } = await apiClient.get<{ rules: Rule[] }>(endpoint)
    rules.value = data.rules.map(rule => ({ ...rule, text: rule.roles.join(', ') }))
    loaded.value = true
  } catch (e) { store.showError((e as Error).message) }
}
async function save() {
  saving.value = true
  try {
    const payload = rules.value.map(({ text, ...r }) => ({ ...r, attribute_id: Number(r.attribute_id), roles: parseBusinessRoles(text) }))
    await stepUp.run(() => apiClient.put(endpoint, { rules: payload }))
    rules.value.sort((a,b) => b.priority - a.priority)
    store.showSuccess(t('common.success'))
  } catch (e) { store.showError((e as Error).message) }
  finally { saving.value = false }
}
</script>
