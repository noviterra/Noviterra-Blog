import { describe, expect, it } from 'vitest'
import { paginationItems } from '@/utils/pagination'

describe('compact pagination', () => {
  it('shows every page when there are no more than seven pages', () => {
    expect(paginationItems(3, 7)).toEqual([1, 2, 3, 4, 5, 6, 7])
  })

  it('keeps the first three pages visible near the beginning', () => {
    expect(paginationItems(1, 8)).toEqual([1, 2, 3, 'ellipsis', 8])
  })

  it('shows the current page and both ends when pagination is long', () => {
    expect(paginationItems(5, 12)).toEqual([1, 'ellipsis', 4, 5, 6, 'ellipsis', 12])
    expect(paginationItems(12, 12)).toEqual([1, 'ellipsis', 10, 11, 12])
  })
})
