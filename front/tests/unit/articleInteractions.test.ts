import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { articleListInteractions } = vi.hoisted(() => ({
  articleListInteractions: vi.fn(),
}))

vi.mock('@/services/api', () => ({
  commentApi: { articleListInteractions },
}))

import { useArticleInteractionsStore } from '@/stores/articleInteractions'

describe('article interactions store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    articleListInteractions.mockReset()
  })

  it('coalesces cards rendered in the same cycle into one request', async () => {
    articleListInteractions.mockResolvedValue({
      '1001': {
        articleId: '1001',
        liked: true,
        collected: false,
        likeCount: 12,
        collectCount: 3,
        viewCount: 345,
        err: false,
      },
      '1002': {
        articleId: '1002',
        liked: false,
        collected: true,
        likeCount: 8,
        collectCount: 5,
        viewCount: 99,
        err: false,
      },
    })
    const store = useArticleInteractionsStore()

    store.ensure('1001', true)
    store.ensure('1002', true)

    await vi.waitFor(() => expect(articleListInteractions).toHaveBeenCalledTimes(1))
    expect(articleListInteractions).toHaveBeenCalledWith(['1001', '1002'])
    await vi.waitFor(() => {
      expect(store.get('1001')).toMatchObject({ liked: true, likeCount: 12, viewCount: 345 })
      expect(store.get('1002')).toMatchObject({ collected: true, collectCount: 5 })
    })
  })
})
