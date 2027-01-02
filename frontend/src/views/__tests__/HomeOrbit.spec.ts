import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import HomeOrbit from '../HomeOrbit.vue'

const { setRunning, turn, dispose, createGlobe } = vi.hoisted(() => ({
  setRunning: vi.fn(),
  turn: vi.fn(),
  dispose: vi.fn(),
  createGlobe: vi.fn(),
}))

vi.mock('../home-orbit-renderer', () => ({ createGlobe }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

class VisibleObserver {
  static instance: VisibleObserver
  callback: IntersectionObserverCallback

  constructor(callback: IntersectionObserverCallback) {
    this.callback = callback
    VisibleObserver.instance = this
  }

  observe() {}
  disconnect() {}
  unobserve() {}
  takeRecords() { return [] }

  reveal(target: Element, ratio = 1) {
    this.callback([{
      target,
      isIntersecting: ratio > 0,
      intersectionRatio: ratio,
      boundingClientRect: target.getBoundingClientRect(),
      intersectionRect: target.getBoundingClientRect(),
      rootBounds: null,
      time: 0,
    }], this as unknown as IntersectionObserver)
  }
}

function mountOrbit(compact = false) {
  return mount(HomeOrbit, {
    props: { showModelPlazaEntry: true, compact },
    global: { stubs: { RouterLink: true } },
  })
}

async function loadGlobe(wrapper: ReturnType<typeof mountOrbit>) {
  VisibleObserver.instance.reveal(wrapper.get('.hero-map').element)
  await vi.advanceTimersByTimeAsync(180)
  await flushPromises()
  await flushPromises()
}

describe('HomeOrbit globe interaction', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['requestAnimationFrame', 'cancelAnimationFrame', 'setTimeout', 'clearTimeout'] })
    vi.stubGlobal('requestIdleCallback', undefined)
    setRunning.mockReset()
    turn.mockReset()
    dispose.mockReset()
    createGlobe.mockReset().mockImplementation(async (
      _canvas: HTMLCanvasElement,
      _stage: HTMLElement,
      onAvailability: (available: boolean) => void,
    ) => {
      onAvailability(true)
      return { setRunning, turn, dispose }
    })
    vi.spyOn(window, 'matchMedia').mockImplementation((query) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
    vi.stubGlobal('IntersectionObserver', VisibleObserver)
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('rotates from pointer drag and keyboard input, then resumes auto-spin', async () => {
    const wrapper = mountOrbit()
    await loadGlobe(wrapper)

    expect(wrapper.get('.earth').attributes('role')).toBe('group')
    expect(wrapper.get('.earth').attributes('aria-label')).toBe('home.orbit.globeKeyboard')
    expect(setRunning).toHaveBeenLastCalledWith(true)

    Object.defineProperties(wrapper.get('.earth').element, {
      clientWidth: { value: 300 },
      setPointerCapture: { value: vi.fn() },
    })
    await wrapper.get('.satellite').trigger('pointerover')
    await wrapper.get('.satellite').trigger('focus')
    expect(setRunning).toHaveBeenLastCalledWith(true)

    await wrapper.get('.earth').trigger('pointerdown', {
      isPrimary: true,
      button: 0,
      pointerId: 12,
      clientX: 150,
      clientY: 140,
    })
    expect(wrapper.get('.earth').attributes('data-dragging')).toBe('')

    await wrapper.get('.earth').trigger('pointermove', {
      pointerId: 12,
      clientX: 215,
      clientY: 155,
    })
    expect(turn).toHaveBeenLastCalledWith(
      expect.closeTo(65 * 3 / wrapper.get('.earth').element.clientWidth),
      expect.closeTo(15 * 3 / wrapper.get('.earth').element.clientWidth),
    )

    await wrapper.get('.earth').trigger('pointerup', { pointerId: 12 })
    expect(wrapper.get('.earth').attributes('data-dragging')).toBeUndefined()
    expect(setRunning).toHaveBeenLastCalledWith(true)

    await wrapper.get('.earth').trigger('pointerdown', {
      isPrimary: true,
      button: 0,
      pointerId: 13,
      clientX: 150,
      clientY: 140,
    })
    await wrapper.get('.earth').trigger('pointercancel', { pointerId: 13 })
    expect(wrapper.get('.earth').attributes('data-dragging')).toBeUndefined()
    expect(setRunning).toHaveBeenLastCalledWith(true)

    await wrapper.get('.earth').trigger('keydown', { key: 'ArrowLeft' })
    expect(turn).toHaveBeenLastCalledWith(-.16, 0)

    await wrapper.get('.earth').trigger('keydown', { key: ' ' })
    expect(setRunning).toHaveBeenLastCalledWith(false)
    await wrapper.get('.earth').trigger('keydown', { key: ' ' })
    expect(setRunning).toHaveBeenLastCalledWith(true)

    wrapper.unmount()
    expect(dispose).toHaveBeenCalledOnce()
  })

  it.each(['reduced-motion', 'saveData', '2g'])('uses the static Earth without playback controls under %s', async (policy) => {
    if (policy === 'reduced-motion') {
      vi.mocked(window.matchMedia).mockReturnValue({ matches: true } as MediaQueryList)
    } else {
      vi.stubGlobal('navigator', { onLine: true, connection: { saveData: policy === 'saveData', effectiveType: policy } })
    }
    const wrapper = mountOrbit()
    await loadGlobe(wrapper)
    expect(createGlobe).not.toHaveBeenCalled()
    expect(wrapper.get('.earth-poster').attributes('fetchpriority')).toBe('low')
    expect(wrapper.find('button, [role="button"]').exists()).toBe(false)
    expect(wrapper.get('.hero-map').attributes('data-preparing')).toBeUndefined()
    wrapper.unmount()
  })

  it('defers on 3G until visible, suspends off screen and reuses the renderer on return', async () => {
    vi.stubGlobal('navigator', { onLine: true, connection: { effectiveType: '3g' } })
    const wrapper = mountOrbit(true)
    expect(wrapper.findAll('.satellite')).toHaveLength(9)
    expect(wrapper.find('router-link-stub').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(800)
    expect(createGlobe).not.toHaveBeenCalled()
    await loadGlobe(wrapper)
    const target = wrapper.get('.hero-map').element
    expect(setRunning).toHaveBeenLastCalledWith(true)
    VisibleObserver.instance.reveal(target, 0)
    expect(setRunning).toHaveBeenLastCalledWith(false)
    VisibleObserver.instance.reveal(target)
    expect(setRunning).toHaveBeenLastCalledWith(true)
    expect(createGlobe).toHaveBeenCalledOnce()
    wrapper.unmount()
  })

  it.each([false, true])('keeps the Earth visible without playback buttons before and after loading (compact=%s)', async (compact) => {
    const wrapper = mountOrbit(compact)
    const controls = 'button, [role="button"], .orbit-controls'
    expect(wrapper.find(controls).exists()).toBe(false)
    const map = wrapper.get('.hero-map')
    expect(wrapper.get('.earth .orbit-seed').exists()).toBe(true)
    VisibleObserver.instance.reveal(map.element)
    expect(map.attributes('data-preparing')).toBe('')
    await wrapper.get('.earth-poster').trigger('error')
    expect(wrapper.get('.earth-poster').classes()).not.toContain('loaded')
    expect(wrapper.find(controls).exists()).toBe(false)
    await loadGlobe(wrapper)
    expect(wrapper.find(controls).exists()).toBe(false)
    expect(map.attributes('data-preparing')).toBeUndefined()
    expect(map.attributes('data-running')).toBe('')
    wrapper.unmount()
  })

  it('keeps dashboard provider icons on 3G without model links or WebGL', async () => {
    vi.stubGlobal('navigator', { onLine: true, connection: { effectiveType: '3g' } })
    const wrapper = mount(HomeOrbit, { props: { compact: true, dashboard: true } })
    await vi.advanceTimersByTimeAsync(1200)
    expect(wrapper.findAll('.satellite')).toHaveLength(9)
    expect(wrapper.findAll('.satellite:not(.satellite-extra)').map(node => node.attributes('title')))
      .toEqual(['OpenAI', 'Claude', 'DeepSeek', 'Gemini'])
    expect(wrapper.find('a').exists()).toBe(false)
    expect(wrapper.find('.earth-poster').exists()).toBe(false)
    expect(wrapper.find('.earth .orbit-seed').exists()).toBe(true)
    expect(createGlobe).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('suspends the loading animation offline and resumes when connected', async () => {
    const network = { onLine: true }
    vi.stubGlobal('navigator', network)
    const wrapper = mountOrbit()
    const map = wrapper.get('.hero-map')
    VisibleObserver.instance.reveal(map.element)
    network.onLine = false
    window.dispatchEvent(new Event('offline'))
    await vi.advanceTimersByTimeAsync(500)
    expect(createGlobe).not.toHaveBeenCalled()
    expect(map.attributes('data-preparing')).toBeUndefined()
    network.onLine = true
    window.dispatchEvent(new Event('online'))
    expect(map.attributes('data-preparing')).toBe('')
    await vi.advanceTimersByTimeAsync(500)
    await flushPromises()
    expect(map.attributes('data-ready')).toBe('')
    wrapper.unmount()
  })

  it('cancels deferred work when switching routes before the first paint', async () => {
    const wrapper = mountOrbit()
    VisibleObserver.instance.reveal(wrapper.get('.hero-map').element)
    wrapper.unmount()
    await vi.advanceTimersByTimeAsync(1000)
    expect(createGlobe).not.toHaveBeenCalled()
  })

  it('keeps a static earth without broken controls when the renderer cannot load', async () => {
    createGlobe.mockRejectedValueOnce(new Error('no WebGL'))
    const wrapper = mountOrbit()
    await loadGlobe(wrapper)
    expect(wrapper.find('.earth-poster').exists()).toBe(true)
    expect(wrapper.get('.hero-map').attributes('data-preparing')).toBeUndefined()
    expect(wrapper.get('.earth').attributes('tabindex')).toBeUndefined()
    expect(wrapper.find('button').exists()).toBe(false)
    expect(setRunning).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
