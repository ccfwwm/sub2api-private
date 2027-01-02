import { getCurrentInstance } from 'vue'

// The admin editors are also mounted in standalone account dialogs.
export function useMediaText() {
  const i18n = getCurrentInstance()?.appContext.config.globalProperties.$i18n
  return (zh: string, en: string) => i18n?.locale?.startsWith('en') ? en : zh
}
