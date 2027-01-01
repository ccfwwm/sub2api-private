import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import StripePopupView from '../StripePopupView.vue'
import PaymentQRCodeView from '../PaymentQRCodeView.vue'

const { toCanvas, confirmWechatPayPayment, pollOrderStatus } = vi.hoisted(() => ({
  toCanvas: vi.fn(), confirmWechatPayPayment: vi.fn(), pollOrderStatus: vi.fn()
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ query: { order_id: '5', method: 'wechat_pay', qr: 'fixture' } }),
  useRouter: () => ({ push: vi.fn() })
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/stores', () => ({ useAppStore: () => ({}) }))
vi.mock('@/stores/payment', () => ({ usePaymentStore: () => ({ pollOrderStatus }) }))
vi.mock('@/api/client', () => ({ buildApiUrl: (path: string) => path }))
vi.mock('@/api/payment', () => ({ paymentAPI: {} }))
vi.mock('qrcode', () => ({ default: { toCanvas } }))
vi.mock('@stripe/stripe-js/pure', () => ({ loadStripe: async () => ({ confirmWechatPayPayment }) }))

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

it('draws the QR once and keeps checking status until the view closes', async () => {
  const wrapper = mount(PaymentQRCodeView)
  await flushPromises()
  expect(toCanvas).toHaveBeenCalledOnce()
  await vi.advanceTimersByTimeAsync(6000)
  expect(pollOrderStatus).toHaveBeenCalledTimes(2)
  wrapper.unmount()
  expect(vi.getTimerCount()).toBe(0)
})

it('cancels only the read-only popup status check on unmount', async () => {
  confirmWechatPayPayment.mockResolvedValue({ paymentIntent: { status: 'processing' } })
  const read = vi.fn().mockReturnValue(new Promise(() => {}))
  vi.stubGlobal('fetch', read)
  const wrapper = mount(StripePopupView)
  window.dispatchEvent(new MessageEvent('message', {
    origin: window.location.origin,
    data: { type: 'STRIPE_POPUP_INIT', clientSecret: 'fixture', publishableKey: 'fixture' }
  }))
  await vi.waitFor(() => expect(confirmWechatPayPayment).toHaveBeenCalledOnce())
  await vi.advanceTimersByTimeAsync(9000)
  expect(read).toHaveBeenCalledOnce()
  wrapper.unmount()
  expect(read.mock.calls[0][1].signal.aborted).toBe(true)
  expect(vi.getTimerCount()).toBe(0)
})
