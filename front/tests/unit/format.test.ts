import { describe, expect, it } from 'vitest'
import { formatDate, toTimestamp } from '@/utils/format'
import { parseApiJson } from '@/services/http'

describe('date and JSON boundary normalization', () => {
  it('normalizes API Unix seconds and detail wall-clock strings to milliseconds', () => {
    expect(toTimestamp(1_795_265_818)).toBe(1_795_265_818_000)
    expect(toTimestamp('2026-12-03 08:30:00')).toBe(new Date(2026, 11, 3, 8, 30).getTime())
    expect(toTimestamp('not-a-date')).toBe(0)
  })

  it('keeps Go int64 article identifiers exact before schema validation', () => {
    const value = parseApiJson('{"article_id":9223372036854775807,"created_at":1795265818}')
    expect(value).toEqual({ article_id: '9223372036854775807', created_at: 1_795_265_818 })
  })

  it('renders timestamps without throwing away a legitimate epoch', () => {
    expect(formatDate(0)).toBe('日期未提供')
    expect(formatDate(1_795_265_818_000)).toContain('2026')
  })
})
