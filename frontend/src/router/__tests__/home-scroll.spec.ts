import { describe, expect, it } from 'vitest'
import { START_LOCATION } from 'vue-router'
import router from '@/router'

describe('home product anchors', () => {
  it('uses the responsive section margin for shared URLs and preserves history positions', async () => {
    const target = document.createElement('section')
    target.id = 'coding'
    try {
      const to = router.resolve('/home#coding')
      const scroll = router.options.scrollBehavior!
      const initial = scroll(to, START_LOCATION, null)
      target.style.scrollMarginTop = '94px'
      document.body.append(target)
      expect(await initial).toEqual({ el: target, top: 94 })
      target.style.scrollMarginTop = '118px'
      expect(await scroll(to, START_LOCATION, null)).toEqual({ el: target, top: 118 })
      const saved = { left: 0, top: 780 }
      expect(await scroll(to, START_LOCATION, saved)).toBe(saved)
      expect(await scroll(router.resolve('/docs#coding'), START_LOCATION, null))
        .toEqual({ el: '#coding', top: 24 })
    } finally {
      target.remove()
    }
  })
})
