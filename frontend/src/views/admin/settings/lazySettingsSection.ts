import { defineAsyncComponent, h, shallowRef, type AsyncComponentLoader, type Component } from 'vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import SettingsLoadError from './SettingsLoadError.vue'

// Retrying a chunk must not navigate away and lose edits in the other tabs.
export function lazySettingsSection<T extends Component>(loader: AsyncComponentLoader<T>) {
  const retry = shallowRef<() => void>()
  return defineAsyncComponent<T>({
    loader,
    loadingComponent: () => retry.value
      ? h(SettingsLoadError, { onRetry: retry.value })
      : h(LoadingSpinner),
    onError(_error, again) {
      retry.value = () => {
        retry.value = undefined
        again()
      }
    },
  })
}
