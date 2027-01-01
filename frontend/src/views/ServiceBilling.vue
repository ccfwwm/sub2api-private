<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { apiClient } from '@/api/client'

const { t } = useI18n()
const admin = useRoute().meta.requiresAdmin === true
const base = admin ? '/admin/service-billing' : '/service-billing'
type Row = Record<string, string | number | boolean>
interface Account {
  balance: number
  frozen: number
  outstanding: number
  today: number
  authorizations: Row[]
}
interface Detail {
  order_id: string
  items: Row[]
  prices: Row[]
}
const products = ref<Row[]>([]),
  orders = ref<Row[]>([]),
  services = ref<Row[]>([])
const account = ref<Account>(),
  summary = ref<Record<string, number>>({})
const order = ref<Detail>(),
  txs = ref<Row[]>([])
const offset = ref(0),
  page = ref(0),
  debt = ref(false),
  busy = ref(false),
  error = ref(''),
  saved = ref('')
const service = reactive({ id: '', enabled: false, can_adjust: false, key_hash: '' })
const empty = () => ({
  id: '',
  service_id: 'zerowall',
  pilot_user: '',
  mode: 'cost_plus',
  meter: 'compute_time',
  unit: 'second',
  divisor: '3600',
  multiplier: '1.5',
  exchange_rate: '1',
  minimum: '0',
  unit_price: '0',
  accepting: false,
  live: false,
  settlement_enabled: true,
})
const form = ref(empty())
const amount = ref(''),
  reason = ref(''),
  reference = ref('')
const auth = ref<Row[]>([])
const metrics = computed(() =>
  admin
    ? [
        [t('serviceBilling.collected'), summary.value.revenue],
        [t('serviceBilling.held'), summary.value.held],
        [t('serviceBilling.outstanding'), summary.value.outstanding],
        [t('serviceBilling.unsettled'), summary.value.unsettled],
        [t('serviceBilling.projected_charges'), summary.value.remaining],
        [t('serviceBilling.conflicts'), summary.value.conflicts],
        [t('serviceBilling.discrepancies'), summary.value.mismatches],
        [t('serviceBilling.stale_orders'), summary.value.stale],
      ]
    : [
        [t('serviceBilling.available'), account.value?.balance],
        [t('serviceBilling.held'), account.value?.frozen],
        [t('serviceBilling.outstanding'), account.value?.outstanding],
        [t('serviceBilling.today'), account.value?.today],
      ],
)
const lifetime = new AbortController()
onBeforeUnmount(() => lifetime.abort())
const readOptions = { signal: lifetime.signal }

