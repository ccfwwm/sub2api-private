import { shallowReactive, shallowRef } from 'vue'
import { getStoredUserID } from '@/api/tokenRefresh'
import type { PaginatedResponse, UsageLog } from '@/types'

// Only previews of pages the user has actually opened. Never resolve an API
// request from here: counts, billing, exports and refreshes always go live.
type Page = Pick<PaginatedResponse<UsageLog>, 'items' | 'total'>
type Entry = Page & { savedAt: number; timer: ReturnType<typeof setTimeout> }
const lifetime = 30_000
const pages = shallowReactive(new Map<string, Entry>())
const generation = shallowRef(0)

function discard(key: string) {
  const page = pages.get(key)
  if (page) clearTimeout(page.timer)
  pages.delete(key)
}

export function clearUsagePreviews() {
  generation.value++
  for (const key of pages.keys()) discard(key)
}

function owner() {
  try {
    return localStorage.getItem('auth_token') ? getStoredUserID() : null
  } catch {
    return null
  }
}

export function usagePreview(params: { page_size?: number }) {
  const revision = generation.value
  const user = owner()
  const key = JSON.stringify([user, new Date().getTimezoneOffset(), params])
  const previous = pages.get(key)
  const valid = () => user !== null && generation.value === revision && owner() === user
  return {
    get page() {
      if (!previous || !valid() || pages.get(key) !== previous) return
      const age = Date.now() - previous.savedAt
      if (age >= 0 && age < lifetime) return previous
    },
    forget() {
      if (valid()) discard(key)
    },
    remember({ items, total }: Page) {
      if (!valid()) return
      discard(key)
      if (!items.length || items.length > 50 || (params.page_size ?? 0) > 50) return
      if (pages.size >= 3) discard(pages.keys().next().value!)
      pages.set(key, {
        items, total, savedAt: Date.now(),
        timer: setTimeout(() => pages.delete(key), lifetime)
      })
    },
  }
}
