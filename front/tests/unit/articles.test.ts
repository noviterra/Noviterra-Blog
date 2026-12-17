import { describe, expect, it } from 'vitest'
import { belongsToCategory, defaultArticleCategory, findCategory, categoryLink } from '@/config/articles'
import type { Post } from '@/types/blog'

const makePost = (tags: string[]): Post => ({
  id: '1',
  title: 'Vue 3',
  excerpt: '',
  cover: '',
  category: '学习',
  tags,
  publisherId: 'user-1',
  publishedAt: 0,
})

describe('display-only category configuration', () => {
  it('only exposes configured categories and builds a link preserving its filters', () => {
    expect(findCategory('life')).toBeUndefined()
    expect(categoryLink(findCategory('study'), { q: 'Vue', tag: '技术' })).toEqual({
      name: 'article-category',
      params: { category: 'study' },
      query: { q: 'Vue', tag: '技术' },
    })
  })
  it('matches explicit normalized tags without guessing from titles or incomplete substrings', () => {
    expect(belongsToCategory(makePost(['  vUE  ']), defaultArticleCategory)).toBe(true)
    expect(belongsToCategory(makePost(['生活', 'Vue 趣闻']), defaultArticleCategory)).toBe(false)
    expect(belongsToCategory(makePost([]), defaultArticleCategory)).toBe(false)
  })
})
