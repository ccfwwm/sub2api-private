import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { useBatchImageAccess } from '../useBatchImageAccess'

const getBatchImageAccess = vi.hoisted(() => vi.fn())
vi.mock('@/api/keys', () => ({ keysAPI: { getBatchImageAccess } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))

let auth: { isAuthenticated: boolean; user: { id: number } }
beforeEach(() => {
  setActivePinia(createPinia())
  auth = reactive({ isAuthenticated: true, user: { id: 1 } })
  getBatchImageAccess.mockReset()
})
afterEach(() => { vi.useRealTimers() })

describe('batch image access lookup', () => {
  it('retries a failed lookup when another consumer requests access', async () => {
    getBatchImageAccess.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(true)
    const access = useBatchImageAccess()
    expect(await access.refreshBatchImageAccess()).toBe(false)
    expect(access.batchImageAccessLoaded.value).toBe(false)
    expect(await useBatchImageAccess().refreshBatchImageAccess()).toBe(true)
    expect(getBatchImageAccess).toHaveBeenCalledTimes(2)
    expect(access.canUseBatchImage.value).toBe(true)
  })

  it.each([false, true])('deduplicates requests and caches %s for one minute', async allowed => {
    vi.useFakeTimers()
    getBatchImageAccess.mockResolvedValue(allowed)
    const first = useBatchImageAccess()
    const second = useBatchImageAccess()
    await Promise.all([first.refreshBatchImageAccess(), second.refreshBatchImageAccess()])
    expect(first.batchImageAccessLoaded.value).toBe(true)
    auth.user = { id: 1 }
    expect(await second.refreshBatchImageAccess()).toBe(allowed)
    expect(getBatchImageAccess).toHaveBeenCalledTimes(1)
    vi.advanceTimersByTime(60_001)
    await first.refreshBatchImageAccess()
    expect(getBatchImageAccess).toHaveBeenCalledTimes(2)
  })

  it('drops cached permissions and ignores late responses across logout and account changes', async () => {
    let finish!: (value: boolean) => void
    getBatchImageAccess.mockResolvedValueOnce(true)
      .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
      .mockResolvedValueOnce(false)
    const access = useBatchImageAccess()
    await access.refreshBatchImageAccess()
    expect(access.canUseBatchImage.value).toBe(true)
    auth.user = { id: 2 }
    expect(access.canUseBatchImage.value).toBe(false)
    const request = access.refreshBatchImageAccess()
    auth.isAuthenticated = false
    expect(getBatchImageAccess.mock.calls[1][0].aborted).toBe(true)
    expect(await access.refreshBatchImageAccess()).toBe(false)
    auth.isAuthenticated = true
    await access.refreshBatchImageAccess()
    finish(true)
    await request
    expect(getBatchImageAccess).toHaveBeenCalledTimes(3)
    expect(access.canUseBatchImage.value).toBe(false)
    expect(access.batchImageAccessLoaded.value).toBe(true)
  })

  it('does not let a stale request override a forced refresh after a key change', async () => {
    let finish!: (value: boolean) => void
    getBatchImageAccess.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
      .mockResolvedValueOnce(true)
    const access = useBatchImageAccess()
    const first = access.refreshBatchImageAccess()
    await access.refreshBatchImageAccess(true)
    expect(getBatchImageAccess.mock.calls[0][0].aborted).toBe(true)
    finish(false)
    await first
    expect(access.canUseBatchImage.value).toBe(true)
  })
})
