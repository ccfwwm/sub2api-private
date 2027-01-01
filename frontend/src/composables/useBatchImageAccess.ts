import { defineStore, storeToRefs } from 'pinia'
import { ref, watch } from 'vue'
import { keysAPI } from '@/api/keys'
import { useAuthStore } from '@/stores/auth'

const accessTTL = 60_000

// Only cache the menu hint. The server validates the selected key again at submission.
const useAccessStore = defineStore('batchImageAccess', () => {
  const auth = useAuthStore()
  const canUseBatchImage = ref(false)
  const batchImageAccessLoaded = ref(false)
  const batchImageAccessLoading = ref(false)
  let expiresAt = 0
  let controller: AbortController | undefined
  let pending: Promise<boolean> | undefined

  function clear() {
    controller?.abort()
    controller = undefined
    pending = undefined
    canUseBatchImage.value = false
    batchImageAccessLoaded.value = false
    batchImageAccessLoading.value = false
    expiresAt = 0
  }

  watch([
    () => auth.isAuthenticated ? auth.user?.id : undefined,
    () => auth.user?.role,
    () => JSON.stringify(auth.user?.allowed_groups),
    () => JSON.stringify(auth.user?.group_grant_expiries)
  ], clear, { flush: 'sync' })

  function refreshBatchImageAccess(force = false): Promise<boolean> {
    if (!auth.isAuthenticated || !auth.user?.id) return Promise.resolve(false)
    if (force) clear()
    if (pending) return pending
    if (Date.now() < expiresAt) return Promise.resolve(canUseBatchImage.value)

    const request = new AbortController()
    controller = request
    batchImageAccessLoading.value = true
    pending = keysAPI.getBatchImageAccess(request.signal)
      .then(allowed => {
        if (request.signal.aborted) return false
        canUseBatchImage.value = allowed
        batchImageAccessLoaded.value = true
        expiresAt = Date.now() + accessTTL
        return allowed
      })
      .catch(() => {
        if (!request.signal.aborted) {
          canUseBatchImage.value = false
          batchImageAccessLoaded.value = false
        }
        return false
      })
      .finally(() => {
        if (request === controller) {
          batchImageAccessLoading.value = false
          controller = undefined
          pending = undefined
        }
      })
    return pending
  }

  return { canUseBatchImage, batchImageAccessLoaded, batchImageAccessLoading, refreshBatchImageAccess }
})

export function useBatchImageAccess() {
  const store = useAccessStore()
  return { ...storeToRefs(store), refreshBatchImageAccess: store.refreshBatchImageAccess }
}
