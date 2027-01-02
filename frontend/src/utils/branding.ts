import { sanitizeUrl } from '@/utils/url'

const ciyuanLogo = '/ciyuan-ai.svg'

export const ciyuanSiteUrl = 'https://code.aicodeme.xyz'

export function isCiyuanBrand(siteName: string, siteOrigin: string): boolean {
  return siteName?.trim() === '词元互联' || [ciyuanSiteUrl, 'https://code.aicodeme.cn', 'https://hkcode.aicodeme.xyz'].includes(siteOrigin)
}

export function gatewayBrandLogo(siteName: string, siteOrigin: string, configuredLogo: string): string {
  return isCiyuanBrand(siteName, siteOrigin) ? ciyuanLogo : configuredLogo || ciyuanLogo
}

export function consoleBrandLogo(siteName: string, siteOrigin: string, configuredLogo: string): string {
  return isCiyuanBrand(siteName, siteOrigin) ? ciyuanLogo : configuredLogo || '/logo.svg'
}

export function updateFavicon(logoUrl: string): void {
  const sanitizedLogoUrl = sanitizeUrl(logoUrl, {
    allowRelative: true,
    allowDataUrl: true,
  })
  if (!sanitizedLogoUrl) {
    return
  }

  let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  link.type = sanitizedLogoUrl.endsWith('.svg') ? 'image/svg+xml' : 'image/x-icon'
  link.href = sanitizedLogoUrl
}
