import { apiClient } from './client'

type CreativeStudioConfig = { enabled: boolean; origin: string; origins?: Record<string, string> }

let creativeStudioConfig: Promise<CreativeStudioConfig> | undefined

export function getCreativeStudioConfig() {
  creativeStudioConfig ??= apiClient.get<CreativeStudioConfig>('/creative-studio/config')
    .then(({ data }) => data)
    .catch((error) => {
      if (error.status === 404) return { enabled: false, origin: '' }
      creativeStudioConfig = undefined
      throw error
    })
  return creativeStudioConfig
}

export async function requestCreativeStudioHandoff(state: string, application?: string, callbackPath?: string) {
  const { data } = await apiClient.post<{ code: string; callback_url: string }>('/creative-studio/handoff', {
    state,
    application,
    callback_path: callbackPath,
  })
  return data
}
