import { afterEach, describe, expect, it, vi } from 'vitest'
import { clearNavigationProblem, navigationProblem, reportNavigationProblem } from '../recovery'
import { firstLoad } from '../firstLoad'

const version = vi.hoisted(() => vi.fn())
vi.mock('@/api/auth', () => ({ getPublicSettings: version }))
const missing = new Error('Failed to fetch dynamically imported module')

afterEach(() => {
  vi.clearAllMocks()
  clearNavigationProblem()
})

describe('foreground navigation failures', () => {
  it.each(['1.4.0', '1.6.0'])('allows a safe refresh for a switch to %s', async current => {
    version.mockResolvedValue({ version: current })
    await reportNavigationProblem(missing, '/keys', '1.5.0')
    expect(navigationProblem.value).toEqual({ to: '/keys', versionChanged: true })
  })

  it('does not announce a version switch on network failure or the same version', async () => {
    version.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ version: '1.5.0' })
    for (const to of ['/keys', '/usage']) {
      await reportNavigationProblem(missing, to, '1.5.0')
      expect(navigationProblem.value).toEqual({ to, versionChanged: false })
    }
  })

  it('does not reopen a dismissed notice when a late response arrives', async () => {
    version.mockResolvedValue({ version: '1.5.1' })
    const failure = reportNavigationProblem(missing, '/keys', '1.5.0')
    clearNavigationProblem()
    await failure
    expect(navigationProblem.value).toBeNull()
  })
})

describe('initial route data', () => {
  it('hands the exact request to the consumer once and propagates cancellation', async () => {
    const flight = firstLoad<string>()
    const load = vi.fn(async (_signal: AbortSignal) => 'page')
    flight.start('20', load)
    const view = new AbortController()
    const pending = flight.take('20', view.signal)
    expect(flight.take('20', view.signal)).toBeUndefined()
    view.abort()
    expect(load.mock.calls[0][0].aborted).toBe(true)
    await expect(pending).resolves.toBe('page')
    expect(load).toHaveBeenCalledOnce()
  })

  it('discards completed or pending results on session change and filter mismatch', async () => {
    const flight = firstLoad<string>()
    const load = vi.fn(async (_signal: AbortSignal) => 'stale')
    const view = new AbortController()
    flight.start('100', load)
    await Promise.resolve()
    flight.clear()
    expect(flight.take('100', view.signal)).toBeUndefined()
    flight.start('100', load)
    expect(flight.take('20', view.signal)).toBeUndefined()
    expect(load.mock.calls.every(([signal]) => signal.aborted)).toBe(true)
  })
})
