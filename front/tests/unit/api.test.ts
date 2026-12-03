import { afterEach, describe, expect, it, vi } from 'vitest'
import { apiRepository } from '@/services/api'

function mockJson(payload: unknown, status = 200) {
  const fetchMock = vi.fn<typeof fetch>().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(payload).replace('"__MAX_INT64__"', '9223372036854775807'),
  } as Response)
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => vi.unstubAllGlobals())

describe('read-only Noviterra API adapter', () => {
  it('maps the current article-list envelope and preserves the Snowflake ID', async () => {
    const fetchMock = mockJson({
      articles_list: [
        {
          article_id: '__MAX_INT64__',
          title: '小站手记',
          cover: 'cover123time456.jpg',
          tags: ['生活'],
          information: '一段记录',
          created_at: 1795265818,
        },
      ],
      response: { status: 200, errcode: 0, message: '文章列表加载完成！' },
    })

    const page = await apiRepository.listPosts({ page: 1, pageSize: 9, keyword: '' })

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/list?page=1&page_size=9')
    expect(page.items[0]).toMatchObject({
      id: '9223372036854775807',
      title: '小站手记',
      tags: ['生活'],
      publishedAt: 1_795_265_818_000,
    })
    expect(page.hasMore).toBe(false)
  })

  it('uses the existing POST search contract without fabricating a total count', async () => {
    const fetchMock = mockJson({ articles_list: [], response: { status: 200, errcode: 0, message: 'OK' } })

    await apiRepository.listPosts({ page: 2, pageSize: 9, keyword: '  湖边  ' })

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/search')
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ query: '湖边', page: 2, page_size: 9 }),
    })
  })

  it('reads detail and notice fields from the existing endpoints', async () => {
    const fetchMock = mockJson({
      article: {
        article_id: 1001,
        title: '湖边',
        cover: 'cover1.jpg',
        tags: ['旅行'],
        information: '沿湖而行',
        content: '# 湖边',
        created_at: '2026-12-03 08:30:00',
        updated_at: '2026-12-03 08:30:00',
      },
      response: { status: 200, errcode: 0, message: 'OK' },
    })
    const post = await apiRepository.getPost('1001')
    expect(post).toMatchObject({ id: '1001', title: '湖边', content: '# 湖边', tags: ['旅行'] })
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/1001')

    mockJson({
      notices: [
        { title: '小小公告', message: '愿你阅读愉快，慢慢走慢慢看。', publisher: '站长', time: 1795265818 },
      ],
      response: { status: 200, errcode: 0, message: 'OK' },
    })
    await expect(apiRepository.getNotices()).resolves.toMatchObject([
      { title: '小小公告', publisher: '站长' },
    ])
  })

  it('reports backend business errors without parsing success-only fields', async () => {
    mockJson({ response: { status: 400, errcode: 1004, message: '文章服务暂不可用' } })

    await expect(apiRepository.listPosts({ page: 1, pageSize: 9, keyword: '' })).rejects.toMatchObject({
      message: '文章服务暂不可用',
    })
  })
})
