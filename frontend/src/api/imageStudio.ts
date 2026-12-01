import { apiClient } from './client'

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