function readOrders() {
  return apiClient.get<Row[]>(base + '/orders', {
    ...readOptions, params: { offset: offset.value, debt: debt.value }
  })
}
async function loadOrders() {
  orders.value = (await readOrders()).data
}
async function load() {
  const catalog = apiClient.get<Row[]>(base + '/products', readOptions)
  const history = readOrders()
  // Publish a consistent snapshot so a failed refresh can't mix new products
  // with old authorizations or let a delayed read overwrite a subsequent save.
  if (admin) {
    const [items, rows, list, overview] = await Promise.all([
      catalog, history, apiClient.get<Row[]>(base + '/services', readOptions),
      apiClient.get<Record<string, number>>(base + '/overview', readOptions)
    ])
    products.value = items.data
    orders.value = rows.data
    services.value = list.data
    summary.value = overview.data
  } else {
    const [items, rows, { data }] = await Promise.all([
      catalog, history, apiClient.get<Account>(base + '/account', readOptions)
    ])
    products.value = items.data
    orders.value = rows.data
    account.value = data
    const all = new Set([...products.value.map((p) => p.id), ...data.authorizations.map((a) => a.product)])
    auth.value = [...all].map((product) => ({
      product,
      enabled: false,
      daily_alert: 200,
      order_alert: 50,
      warn_limit: true,
      warn_low: true,
      show_summary: true,
      ...data.authorizations.find((a) => a.product === product),
    }))
  }
}
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  saved.value = ''
  try {
    await fn()
  } catch {
    error.value = t('serviceBilling.check_permissions_and_input_then_refresh')
  } finally {
    busy.value = false
  }
}
function save(path: string, body: Row) {
  void run(async () => {
    await apiClient.put(base + path, body)
    await load()
    saved.value = t('serviceBilling.settings_updated')
  })
}
function edit(p: Row) {
  const f = empty()
  form.value = Object.fromEntries(
    Object.entries(f).map(([k, v]) => [k, typeof v === 'boolean' ? Boolean(p[k]) : String(p[k] ?? v)]),
  ) as ReturnType<typeof empty>
}
function details(id: string, n = 0) {
  void run(async () => {
    order.value = (await apiClient.get<Detail>(base + '/orders/' + id, { params: { offset: n } })).data
    txs.value = (await apiClient.get<Row[]>(base + '/transactions', { params: { order_id: id, offset: n } })).data
    page.value = n
    amount.value = ''
    reason.value = ''
    reference.value = crypto.randomUUID()
  })
}
function adjust() {
  const id = order.value?.order_id
  if (!id || !confirm(t('serviceBilling.reverse_this_amount'))) return
  void run(async () => {
    await apiClient.post(base + '/orders/' + id + '/adjustments', {
      amount: amount.value,
      reason: reason.value,
      request_id: reference.value,
    })
    order.value = undefined
    await load()
    saved.value = t('serviceBilling.adjustment_applied')
  })
}
function turn(n: number) {
  offset.value = n
  order.value = undefined
  void run(loadOrders)
}
onMounted(() => run(load))
</script>
<template>
  <AppLayout>
    <main class="space-y-5">
      <div class="flex justify-between">
        <h1 class="text-xl font-semibold">
          {{ admin ? t('serviceBilling.service_billing') : t('serviceBilling.service_usage') }}
        </h1>
        <button :disabled="busy" class="btn btn-secondary" @click="run(load)">
          {{ t('serviceBilling.refresh') }}
        </button>
      </div>
      <p v-if="error" role="alert" class="text-red-600">{{ error }}</p>
      <p v-if="saved" role="status" class="text-emerald-600">{{ saved }}</p>
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <section v-for="[label, value] in metrics" :key="String(label)" class="card p-4">
          <div class="text-sm text-gray-500">{{ label }}</div>
          <strong class="text-xl tabular-nums">{{ value ?? '—' }}</strong>
        </section>
      </div>
      <template v-if="admin">
        <details class="card p-4">
          <summary>{{ t('serviceBilling.service_registration') }}</summary>
          <button
            v-for="s in services"
            :key="String(s.id)"
            class="btn btn-secondary mr-2"
            @click="
              Object.assign(service, { id: s.id, enabled: s.enabled, can_adjust: s.can_adjust, key_hash: '' })
            "
          >
            {{ s.id }} · {{ s.enabled ? 'ON' : 'OFF' }}
          </button>
          <form @submit.prevent="save('/services/' + service.id, service)">
            <label>ID<input v-model="service.id" required pattern="[A-Za-z0-9_.:-]+" /></label>
            <label
              >{{ t('serviceBilling.key_sha_256_digest_blank_keeps_current')
              }}<input v-model="service.key_hash" pattern="[a-fA-F0-9]{64}"
            /></label>
            <label
              ><input v-model="service.can_adjust" type="checkbox" />{{ t('serviceBilling.can_adjust') }}</label
            >
            <label><input v-model="service.enabled" type="checkbox" />{{ t('serviceBilling.enable') }}</label
            ><button class="btn btn-primary" :disabled="busy">{{ t('serviceBilling.save') }}</button>
          </form>
        </details>
        <details open class="card p-4">
          <summary>{{ t('serviceBilling.products_and_pricing') }}</summary>
          <button v-for="p in products" :key="String(p.id)" class="btn btn-secondary mr-2" @click="edit(p)">
            {{ p.id }} · ×{{ p.multiplier }} ·
            {{ p.live ? t('serviceBilling.live') : t('serviceBilling.simulation') }}
          </button>
          <button class="btn btn-secondary" @click="form = empty()">+ {{ t('serviceBilling.add') }}</button>
          <form @submit.prevent="save('/products/' + form.id, form)">
            <label
              v-for="(label, k) in {
                id: t('serviceBilling.product'),
                service_id: t('serviceBilling.service'),
                meter: t('serviceBilling.meter'),
                unit: t('serviceBilling.unit'),
                divisor: t('serviceBilling.divisor'),
                unit_price: t('serviceBilling.base_price'),
                multiplier: t('serviceBilling.multiplier'),
                exchange_rate: t('serviceBilling.conversion'),
                minimum: t('serviceBilling.minimum'),
              }"
              :key="k"
              >{{ label }}<input v-model="form[k]" required
            /></label>
            <label
              >{{ t('serviceBilling.mode')
              }}<select v-model="form.mode">
                <option v-for="m in ['cost_plus', 'duration', 'count', 'quantity', 'fixed']" :key="m">
                  {{ m }}
                </option>
              </select></label
            >
            <label
              >{{ t('serviceBilling.pilot_user')
              }}<input v-model="form.pilot_user" pattern="[1-9][0-9]*" inputmode="numeric"
            /></label>
            <label
              ><input type="checkbox" v-model="form.accepting" />{{ t('serviceBilling.accept_orders') }}</label
            >
            <label
              ><input type="checkbox" v-model="form.live" />{{
                t('serviceBilling.live_billing_on_new_orders')
              }}</label
            >
            <label
              ><input type="checkbox" v-model="form.settlement_enabled" />{{
                t('serviceBilling.allow_settlements')
              }}</label
            >
            <button class="btn btn-primary" :disabled="busy">{{ t('serviceBilling.save_price_version') }}</button>
          </form>
        </details>
      </template>
      <section v-else class="card p-4">
        <h2>{{ t('serviceBilling.automatic_payments') }}</h2>
        <p>
          {{
            t(
              'serviceBilling.alerts_do_not_interrupt_accepted_tasks_recharge_credits_repay_outstanding_charges_first',
            )
          }}
        </p>
        <form
          v-for="a in auth"
          :key="String(a.product)"
          @submit.prevent="
            save('/authorizations/' + a.product, {
              ...a,
              order_alert: String(a.order_alert),
              daily_alert: String(a.daily_alert),
            })
          "
        >
          <label><input type="checkbox" v-model="a.enabled" />{{ a.product }}</label>
          <label>{{ t('serviceBilling.order_alert') }}<input v-model="a.order_alert" required /></label
          ><label>{{ t('serviceBilling.daily_alert') }}<input v-model="a.daily_alert" required /></label>
          <label><input type="checkbox" v-model="a.warn_limit" />{{ t('serviceBilling.cost_alerts') }}</label>
          <label><input type="checkbox" v-model="a.warn_low" />{{ t('serviceBilling.balance_alerts') }}</label>
          <label><input type="checkbox" v-model="a.show_summary" />{{ t('serviceBilling.summary') }}</label>
          <button :disabled="busy" class="btn btn-primary">{{ t('serviceBilling.save_authorization') }}</button>
        </form>
        <p v-if="!auth.length">{{ t('serviceBilling.no_services_available') }}</p>
      </section>
      <section class="card overflow-auto p-4">
        <h2>{{ t('serviceBilling.orders') }}</h2>
        <label
          ><input type="checkbox" v-model="debt" @change="turn(0)" />{{
            t('serviceBilling.outstanding_only')
          }}</label
        >
        <table>
          <thead>
            <tr>
              <th
                v-for="s in [
                  t('serviceBilling.order'),
                  t('serviceBilling.product'),
                  t('serviceBilling.state'),
                  t('serviceBilling.amount'),
                  t('serviceBilling.paid'),
                  t('serviceBilling.held'),
                  t('serviceBilling.due'),
                ]"
                :key="s"
              >
                {{ s }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="o in orders" :key="String(o.id)">
              <td>
                <button class="text-primary-600" :title="String(o.id)" @click="details(String(o.id))">
                  {{ String(o.id).slice(0, 12) }}…</button
                ><br />{{ new Date(String(o.created_at)).toLocaleString() }}
              </td>
              <td>{{ o.product }} {{ o.live ? '' : t('serviceBilling.simulation') }}</td>
              <td>{{ o.state }}</td>
              <td>{{ o.amount }}</td>
              <td>{{ o.paid }}</td>
              <td>{{ o.held }}</td>
              <td>{{ o.outstanding }}</td>
            </tr>
          </tbody>
        </table>
        <button class="btn btn-secondary" :disabled="!offset" @click="turn(offset - 50)">←</button
        ><button class="btn btn-secondary" :disabled="orders.length !== 50" @click="turn(offset + 50)">→</button>
      </section>
      <section v-if="order" class="card overflow-auto p-4">
        <h2>{{ t('serviceBilling.usage') }} · {{ order.order_id }}</h2>
        <table v-for="(rows, k) in { items: order.items, transactions: txs, prices: order.prices }" :key="k">
          <caption>
            {{
              k
            }}
          </caption>
          <thead>
            <tr>
              <th v-for="key in Object.keys(rows[0] ?? {})" :key="key">{{ key }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(r, i) in rows" :key="i">
              <td v-for="(v, key) in r" :key="key">{{ v }}</td>
            </tr>
          </tbody>
        </table>
        <button :disabled="!page" class="btn btn-secondary" @click="details(order.order_id, page - 100)">←</button
        ><button
          :disabled="order.items.length < 100 && txs.length < 100"
          class="btn btn-secondary"
          @click="details(order.order_id, page + 100)"
        >
          →
        </button>
        <form v-if="admin" @submit.prevent="adjust">
          <label>{{ t('serviceBilling.adjustment') }}<input v-model="amount" required /></label
          ><label>{{ t('serviceBilling.reason') }}<input v-model="reason" required /></label
          ><button class="btn btn-secondary" :disabled="busy">{{ t('serviceBilling.reverse_and_refund') }}</button>
        </form>
      </section>
    </main>
  </AppLayout>
</template>
<style scoped>
summary,
h2 {
  font-weight: 600;
  margin-bottom: 0.85rem;
  cursor: pointer;
}
form {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  gap: 1rem;
  margin: 1rem 0;
}
label,
p,
table {
  font-size: 0.875rem;
}
input:not([type='checkbox']),
select {
  display: block;
  width: 12rem;
  padding: 0.5rem;
  border: 1px solid #94a3b885;
  border-radius: 0.5rem;
  background: transparent;
}
input[type='checkbox'] {
  margin-right: 0.45rem;
}
table {
  width: 100%;
  text-align: left;
  font-variant-numeric: tabular-nums;
  margin: 1rem 0;
}
th,
td {
  padding: 0.65rem;
  border-bottom: 1px solid #94a3b836;
  max-width: 22rem;
  overflow-wrap: anywhere;
}
caption {
  text-align: left;
  font-weight: 600;
}
</style>
