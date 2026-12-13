// Usage logs already separate ordinary input, cache reads and cache writes.
// TTL buckets are a breakdown of writes, never additional input.
export function promptCache(input: number, read: number, written: number) {
  if (![input, read, written].every(n => Number.isFinite(n) && n >= 0)) {
    return { totalInput: null, rate: null }
  }
  const totalInput = input + read + written
  return { totalInput, rate: totalInput > 0 ? (read / totalInput) * 100 : null }
}
