import type { MediaTask } from '@/api/media'

export function ledgerUnits(value: string | null | undefined): bigint {
  const raw = String(value || '0').trim()
  const negative = raw.startsWith('-')
  const unsigned = negative ? raw.slice(1) : raw
  const [whole = '0', fraction = ''] = unsigned.split('.')
  const units = BigInt(whole || '0') * 100000000n + BigInt((fraction + '00000000').slice(0, 8))
  return negative ? -units : units
}
export function amountText(units: bigint, trim = true) {
  const negative = units < 0n
  const absolute = negative ? -units : units
  const whole = absolute / 100000000n
  let fraction = String(absolute % 100000000n).padStart(8, '0')
  if (trim) fraction = fraction.replace(/0+$/, '')
  return `${negative ? '-' : ''}${whole}${fraction ? `.${fraction}` : ''}`
}

export function netUnits({ billing }: MediaTask) {
  return ledgerUnits(billing.accepted) + ledgerUnits(billing.settled) - ledgerUnits(billing.refunded)
}
