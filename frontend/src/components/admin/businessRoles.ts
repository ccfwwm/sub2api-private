export function parseBusinessRoles(value: string): string[] {
  return [...new Set(value.split(/[,，]/).map(v => v.trim().toLowerCase()).filter(Boolean))]
}

export function localTime(value?: string) {
  if (!value) return ''
  const date = new Date(value)
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
}

export function toExpiry(value: string) {
  return value ? new Date(value).toISOString() : ''
}
