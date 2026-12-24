import { describe, expect, it } from 'vitest'
import { summarizeKeyCosts } from '../apiKeyCosts'

describe('API key spending', () => {
  const point = (id: number) => ({
    date: '2026-01-01', api_key_id: id, key_name: 'same name',
    deleted: id === 1, masked_key: '', requests: 2, tokens: 10, cost: 100, actual_cost: id
  })
  it('ranks by actual charges, keeps all IDs and combines overflow in each bucket', () => {
    const data = Array.from({ length: 10 }, (_, i) => point(i + 1))
    data.push({ ...point(10), date: '2026-01-03' })
    const { rows, totals, chart } = summarizeKeyCosts(data, 'deleted', 'other')
    expect(totals).toEqual({ requests: 22, tokens: 110, actual_cost: 65 })
    expect(rows).toHaveLength(10)
    expect(rows[0]).toMatchObject({ api_key_id: 10, actual_cost: 20, requests: 4 })
    expect(rows[9].label).toBe('deleted #1')
    expect(chart.datasets).toHaveLength(9)
    expect(chart.labels).toEqual(['2026-01-01', '2026-01-02', '2026-01-03'])
    expect(chart.datasets[0].data).toEqual([10, 0, 10])
    expect(chart.datasets[8]).toMatchObject({ label: 'other', data: [3, 0, 0] })
  })
  it('includes inactive days at both ends of the selected calendar range', () => {
    const { chart } = summarizeKeyCosts([point(1)], '', '', '2025-12-31', '2026-01-02')
    expect(chart.labels).toEqual(['2025-12-31', '2026-01-01', '2026-01-02'])
    expect(chart.datasets[0].data).toEqual([0, 1, 0])
  })
  it('shows zero share for uncharged traffic', () => {
    expect(summarizeKeyCosts([point(0)], '', '').rows[0].share).toBe(0)
  })
})
