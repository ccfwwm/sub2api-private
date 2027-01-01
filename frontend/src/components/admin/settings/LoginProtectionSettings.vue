<template>
  <section class="card space-y-5 p-6">
    <h2 class="text-lg font-semibold">{{ t('admin.settings.loginProtection.title') }}</h2>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <p v-if="notice" role="status" class="text-sm text-green-600">{{ notice }}</p>
    <p v-if="!settings && loading" role="status">{{ t('common.loading') }}</p>
    <fieldset v-if="settings" :disabled="busy" class="space-y-4">
      <div class="flex items-center justify-between gap-4">
        <div>
          <p id="login-cooldown-enabled" class="font-medium">{{ t('admin.settings.loginProtection.cooldown') }}</p>
          <p class="text-sm text-gray-500">{{ t('admin.settings.loginProtection.cooldownHint') }}</p>
        </div>
        <Toggle v-model="settings.cooldown_enabled" aria-labelledby="login-cooldown-enabled" />
      </div>
      <div v-if="settings.cooldown_enabled" class="space-y-3">
        <div class="grid gap-3 sm:grid-cols-3">
          <label class="text-sm">
            {{ t('admin.settings.loginProtection.threshold') }}
            <input v-model.number="settings.failure_threshold" type="number" min="1" max="20" class="input mt-1" />
          </label>
          <label class="text-sm">
            {{ t('admin.settings.loginProtection.retention') }}
            <input v-model.number="settings.failure_retention_minutes" type="number" min="1" :max="maxMinutes" class="input mt-1" />
          </label>
          <label class="text-sm">
            {{ t('admin.settings.loginProtection.resetIdle') }}
            <input v-model.number="settings.reset_idle_minutes" type="number" min="1" :max="maxMinutes" class="input mt-1" />
          </label>
        </div>
        <p class="text-sm text-gray-500">{{ t('admin.settings.loginProtection.tiersHint') }}</p>
        <div v-for="(_, index) in settings.cooldown_minutes" :key="index" class="flex flex-wrap items-end gap-2">
          <label class="min-w-36 text-sm">
            {{ t('admin.settings.loginProtection.tier', { index: index + 1 }) }}
            <input v-model.number="settings.cooldown_minutes[index]" type="number" min="1" :max="maxMinutes" class="input mt-1" />
          </label>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="index === 0" @click="moveTier(index, -1)">
            {{ t('admin.settings.loginProtection.moveUp') }}
          </button>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="index + 1 === settings.cooldown_minutes.length" @click="moveTier(index, 1)">
            {{ t('admin.settings.loginProtection.moveDown') }}
          </button>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="settings.cooldown_minutes.length === 1" @click="settings.cooldown_minutes.splice(index, 1)">
            {{ t('common.remove') }}
          </button>
        </div>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="settings.cooldown_minutes.length >= 10" @click="addTier">
          {{ t('admin.settings.loginProtection.addTier') }}
        </button>
      </div>
      <div class="flex items-center justify-between gap-4 border-t pt-4 dark:border-dark-700">
        <div>
          <p id="login-auto-ban-enabled" class="font-medium">{{ t('admin.settings.loginProtection.autoBan') }}</p>
          <p class="text-sm text-gray-500">{{ t('admin.settings.loginProtection.autoBanHint') }}</p>
        </div>
        <Toggle v-model="settings.auto_ban_enabled" aria-labelledby="login-auto-ban-enabled" />
      </div>
      <button type="button" class="btn btn-primary" :disabled="!valid" @click="save">{{ t('common.save') }}</button>
      <p v-if="!valid" class="text-sm text-red-600">{{ t('admin.settings.loginProtection.invalid') }}</p>
    </fieldset>
    <div class="space-y-3 border-t pt-4 dark:border-dark-700">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 class="font-semibold">{{ t('admin.settings.loginProtection.allowlist') }}</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.settings.loginProtection.allowlistHint') }}</p>
        </div>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="busy || allowlistLoading" @click="loadAllowlist">{{ t('common.refresh') }}</button>
      </div>
      <form class="flex flex-wrap items-end gap-2" @submit.prevent="addAllowlist">
        <label class="min-w-64 flex-1 text-sm">
          {{ t('admin.settings.loginProtection.network') }}
          <input v-model.trim="networkDraft" required type="text" class="input mt-1 w-full" placeholder="203.0.113.10 or 2001:db8::/32" />
        </label>
        <label class="min-w-48 flex-1 text-sm">
          {{ t('admin.settings.loginProtection.label') }}
          <input v-model.trim="labelDraft" type="text" class="input mt-1 w-full" />
        </label>
        <button type="submit" class="btn btn-primary btn-sm" :disabled="busy || allowlistBusy || !networkDraft">{{ t('admin.settings.loginProtection.addAllowlist') }}</button>
      </form>
      <p v-if="allowlistError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ allowlistError }}</p>
      <p v-if="allowlistNotice" role="status" class="text-sm text-green-600 dark:text-green-400">{{ allowlistNotice }}</p>
      <p v-if="allowlistLoading && !allowlistLoaded" role="status">{{ t('common.loading') }}</p>
      <p v-else-if="allowlistLoaded && allowlist.length === 0" class="text-sm text-gray-500">{{ t('admin.settings.loginProtection.allowlistEmpty') }}</p>
      <div v-else-if="allowlist.length" class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead>
            <tr class="border-b dark:border-dark-700">
              <th scope="col" class="p-2">{{ t('admin.settings.loginProtection.network') }}</th>
              <th scope="col" class="p-2">{{ t('admin.settings.loginProtection.label') }}</th>
              <th scope="col" class="p-2">{{ t('admin.settings.loginProtection.createdAt') }}</th>
              <th scope="col" class="p-2">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="entry in allowlist" :key="entry.id" class="border-b dark:border-dark-700">
              <td class="p-2"><code>{{ entry.network }}</code></td>
              <td class="p-2">{{ entry.label || '—' }}</td>
              <td class="whitespace-nowrap p-2">{{ new Date(entry.created_at).toLocaleString(locale) }}</td>
              <td class="p-2">
                <button type="button" class="btn btn-secondary btn-sm" :disabled="busy || allowlistBusy" @click="allowlistTarget = entry">{{ t('common.delete') }}</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="space-y-3 border-t pt-4 dark:border-dark-700">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h3 class="font-semibold">{{ t('admin.settings.loginProtection.bans') }}</h3>
        <div class="flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary btn-sm" :disabled="busy || bansLoading" @click="reload">{{ t('common.refresh') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="busy || !summary.outstanding" @click="retry">{{ t('admin.settings.loginProtection.retry') }} ({{ summary.outstanding }})</button>
        </div>
      </div>
      <p v-if="banError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ banError }}</p>
      <p v-if="actionError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ actionError }}</p>
      <p v-if="summary.failed" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ t('admin.settings.loginProtection.failedHint', { count: summary.failed }) }}</p>
      <p v-if="summary.delayed" role="alert" class="text-sm text-amber-700 dark:text-amber-300">{{ t('admin.settings.loginProtection.delayed', { count: summary.delayed }) }}</p>
      <p v-if="banNotice" role="status" class="text-sm text-gray-600 dark:text-gray-300">{{ banNotice }}</p>
      <p v-if="bansLoading && !bansLoaded" role="status">{{ t('common.loading') }}</p>
      <p v-else-if="bansLoaded && bans.length === 0" class="text-sm text-gray-500">{{ t('admin.settings.loginProtection.empty') }}</p>
      <div v-else-if="bans.length" class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead>
            <tr class="border-b dark:border-dark-700">
              <th scope="col" class="p-2">IP</th>
              <th scope="col" class="p-2">{{ t('admin.settings.loginProtection.location') }}</th>
              <th scope="col" class="p-2">{{ t('admin.settings.loginProtection.bannedAt') }}</th>
              <th scope="col" class="p-2">{{ t('admin.settings.loginProtection.reason') }}</th>
              <th scope="col" class="p-2">{{ t('admin.settings.loginProtection.firewall') }}</th>
              <th scope="col" class="p-2">Nginx</th>
              <th scope="col" class="p-2">{{ t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ban in bans" :key="ban.ip" class="border-b dark:border-dark-700">
              <td class="p-2"><code>{{ ban.ip }}</code></td>
              <td class="p-2"><IpGeoCell :ip="ban.ip" /></td>
              <td class="whitespace-nowrap p-2">{{ new Date(ban.banned_at).toLocaleString(locale) }}</td>
              <td class="p-2">
                {{ ban.reason === 'reserved_email_prefix' ? t('admin.settings.loginProtection.reservedPrefix') : ban.reason }}
                <span class="block text-xs text-gray-500 dark:text-gray-400">{{ t('admin.settings.loginProtection.requestedAt', { time: new Date(ban.updated_at).toLocaleString(locale) }) }}</span>
              </td>
              <td v-for="layer in layers" :key="layer" class="whitespace-nowrap p-2">
                <span class="inline-flex rounded px-2 py-1 text-xs font-medium" :class="statusColor[ban[layer]]">{{ status(ban[layer], ban.active) }}</span>
              </td>
              <td class="p-2">
                <div class="flex gap-2 whitespace-nowrap">
                  <button type="button" data-testid="ban-sync" class="btn btn-secondary btn-sm" :disabled="busy || !!banError" @click="sync(ban)">{{ ban.active ? t('admin.settings.loginProtection.sync') : t('admin.settings.loginProtection.syncRemoval') }}</button>
                  <button v-if="ban.active" type="button" data-testid="ban-unban" class="btn btn-secondary btn-sm" :disabled="busy || !!banError" @click="unbanTarget = ban">{{ t('admin.settings.loginProtection.unban') }}</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pagination v-if="total > 0" :page="page" :page-size="pageSize" :total="total" @update:page="changePage" @update:page-size="changePageSize" />
    </div>
    <ConfirmDialog
      :show="!!unbanTarget"
      :title="t('admin.settings.loginProtection.unban')"
      :message="t('admin.settings.loginProtection.unbanConfirm', { ip: unbanTarget?.ip ?? '' })"
      @cancel="unbanTarget = null"
      @confirm="unban"
    />
    <ConfirmDialog
      :show="!!allowlistTarget"
      :title="t('admin.settings.loginProtection.deleteAllowlist')"
      :message="t('admin.settings.loginProtection.deleteAllowlistConfirm', { network: allowlistTarget?.network ?? '' })"
      @cancel="allowlistTarget = null"
      @confirm="deleteAllowlistEntry"
    />
    <TotpStepUpDialog :controller="stepUp" />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import * as api from '@/api/admin/loginProtection'
import type { LoginIPBan, LoginProtectionSettings } from '@/api/admin/loginProtection'
import type { LoginIPAllowlistEntry } from '@/api/admin/loginProtection'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import Toggle from '@/components/common/Toggle.vue'
import IpGeoCell from '@/components/common/IpGeoCell.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = withDefaults(defineProps<{ active?: boolean }>(), { active: true })
const { t, locale } = useI18n()
const stepUp = useStepUp()
const settings = ref<LoginProtectionSettings | null>(null)
const bans = ref<LoginIPBan[]>([])
const allowlist = ref<LoginIPAllowlistEntry[]>([])
const busy = ref(false)
const loading = ref(false)
const bansLoading = ref(false)
const bansLoaded = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const unbanTarget = ref<LoginIPBan | null>(null)
const allowlistTarget = ref<LoginIPAllowlistEntry | null>(null)
const networkDraft = ref('')
const labelDraft = ref('')
const error = ref('')
const notice = ref('')
const banError = ref('')
const actionError = ref('')
const banNotice = ref('')
const allowlistError = ref('')
const allowlistNotice = ref('')
const summary = ref({ outstanding: 0, failed: 0, delayed: 0 })
const allowlistLoading = ref(false)
const allowlistLoaded = ref(false)
const allowlistBusy = ref(false)
const layers = ['firewall_status', 'nginx_status'] as const
const statusColor = {
  applied: 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-300',
  failed: 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300',
  pending: 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300',
  not_requested: 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
}
let poll: ReturnType<typeof setTimeout> | undefined
let disposed = false
let watching = false
const maxMinutes = 90 * 24 * 60
let listRequest = 0

const valid = computed(() => {
  const policy = settings.value
  if (!policy) return false
  const inRange = (value: number, max: number) => Number.isInteger(value) && value >= 1 && value <= max
  return inRange(policy.failure_threshold, 20) &&
    inRange(policy.failure_retention_minutes, maxMinutes) &&
    inRange(policy.reset_idle_minutes, maxMinutes) &&
    policy.cooldown_minutes.every((minutes, i, tiers) =>
      inRange(minutes, maxMinutes) && (i === 0 || minutes > tiers[i - 1]))
})

function status(value: LoginIPBan['firewall_status'], active: boolean) {
  switch (value) {
    case 'applied': return active ? t('admin.settings.loginProtection.applied') : t('admin.settings.loginProtection.removed')
    case 'failed': return active ? t('admin.settings.loginProtection.failed') : t('admin.settings.loginProtection.removalFailed')
    case 'not_requested': return t('admin.settings.loginProtection.notRequested')
    default: return active ? t('admin.settings.loginProtection.pending') : t('admin.settings.loginProtection.removing')
  }
}

function moveTier(index: number, offset: number) {
  const tiers = settings.value?.cooldown_minutes
  if (!tiers) return
  const [value] = tiers.splice(index, 1)
  tiers.splice(index + offset, 0, value)
}

function addTier() {
  const tiers = settings.value?.cooldown_minutes
  if (tiers) tiers.push(Math.min(maxMinutes, (tiers[tiers.length - 1] || 1) * 2))
}

async function loadSettings() {
  loading.value = true
  try {
    settings.value = await api.getSettings()
  } catch (cause) {
    error.value = extractApiErrorMessage(cause, t('admin.settings.loginProtection.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function loadBans() {
  if (disposed || !props.active || document.hidden) return
  clearTimeout(poll)
  const request = ++listRequest
  bansLoading.value = true
  try {
    const result = await api.listBans(page.value, pageSize.value)
    if (request === listRequest) {
      bans.value = result.items
      total.value = result.total
      bansLoaded.value = true
      banError.value = ''
      summary.value = result.summary
      if (result.summary.outstanding) {
        watching = true
        banNotice.value = t('admin.settings.loginProtection.tracking', { count: result.summary.outstanding })
        const slow = result.summary.delayed || result.summary.failed
        poll = setTimeout(loadBans, slow ? 10000 : 2000)
      } else if (watching) {
        watching = false
        banNotice.value = t('admin.settings.loginProtection.completed')
      }
    }
  } catch (cause) {
    if (request === listRequest) {
      banError.value = extractApiErrorMessage(cause, t('admin.settings.loginProtection.loadFailed'))
      banNotice.value = ''
      if (watching) poll = setTimeout(loadBans, 10000)
    }
  } finally {
    if (request === listRequest) bansLoading.value = false
  }
}

async function loadAllowlist() {
  allowlistLoading.value = true
  try {
    allowlist.value = await api.listAllowlist()
    allowlistLoaded.value = true
    allowlistError.value = ''
  } catch (cause) {
    allowlistError.value = extractApiErrorMessage(cause, t('admin.settings.loginProtection.loadFailed'))
  } finally {
    allowlistLoading.value = false
  }
}

async function reload() {
  error.value = ''
  actionError.value = ''
  await Promise.all([settings.value ? Promise.resolve() : loadSettings(), loadBans(), loadAllowlist()])
}

async function changePage(value: number) {
  page.value = value
  await loadBans()
}

async function changePageSize(value: number) {
  pageSize.value = value
  await changePage(1)
}

async function submitBan(action: () => Promise<boolean | number>) {
  if (busy.value) return
  busy.value = true
  clearTimeout(poll)
  listRequest++
  bansLoading.value = false
  banNotice.value = ''
  actionError.value = ''
  watching = false
  try {
    watching = Boolean(await stepUp.run(action))
    if (watching) page.value = 1
    else banNotice.value = t('admin.settings.loginProtection.unchanged')
  } catch (cause) {
    if (!isStepUpCancelled(cause)) actionError.value = extractApiErrorMessage(cause, t('admin.settings.loginProtection.saveFailed'))
  } finally {
    await loadBans()
    busy.value = false
  }
}

async function save() {
  const policy = settings.value
  if (!policy || !valid.value || busy.value) return
  busy.value = true
  error.value = ''
  notice.value = ''
  try {
    settings.value = await stepUp.run(() => api.saveSettings(policy))
    notice.value = t('admin.settings.loginProtection.saved')
  } catch (cause) {
    if (!isStepUpCancelled(cause)) error.value = extractApiErrorMessage(cause, t('admin.settings.loginProtection.saveFailed'))
  } finally {
    busy.value = false
  }
}

function sync(ban: LoginIPBan) {
  return submitBan(() => api.syncIP(ban.ip, ban.revision))
}

function unban() {
  const target = unbanTarget.value
  unbanTarget.value = null
  if (!target) return
  return submitBan(() => api.unban(target.ip, target.revision))
}

function retry() {
  return submitBan(api.retryOutstanding)
}

async function addAllowlist() {
  if (!networkDraft.value || allowlistBusy.value) return
  allowlistBusy.value = true
  allowlistError.value = ''
  allowlistNotice.value = ''
  try {
    await stepUp.run(() => api.addAllowlist(networkDraft.value, labelDraft.value))
    networkDraft.value = ''
    labelDraft.value = ''
    allowlistNotice.value = t('admin.settings.loginProtection.allowlistAdded')
    await loadAllowlist()
    await loadBans()
  } catch (cause) {
    if (!isStepUpCancelled(cause)) allowlistError.value = extractApiErrorMessage(cause, t('admin.settings.loginProtection.saveFailed'))
  } finally {
    allowlistBusy.value = false
  }
}

async function deleteAllowlistEntry() {
  const target = allowlistTarget.value
  allowlistTarget.value = null
  if (!target || allowlistBusy.value) return
  allowlistBusy.value = true
  allowlistError.value = ''
  allowlistNotice.value = ''
  try {
    await stepUp.run(() => api.deleteAllowlist(target.id))
    allowlistNotice.value = t('admin.settings.loginProtection.allowlistDeleted')
    await loadAllowlist()
  } catch (cause) {
    if (!isStepUpCancelled(cause)) allowlistError.value = extractApiErrorMessage(cause, t('admin.settings.loginProtection.saveFailed'))
  } finally {
    allowlistBusy.value = false
  }
}

let initialized = false
function handleVisibility() {
  if (!props.active || document.hidden) {
    listRequest++
    bansLoading.value = false
    clearTimeout(poll)
  } else if (!initialized) {
    initialized = true
    void reload()
  } else if (!busy.value && !allowlistBusy.value) {
    // Resume the live ban status without replacing the editable policy.
    void loadBans()
  }
}
watch(() => props.active, handleVisibility)
onMounted(() => {
  document.addEventListener('visibilitychange', handleVisibility)
  handleVisibility()
})
onUnmounted(() => {
  disposed = true
  listRequest++
  clearTimeout(poll)
  document.removeEventListener('visibilitychange', handleVisibility)
})
</script>
