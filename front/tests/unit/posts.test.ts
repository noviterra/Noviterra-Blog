import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Post, PostQuery } from '@/types/blog'
import { usePostsStore } from '@/stores/posts'

const { listPosts } = vi.hoisted(() => ({ listPosts: vi.fn() }))
vi.mock('@/services/repository', () => ({ repository: { listPosts } }))

function post(id: string, tags: string[]): Post {
  return { id, tags, title: id, excerpt: '', cover: '', category: '学习', publisherId: '', publishedAt: 1 }
}

describe('site-wide article tags', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    listPosts.mockReset()
    const firstPage = Array.from({ length: 15 }, (_, index) => post(String(index), ['a', 'b']))
    const all = [...firstPage, post('15', ['c'])]
    listPosts.mockImplementation(async ({ keyword, category, tag, page, pageSize }: PostQuery) => {
      const results = all.filter(
        (item) =>
          (!tag || item.tags.includes(tag)) &&
          (!keyword || item.title.includes(keyword)) &&
          (!category || category === item.category),
      )
      return {
        items: results.slice((page - 1) * pageSize, page * pageSize),
        totalCount: results.length,
        hasMore: page * pageSize < results.length,
      }
    })
  })

  it('aggregates all pages and keeps both tag filters independent of selected articles', async () => {
    const store = usePostsStore()
    await store.load()
    await vi.waitFor(() =>
      expect(store.tags).toEqual([
        { name: 'a', count: 15 },
        { name: 'b', count: 15 },
        { name: 'c', count: 1 },
      ]),
    )
    expect(listPosts).toHaveBeenCalledTimes(2)
    const allTags = [...store.tags]
    store.activeTag = 'a'
    await store.load()
    expect(store.posts.every((item) => item.tags.includes('a'))).toBe(true)
    expect(store.tags).toEqual(allTags)
    store.activeTag = 'c'
    await store.load()
    expect(store.posts.map((item) => item.id)).toEqual(['15'])
    expect(store.tags).toEqual(allTags)
    await store.load('missing')
    expect(store.posts).toEqual([])
    expect(store.tags).toEqual(allTags)
    expect(listPosts).toHaveBeenCalledTimes(5)
    store.cancel()
  })

  it('loads the site-wide catalogue when opening a filtered URL directly', async () => {
    const store = usePostsStore()
    store.activeTag = 'c'
    await store.load()
    await vi.waitFor(() => expect(store.tags.map(({ name }) => name)).toEqual(['a', 'b', 'c']))
    expect(store.posts.map((item) => item.id)).toEqual(['15'])
    store.cancel()
  })
})
