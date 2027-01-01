import { defineAsyncComponent, defineComponent, h, shallowRef, type AsyncComponentLoader, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserReadError from './UserReadError.vue'

// Lazy widgets can fail after navigation has already succeeded. Retry only the
// failed import and keep the current filters, export and other panels mounted.
export function useLazyPanel<T extends Component>(loader: AsyncComponentLoader<T>) {
  const fallback = defineComponent({
    inheritAttrs: false,
    setup() {
      const { t } = useI18n()
      return () => h(UserReadError, { message: t('userLoading.panelFailed'), onRetry: retry })
    },
  })

  const create = () => defineAsyncComponent<T>({ loader, loadingComponent: LoadingSpinner, errorComponent: fallback })
  const panel = shallowRef(create())
  function retry() {
    panel.value = create()
  }
  return panel
}
