// Keep sub-cent credit distinguishable from a truly empty account.
const dollars = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' })
const fractional = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', maximumFractionDigits: 8 })

export function formatAccountBalance(amount: number): string {
  if (!Number.isFinite(amount)) return '—'
  if (amount === 0) return '$0.00'
  if (Math.abs(amount) < 1e-8) return amount > 0 ? '< $0.00000001' : '> -$0.00000001'
  return (Math.abs(amount) < 0.01 ? fractional : dollars).format(amount)
}
