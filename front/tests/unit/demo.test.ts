import { describe, expect, it } from 'vitest'
import { demoRepository } from '@/data/demo'

describe('explicitly opted-in demonstration repository', () => {
  it('filters local sample articles and paginates without changing project contracts', async () => {
    const first = await demoRepository.listPosts({ page: 1, pageSize: 2, keyword: 'Vue' })
    expect(first.items).toHaveLength(1)
    expect(first.items[0]?.tags).toContain('Vue')
    expect(first.hasMore).toBe(false)

    const page = await demoRepository.listPosts({ page: 1, pageSize: 5, keyword: '' })
    expect(page.items).toHaveLength(5)
    expect(page.hasMore).toBe(true)
  })

  it('makes the sample article provenance explicit and uses a display-only missing-page state', async () => {
    const article = await demoRepository.getPost('1001')
    expect(article.content).toContain('不是来自后端的真实内容')
    await expect(demoRepository.getPost('invalid')).rejects.toMatchObject({ status: 404 })
  })
})
