import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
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

  reveal(target: Element) {
    this.callback([{
      target,
      isIntersecting: true,
      intersectionRatio: 1,
      boundingClientRect: target.getBoundingClientRect(),
      intersectionRect: target.getBoundingClientRect(),
      rootBounds: null,
      time: 0,
    }], this as unknown as IntersectionObserver)
  }
}

function mountOrbit() {
  return mount(HomeOrbit, {
    props: { showModelPlazaEntry: false },
    global: { stubs: { RouterLink: true } },
  })
}

async function loadGlobe(wrapper: ReturnType<typeof mountOrbit>) {
  VisibleObserver.instance.reveal(wrapper.get('.hero-map').element)
  await new Promise(resolve => window.setTimeout(resolve, 120))
  await flushPromises()
  await flushPromises()
}

describe('HomeOrbit globe interaction', () => {
  beforeEach(() => {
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
      matches: query.includes('max-width: 660px') ? false : false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
    window.IntersectionObserver = VisibleObserver as unknown as typeof IntersectionObserver
    Object.defineProperty(HTMLElement.prototype, 'setPointerCapture', {
      configurable: true,
      value: vi.fn(),
    })
  })

  it('rotates from pointer drag and keyboard input, then resumes auto-spin', async () => {
    const wrapper = mountOrbit()
    await loadGlobe(wrapper)

    expect(wrapper.get('.earth').attributes('role')).toBe('group')
    expect(wrapper.get('.earth').attributes('aria-label')).toBe('home.orbit.globeKeyboard')
    expect(setRunning).toHaveBeenLastCalledWith(true)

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

    await wrapper.get('.orbit-controls button').trigger('click')
    expect(setRunning).toHaveBeenLastCalledWith(false)
    await wrapper.get('.orbit-controls button').trigger('click')
    expect(setRunning).toHaveBeenLastCalledWith(true)

    wrapper.unmount()
    expect(dispose).toHaveBeenCalledOnce()
  })

  it('keeps the poster accessible and the globe still under reduced motion', async () => {
    vi.mocked(window.matchMedia).mockImplementation((query) => ({
      matches: query.includes('prefers-reduced-motion'),
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
    const wrapper = mountOrbit()
    await loadGlobe(wrapper)

    expect(wrapper.get('.earth').attributes('aria-hidden')).toBeUndefined()
    expect(wrapper.get('.orbit-controls').text()).toContain('home.orbit.dragGlobe')
    expect(wrapper.find('.orbit-controls button').exists()).toBe(false)
    expect(setRunning).not.toHaveBeenCalledWith(true)

    wrapper.unmount()
  })
})
