import { getImageReleases } from '@/api/admin/system'

export const releaseCheckInterval = 30 * 60_000

// Only the public stable tag is shared across sidebar remounts. Job history,
// deployment eligibility and confirmation always come from the live controller.
let check: Promise<string | undefined> | undefined
let expiresAt = 0

export function checkPublishedRelease(force = false) {
  if (check && (!expiresAt || (!force && Date.now() < expiresAt))) return check
  expiresAt = 0
  check = getImageReleases().then(({ versions }) => {
    if (!Array.isArray(versions)) throw new Error('Invalid release list')
    // The server filters formal image releases and sorts them newest first.
    expiresAt = Date.now() + releaseCheckInterval
    return versions[0]?.version
  }).catch(error => {
    expiresAt = Date.now() + 60_000
    throw error
  })
  return check
}

export function newerVersion(tag: string | undefined, current: string) {
  if (!tag || !/^v?\d+\.\d+\.\d+$/.test(tag) || !/^v?\d+\.\d+\.\d+$/.test(current)) return false
  const a = tag.replace(/^v/, '').split('.').map(Number)
  const b = current.replace(/^v/, '').split('.').map(Number)
  const index = a.findIndex((part, i) => part !== b[i])
  return index !== -1 && a[index] > b[index]
}
