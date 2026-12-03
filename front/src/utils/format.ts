const dateFormatter = new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' })
export function formatDate(value: number): string {
  return Number.isFinite(value) && value > 0 ? dateFormatter.format(new Date(value)) : '日期未提供'
}
/** Go lists use Unix seconds; details use a timezone-less wall clock string.
 * Interpret the latter in the reader's local timezone, without inventing server timezone metadata.
 */
export function toTimestamp(value: number | string): number {
  if (typeof value === 'number') return value < 1e12 ? value * 1000 : value
  const parsed = Date.parse(value.replace(' ', 'T'))
  return Number.isFinite(parsed) ? parsed : 0
}
