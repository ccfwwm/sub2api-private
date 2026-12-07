import { apiClient } from './client'

let configRequest: Promise<{ enabled: boolean; origin: string }> | undefined
let creativeConfigRequest: Promise<{ enabled: boolean; origin: string }> | undefined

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

export async function requestImageStudioHandoff(state?: string) {
  const { data } = await apiClient.post<{ code: string; callback_url: string }>('/image-studio/handoff', state ? { state } : undefined)
  return data
}

function isNotFound(error: unknown) {
  return Boolean(error && typeof error === 'object' && 'status' in error && (error as { status?: number }).status === 404)
}

export function getCreativeStudioConfig() {
  creativeConfigRequest ??= apiClient.get<{ enabled: boolean; origin: string }>('/creative-studio/config')
    .then(({ data }) => data)
    .catch(async (error) => {
      if (!isNotFound(error)) {
        creativeConfigRequest = undefined
        throw error
      }
      return getImageStudioConfig()
    })
  return creativeConfigRequest
}

export async function requestCreativeStudioHandoff(state?: string) {
  try {
    const { data } = await apiClient.post<{ code: string; callback_url: string }>('/creative-studio/handoff', state ? { state } : undefined)
    return data
  } catch (error) {
    if (!isNotFound(error)) throw error
    return requestImageStudioHandoff(state)
  }
}
