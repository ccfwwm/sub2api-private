import type { AccountListItem } from '@/types'

type Page = { items: Pick<AccountListItem, 'id' | 'group_ids' | 'extra'>[]; total: number; pages?: number; page_size?: number }
type Candidate = { name: string; mediaType: string }

export async function collectChannelModels(groups: number[], fetchPage: (page: number) => Promise<Page>) {
  const seen = new Set<number>()
  const models = new Map<string, string>()
  const conflicts = new Set<string>()
  for (let page = 1; ; page++) {
    const result = await fetchPage(page)
    const previous = seen.size
    for (const account of result.items) {
      if (seen.has(account.id)) continue
      seen.add(account.id)
      if (!account.group_ids?.some(id => groups.includes(id))) continue
      const entries = account.extra?.media_models
      if (!Array.isArray(entries)) continue
      for (const entry of entries) {
        if (typeof entry?.model !== 'string' || !entry.model.trim()) continue
        const name = entry.model.trim()
        const mediaType = entry.media_type
        if (!['image', 'audio', 'video'].includes(mediaType) || (models.has(name) && models.get(name) !== mediaType)) {
          conflicts.add(name)
          continue
        }
        models.set(name, mediaType)
      }
    }
    if (seen.size >= result.total) break
    // Avoid presenting a truncated candidate list after concurrent account edits.
    if (seen.size === previous || (result.pages && page >= result.pages)) return null
  }
  const candidates: Candidate[] = []
  for (const [name, mediaType] of models) {
    if (!conflicts.has(name)) candidates.push({ name, mediaType })
  }
  return { candidates, conflicts: [...conflicts] }
}
