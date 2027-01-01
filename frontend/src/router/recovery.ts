import { shallowRef } from 'vue'
import { getPublicSettings } from '@/api/auth'

type NavigationProblem = { to: string; versionChanged: boolean }
export const navigationProblem = shallowRef<NavigationProblem | null>(null)

export function clearNavigationProblem() {
  navigationProblem.value = null
}

// Only a failed foreground navigation reaches this handler. A Vite preload
// error may come from idle prefetch or an optional widget, even during payment.
export async function reportNavigationProblem(error: Error, to: string, version: string) {
  const problem = { to, versionChanged: false }
  navigationProblem.value = problem
  if (!version || navigator.onLine === false) return
  if (error.name !== 'ChunkLoadError' &&
    !/dynamically imported module|Loading (CSS )?chunk|preload CSS|Importing a module script failed|module script.*failed/i.test(error.message)) return
  try {
    const current = (await getPublicSettings()).version
    if (navigationProblem.value === problem && current && current !== version) {
      navigationProblem.value = { to, versionChanged: true }
    }
  } catch {
    // Offline/transient failure. Leave the current route and its draft intact.
  }
}
