import type { CustomMenuItem } from '@/types'

export const creativeStudioPath = '/creative-studio?application=canvas'
export const presentationsPath = '/presentations'
export const sciencePath = '/zerowallscience'
export const scienceOrigin = 'https://zerowallscience.org'

export const productEntries = [
  { id: 'creative-studio', title: 'home.orbit.creativeStudio', path: creativeStudioPath },
  { id: 'studio', title: 'home.orbit.studio', path: presentationsPath },
  { id: 'science', title: 'home.orbit.science', path: sciencePath },
] as const

// These origins match the frame-ancestors policy of the ZeroWall Science website.
export function canEmbedScience(origin: string): boolean {
  return [
    'https://code.aicodeme.xyz',
    'https://code.aicodeme.cn',
    'https://hkcode.aicodeme.xyz',
  ].includes(origin)
}

// Match the site itself, never a lookalike label, a Markdown page or a different domain.
export function scienceMenuUrl(item: Pick<CustomMenuItem, 'url' | 'page_slug'>): URL | undefined {
  if (item.page_slug || !item.url) return
  try {
    const url = new URL(item.url)
    if (url.origin === scienceOrigin && !url.username && !url.password) return url
  } catch {
    // Non-URL and Markdown entries are handled by the custom page.
  }
}

export function isScienceHome(item: Pick<CustomMenuItem, 'url' | 'page_slug'>): boolean {
  const url = scienceMenuUrl(item)
  return !!url && (url.pathname === '/' || url.pathname === '/en/') && !url.hash
}
