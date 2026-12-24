// The inclusive start is the day after the same date in the previous
// month. Clamp to the previous month's end before adding that day.
export function monthWindowStart(end: string): string {
  const date = new Date(end + 'T00:00:00Z')
  if (!Number.isFinite(date.getTime())) return ''
  const day = date.getUTCDate()
  date.setUTCDate(0)
  date.setUTCDate(Math.min(day, date.getUTCDate()) + 1)
  return date.toISOString().slice(0, 10)
}
