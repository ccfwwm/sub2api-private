import { apiClient } from './client'

let creativeStudioConfig: Promise<{ enabled: boolean; origin: string }> | undefined

export function getCreativeStudioConfig() {
  creativeStudioConfig ??= apiClient.get<{ enabled: boolean; origin: string }>('/creative-studio/config')
    .then(({ data }) => data)
    .catch((error) => {
      if (error.status === 404) return { enabled: false, origin: '' }
      creativeStudioConfig = undefined
      throw error
    })
  return creativeStudioConfig
}

export async function requestCreativeStudioHandoff(state: string) {
  const { data } = await apiClient.post<{ code: string; callback_url: string }>('/creative-studio/handoff', { state })
  return data
}

let configRequest: Promise<{ enabled: boolean; origin: string }> | undefined

export function getImageStudioConfig() {
  configRequest ??= apiClient.get<{ enabled: boolean; origin: string }>('/image-studio/config')
    .then(({ data }) => data)
    .catch((error) => {
      if (error.status === 404) return { enabled: false, origin: '' }
      configRequest = undefined
      throw error
    })
  return configRequest
}

export async function requestImageStudioHandoff() {
  const { data } = await apiClient.post<{ code: string; callback_url: string }>('/image-studio/handoff')
  return data
}
