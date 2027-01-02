import { describe, expect, it } from 'vitest'
import { makeOrbit } from '../home-orbit-renderer'

function mountStage() {
  const stage = document.createElement('div')
  Object.defineProperties(stage, { clientWidth: { value: 1000 }, clientHeight: { value: 400 } })
  stage.innerHTML = `
    <svg class="map-orbits"></svg><svg class="front-orbit"></svg>
    <span class="satellite" data-angle="90"></span><span class="satellite" data-angle="0"></span>
    <span class="orbit-moon"></span><span class="orbit-moon"></span>`
  document.body.append(stage)
  const orbit = makeOrbit(stage)
  const positions = (selector: string) => Array.from(
    stage.querySelectorAll<HTMLElement>(selector), el => el.style.transform,
  )
  return { ...orbit, positions, remove() { orbit.dispose(); stage.remove() } }
}

describe('shared globe pose', () => {
  it('tracks a horizontal drag even while time is frozen and resumes from the same angle', () => {
    const stage = mountStage()
    try {
      const positions = () => stage.positions('.satellite, .orbit-moon')
      stage.draw(0, 0, 0)
      const initial = positions()
      stage.draw(0, Math.PI / 2, 0)
      const turned = positions()
      expect(turned[0]).toContain('+ 440.00px')
      turned.forEach((value, i) => expect(value).not.toBe(initial[i]))
      stage.draw(16, Math.PI / 2, 0)
      expect(positions()[0]).toContain('+ 440.00px')
      stage.draw(0, 0, 0)
      expect(positions()).toEqual(initial)
    } finally {
      stage.remove()
    }
  })

  it('keeps both halves of the orbit and the side badge aligned during vertical drag', () => {
    const stage = mountStage()
    try {
      stage.draw(100, 0, 0)
      const before = stage.positions('.satellite')
      stage.draw(100, 0, .5)
      const [rear, front] = stage.positions('svg')
      expect(rear).toBe(front)
      expect(rear).not.toBe('skewY(0rad)')
      expect(stage.positions('.satellite')[1]).not.toBe(before[1])
    } finally {
      stage.remove()
    }
  })
})
