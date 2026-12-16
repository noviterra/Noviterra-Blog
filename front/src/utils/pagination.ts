export type PaginationItem = number | 'ellipsis'

/** 生成紧凑页码：页数较多时保留首尾与当前页附近，中间用省略号衔接。 */
export function paginationItems(current: number, total: number): PaginationItem[] {
  const pageTotal = Math.max(1, Math.floor(total))
  const pageCurrent = Math.min(Math.max(1, Math.floor(current)), pageTotal)
  if (pageTotal <= 7) return Array.from({ length: pageTotal }, (_, index) => index + 1)

  let visible = [1, pageCurrent - 1, pageCurrent, pageCurrent + 1, pageTotal]
  if (pageCurrent <= 3) visible = [1, 2, 3, pageTotal]
  else if (pageCurrent >= pageTotal - 2) visible = [1, pageTotal - 2, pageTotal - 1, pageTotal]

  const items: PaginationItem[] = []
  visible.forEach((page, index) => {
    const previous = visible[index - 1]
    if (previous !== undefined && page - previous > 1) items.push('ellipsis')
    items.push(page)
  })
  return items
}
