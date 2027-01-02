import { describe, it, expect } from 'vitest'
import { consoleBrandLogo, gatewayBrandLogo, updateFavicon } from '../branding'

describe('Ciyuan site identity', () => {
  it.each(['https://code.aicodeme.xyz', 'https://hkcode.aicodeme.xyz', 'https://code.aicodeme.cn'])('uses the same transparent mark at %s', (origin) => {
    expect(consoleBrandLogo('Site', origin, '/old.png')).toBe('/ciyuan-ai.svg')
    expect(gatewayBrandLogo('Site', origin, '/old.png')).toBe('/ciyuan-ai.svg')
  })
  it('preserves independent sites and updates the SVG tab icon', () => {
    expect(consoleBrandLogo('Other', 'https://code.aicodeme.cn.example.org', '/other.png')).toBe('/other.png')
    expect(consoleBrandLogo('Other', 'https://example.org', '')).toBe('/logo.svg')
    updateFavicon(consoleBrandLogo('词元互联', 'https://example.org', '/old.png'))
    const icon = document.querySelector('link[rel="icon"]')
    expect(icon?.getAttribute('href')).toBe('/ciyuan-ai.svg')
    expect(icon?.getAttribute('type')).toBe('image/svg+xml')
    icon?.remove()
  })
})
