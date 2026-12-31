import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ProfileCard from '@/components/common/ProfileCard.vue'
import {
  agentApi,
  apiRepository,
  articleManagementApi,
  commentApi,
  noticeApi,
  siteApi,
  userApi,
} from '@/services/api'
import { parseUserInfo, selfLinkSchema, tokenVault } from '@/services/backend'

function mockJson(payload: unknown, status = 200) {
  const fetchMock = vi.fn<typeof fetch>().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(payload).replace('"__MAX_INT64__"', '9223372036854775807'),
  } as Response)
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}
function mockStreamResponse(chunks: string[]) {
  const encoder = new TextEncoder()
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      for (const chunk of chunks) controller.enqueue(encoder.encode(chunk))
      controller.close()
    },
  })
  const fetchMock = vi.fn<typeof fetch>().mockResolvedValue({
    ok: true,
    status: 200,
    body,
  } as Response)
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => {
  tokenVault.clear()
  vi.unstubAllGlobals()
})

describe('read-only Noviterra API adapter', () => {
  it('maps the current article-list envelope and preserves the Snowflake ID', async () => {
    const fetchMock = mockJson({
      articles_list: [
        {
          article_id: '__MAX_INT64__',
          publisher_id: 'author-1',
          title: '小站手记',
          cover: 'cover123time456.jpg',
          category: '阅读',
          tags: ['生活'],
          information: '一段记录',
          created_at: 1795265818,
        },
      ],
      total_count: 1,
      response: { status: 200, errcode: 0, message: '文章列表加载完成！' },
    })

    const page = await apiRepository.listPosts({ page: 1, pageSize: 9, keyword: '' })

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/list?page=1&page_size=9')
    expect(page.items[0]).toMatchObject({
      id: '9223372036854775807',
      title: '小站手记',
      publisherId: 'author-1',
      category: '阅读',
      tags: ['生活'],
      publishedAt: 1_795_265_818_000,
    })
    expect(page.hasMore).toBe(false)
    expect(page.totalCount).toBe(1)
  })

  it('uses the POST search contract and maps the server total count', async () => {
    const fetchMock = mockJson({
      articles_list: [],
      total_count: 12,
      response: { status: 200, errcode: 0, message: 'OK' },
    })

    const page = await apiRepository.listPosts({ page: 2, pageSize: 9, keyword: '  湖边  ' })

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/search')
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ query: '湖边', page: 2, page_size: 9 }),
    })
    expect(page.totalCount).toBe(12)
  })

  it('sends article category filters in GET and POST requests only when selected', async () => {
    const listFetch = mockJson({
      articles_list: [],
      total_count: 3,
      response: { status: 200, errcode: 0, message: 'OK' },
    })

    await apiRepository.listPosts({ page: 1, pageSize: 9, keyword: '', category: '生活' })

    expect(listFetch.mock.calls[0]?.[0]).toBe(
      '/api/article/list?page=1&page_size=9&category=%E7%94%9F%E6%B4%BB',
    )

    const searchFetch = mockJson({
      articles_list: [],
      total_count: 1,
      response: { status: 200, errcode: 0, message: 'OK' },
    })

    await apiRepository.listPosts({ page: 1, pageSize: 9, keyword: 'Vue', category: '阅读' })

    expect(searchFetch.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ query: 'Vue', page: 1, page_size: 9, category: '阅读' }),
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

    const noticesFetch = mockJson({
      total: 6,
      notices: [
        { title: '小小公告', message: '愿你阅读愉快，慢慢走慢慢看。', publisher: '站长', time: 1795265818 },
      ],
      response: { status: 200, errcode: 0, message: 'OK' },
    })
    await expect(apiRepository.getNotices(2, 5)).resolves.toMatchObject({
      items: [{ title: '小小公告', publisher: '站长' }],
      totalCount: 6,
    })
    expect(noticesFetch.mock.calls[0]?.[0]).toBe('/api/notice/message/list?page=2&page_size=5')
  })

  it('marks the authenticated management detail request as an edit view', async () => {
    tokenVault.set({ accessToken: 'edit-access', refreshToken: 'edit-refresh' })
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

    await articleManagementApi.getDetail('1001')

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/1001?t=edit')
    expect(new Headers(fetchMock.mock.calls[0]?.[1]?.headers).get('Authorization')).toBe('Bearer edit-access')
  })

  it('reports project business errors without parsing success-only fields', async () => {
    mockJson({ response: { status: 400, errcode: 1004, message: '文章服务暂不可用' } })

    await expect(apiRepository.listPosts({ page: 1, pageSize: 9, keyword: '' })).rejects.toMatchObject({
      message: '文章服务暂不可用',
    })
  })

  it('maps public owner profile fields from the user service', async () => {
    const fetchMock = mockJson({
      info: {
        id: 'noviterra',
        Role: 2,
        username: 'Noviterra',
        avatar: 'writer',
        age: 21,
        gender: 1,
        self_introduction: '在代码与生活之间，收集一点点美好。',
        self_link: [
          { link_name: '作品集', link: 'https://example.org/portfolio' },
          { link_name: '错误地址', link: 'javascript:alert(1)' },
        ],
      },
      response: { status: 200, errcode: 0, message: '用户资料加载完成' },
    })

    const profile = await userApi.getPublicProfile('noviterra')

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/user/profile/noviterra')
    expect(profile).toMatchObject({
      id: 'noviterra',
      role: 2,
      username: 'Noviterra',
      age: 21,
      gender: 1,
      selfIntroduction: '在代码与生活之间，收集一点点美好。',
      selfLinks: [{ link_name: '作品集', link: 'https://example.org/portfolio' }],
    })
  })

  it('validates personal link names and HTTP(S) addresses for signed-in users', () => {
    const link = { link_name: '一二三四五六七八九', link: 'https://example.org/文章?q=a#top' }
    const info = { id: 'writer', Role: 1 }
    expect(parseUserInfo({ info }).selfLinks).toEqual([])
    expect(parseUserInfo({ info: { ...info, self_link: [link] } }).selfLinks).toEqual([link])
    for (const name of ['  ', '一二三四五六七八九十']) {
      expect(selfLinkSchema.safeParse({ ...link, link_name: name }).success).toBe(false)
    }
    for (const url of [
      '//example.org',
      'https://',
      'https://user@example.org',
      'https://example.org/' + 'a'.repeat(2048),
    ]) {
      expect(selfLinkSchema.safeParse({ ...link, link: url }).success).toBe(false)
    }
  })

  it.each([false, true])('shows only link names in the profile card (author=%s)', (author) => {
    const self_link = [
      { link_name: '个人博客', link: 'https://example.org/blog' },
      { link_name: '作品集', link: 'http://example.org/portfolio' },
    ]
    const profile = parseUserInfo({ info: { id: 'writer', Role: 1, self_link } })
    const root = document.createElement('div')
    const app = createApp(ProfileCard, { profile, userId: profile.id, author })
    app.use(createPinia()).component('RouterLink', { template: '<span><slot /></span>' })
    app.mount(root)
    try {
      const links = [...root.querySelectorAll('a')]
      expect(links.map((a) => a.textContent?.trim())).toEqual(self_link.map((item) => item.link_name))
      expect(links.map((a) => a.href)).toEqual(self_link.map((item) => item.link))
      for (const a of links) {
        expect(a.target).toBe('_blank')
        expect(a.relList.contains('noopener')).toBe(true)
      }
    } finally {
      app.unmount()
    }
  })

  it('reads the site owner account from the user host endpoint', async () => {
    const fetchMock = mockJson({
      host_id: '3489673482',
      response: { status: 200, errcode: 0, message: '站主ID返回成功！' },
    })

    await expect(userApi.getServerOwner()).resolves.toBe('3489673482')
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/user/host')
  })

  it('rejects a host response without an account id', async () => {
    mockJson({ host_id: '', response: { status: 200, errcode: 0, message: 'ok' } })

    await expect(userApi.getServerOwner()).rejects.toBeInstanceOf(Error)
  })

  it('maps the admin user batch total for pagination and badges', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      users: [
        {
          id: 'user-123',
          Role: 1,
          is_blacklisted: false,
          username: '林间访客',
          email: 'visitor@example.com',
          avatar: 'visitor.jpg',
          age: 22,
          gender: 1,
          self_introduction: '喜欢阅读',
        },
      ],
      total: '31',
      response: { status: 200, errcode: 0, message: '获取用户信息成功！' },
    })

    const page = await userApi.getBatch(2, 15)

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/user/batchinfo?page=2&size=15')
    expect(page.items[0]).toMatchObject({ id: 'user-123', username: '林间访客', role: 1 })
    expect(page.totalCount).toBe(31)
    expect(page.hasMore).toBe(true)
  })

  it('maps the admin notice total for navigation badges and list headings', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      notices: [
        {
          id: 9,
          publisher: '站长',
          title: '站点公告',
          message: '这是一条用于测试的站点公告正文。',
          created_at: 1795265818,
        },
      ],
      total: 7,
      response: { status: 200, errcode: 0, message: '公告加载完成！' },
    })

    const page = await noticeApi.adminList()

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/notice/message/admin/list')
    expect(page.items[0]).toMatchObject({ id: '9', title: '站点公告', publisher: '站长' })
    expect(page.totalCount).toBe(7)
  })

  it('uses one create-comment endpoint for station comments', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({ status: 200, errcode: 0, message: '评论成功' })

    await commentApi.createSite('202701010000', '0', 'user-123', '站点评论')

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/comment/comment/comment')
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({
        comment: {
          root: 202701010000,
          parent_id: 0,
          speaker_id: 'user-123',
          comment: '站点评论',
        },
      }),
    })
  })

  it('maps the admin comment list and sends its delete request', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      comments: [
        {
          comment_id: 42,
          address: 202701010000,
          parent_id: 0,
          root_id: 42,
          speaker_id: 'user-123',
          content: '站点评论',
          status: 1,
          created_at: 1795265818,
        },
      ],
      total_count: 1,
      response: { status: 200, errcode: 0, message: '评论列表加载成功' },
    })

    const page = await commentApi.adminList(1, 50)
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/comment/admin/comments?page=1&page_size=50')
    expect(page.items[0]).toMatchObject({
      id: '42',
      address: '202701010000',
      content: '站点评论',
    })
    expect(page.totalCount).toBe(1)

    await commentApi.deleteComment('42')
    expect(fetchMock.mock.calls[1]?.[0]).toBe('/api/comment/admin/comments/42')
    expect(fetchMock.mock.calls[1]?.[1]).toMatchObject({ method: 'DELETE' })
  })

  it('shares one session renewal for guest responses to signed-in detail and batch reads', async () => {
    tokenVault.set({ accessToken: 'expired', refreshToken: 'old' })
    const fetchMock = vi.fn<typeof fetch>(async (url, init) => {
      if (String(url).includes('refreshaccesstoken'))
        return Response.json({ token: { accessToken: 'new', refreshToken: 'next' } })
      const signedIn = new Headers(init?.headers).get('Authorization') === 'Bearer new'
      const data = { article_id: 1001, liked: signedIn, collected: signedIn }
      return Response.json(
        String(url).includes('articlelist')
          ? { logined: signedIn, articleInteractions: [data] }
          : { logged_in: signedIn, articleInteraction: data },
      )
    })
    vi.stubGlobal('fetch', fetchMock)
    const [detail, cards] = await Promise.all([
      commentApi.interaction('1001'),
      commentApi.articleListInteractions(['1001']),
    ])
    expect(detail).toMatchObject({ liked: true, collected: true })
    expect(cards['1001']).toMatchObject({ liked: true, collected: true })
    expect(fetchMock).toHaveBeenCalledTimes(5)
  })

  it('does not restore a session signed out during an interaction refresh', async () => {
    tokenVault.set({ accessToken: 'old', refreshToken: 'refresh' })
    const fetchMock = vi.fn<typeof fetch>(async (url) => {
      if (String(url).includes('refreshaccesstoken')) {
        tokenVault.clear()
        return Response.json({ token: { accessToken: 'late', refreshToken: 'late-refresh' } })
      }
      return Response.json({ logged_in: false, liked: false, collected: false })
    })
    vi.stubGlobal('fetch', fetchMock)
    await expect(commentApi.interaction('1001')).rejects.toThrow()
    expect(tokenVault.get()).toBeUndefined()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('does not treat a repeated guest response as confirmed personal flags', async () => {
    tokenVault.set({ accessToken: 'old', refreshToken: 'refresh' })
    const fetchMock = vi.fn<typeof fetch>(async (url) =>
      String(url).includes('refreshaccesstoken')
        ? Response.json({ token: { accessToken: 'new', refreshToken: 'renewed' } })
        : Response.json({ logined: false, articleInteractions: [] }),
    )
    vi.stubGlobal('fetch', fetchMock)
    await expect(commentApi.articleListInteractions(['1001'])).rejects.toThrow('暂时无法确认')
    expect(fetchMock).toHaveBeenCalledTimes(3)
  })

  it('preserves the business code for a duplicate like', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    mockJson({ errcode: 4015, status: 400, message: '你已经点过赞了！' })
    await expect(commentApi.like('1001', 'like')).rejects.toMatchObject({ code: 4015, status: 400 })
  })

  it('maps the single article interaction response including view count', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      logged_in: true,
      articleInteraction: {
        article_id: '259307188105805824',
        liked: true,
        collected: false,
        like_count: 12,
        collect_count: 3,
        view_count: 345,
        err: false,
      },
      response: { status: 200, errcode: 0, message: '文章互动数据加载完成！' },
    })

    const interaction = await commentApi.interaction('259307188105805824')

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/comment/article/259307188105805824/interaction')
    expect(interaction).toEqual({
      loggedIn: true,
      liked: true,
      collected: false,
      likeCount: 12,
      collectCount: 3,
      viewCount: 345,
    })
  })

  it('batches article-card interactions and maps likes, collections and views', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      logined: true,
      articleInteractions: [
        {
          article_id: '__MAX_INT64__',
          liked: true,
          collected: false,
          like_count: 12,
          collect_count: 3,
          view_count: 345,
          err: false,
        },
      ],
      response: { status: 200, errcode: 0, message: '数据加载完成！' },
    })

    const result = await commentApi.articleListInteractions(['9223372036854775807', '9223372036854775807'])

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/comment/articlelist/intercation')
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      body: '{"article_ids":[9223372036854775807]}',
    })
    expect(result['9223372036854775807']).toEqual({
      articleId: '9223372036854775807',
      liked: true,
      collected: false,
      likeCount: 12,
      collectCount: 3,
      viewCount: 345,
      err: false,
    })
  })

  it('accepts article interaction fallback field names from malformed backend struct tags', async () => {
    const fetchMock = mockJson({
      ArticleInteractions: [
        {
          article_id: 1002,
          liked: false,
          collected: true,
          like_count: '8',
          collect_count: '5',
          ViewCount: '99',
          err: false,
        },
      ],
      response: { status: 200, errcode: 0, message: '数据加载完成！' },
    })

    const result = await commentApi.articleListInteractions(['1002'])

    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(result['1002']).toMatchObject({
      collected: true,
      likeCount: 8,
      collectCount: 5,
      viewCount: 99,
    })
  })

  it('publishes articles as multipart form data with repeated tags', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      article_id: '42',
      response: { status: 200, errcode: 0, message: '文章发布成功！' },
    })

    await articleManagementApi.publish({
      title: '  标题  ',
      content: '正文内容',
      cover: 'article_cover_noviterra_time_1795265819000.jpg',
      category: '学习',
      information: '  文章摘要  ',
      tags: ['科幻', 'AI小说'],
    })

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/publish')
    const request = fetchMock.mock.calls[0]?.[1]
    expect(request?.method).toBe('POST')
    const form = request?.body
    expect(form).toBeInstanceOf(FormData)
    expect((form as FormData).get('title')).toBe('标题')
    expect((form as FormData).get('content')).toBe('正文内容')
    expect((form as FormData).get('cover')).toBe('article_cover_noviterra_time_1795265819000.jpg')
    expect((form as FormData).get('category')).toBe('学习')
    expect((form as FormData).get('information')).toBe('文章摘要')
    expect((form as FormData).getAll('tags')).toEqual(['科幻', 'AI小说'])
  })

  it('maps the archive events returned by the article service', async () => {
    const fetchMock = mockJson({
      article_list: [
        { title: '小站手记', action: 'update', action_time: 1796967776 },
        { title: '小站手记', action: 'publish', action_time: 1796916082 },
      ],
      response: { status: 200, errcode: 0, message: '归档加载完成！' },
    })

    const records = await apiRepository.getArchive()

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/article/archive')
    expect(records).toEqual([
      { title: '小站手记', action: 'update', actionTime: 1_796_967_776_000 },
      { title: '小站手记', action: 'publish', actionTime: 1_796_916_082_000 },
    ])
  })
  it('uploads every image through the file service and returns the stored name', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      file_name: 'article_content_noviterra_time_1795265819000.jpg',
      response: { status: 200, errcode: 0, message: '图片上传成功！' },
    })
    const image = new File(['image'], 'pasted.png', { type: 'image/png' })

    const filename = await articleManagementApi.uploadContentImage(image, 'noviterra')

    expect(filename).toBe('article_content_noviterra_time_1795265819000.jpg')
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/file/upload/image')
    const request = fetchMock.mock.calls[0]?.[1]
    expect(request?.method).toBe('POST')
    const form = request?.body
    expect(form).toBeInstanceOf(FormData)
    expect((form as FormData).get('field')).toBe('content')
    expect((form as FormData).get('operator_id')).toBe('noviterra')
    expect((form as FormData).get('image')).toBe(image)
  })

  it('submits the uploaded avatar filename with user profile updates', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      response: { status: 200, errcode: 0, message: '用户信息更新成功！' },
    })

    await userApi.updateInfo({
      username: '诺维',
      avatar: 'avatar_user_noviterra_time_1795265819000.jpg',
      age: 24,
      gender: 1,
      selfIntroduction: '记录生活',
      selfLinks: [{ link_name: '博客', link: 'https://example.org' }],
    })

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/user/updateinfo')
    const request = fetchMock.mock.calls[0]?.[1]
    expect(request?.method).toBe('POST')
    expect(JSON.parse(String(request?.body))).toEqual({
      username: '诺维',
      avatar: 'avatar_user_noviterra_time_1795265819000.jpg',
      age: 24,
      gender: 1,
      self_introduction: '记录生活',
      self_link: [{ link_name: '博客', link: 'https://example.org' }],
    })
  })

  it('distinguishes omitted links from clearing all links', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({ status: 200, errcode: 0 })
    await userApi.updateInfo({ username: '诺维' })
    await userApi.updateInfo({ selfLinks: [] })
    expect(JSON.parse(String(fetchMock.mock.calls[0]?.[1]?.body))).not.toHaveProperty('self_link')
    expect(JSON.parse(String(fetchMock.mock.calls[1]?.[1]?.body))).toEqual({ self_link: [] })
  })

  it('requests only the station about payload for the frontend about page', async () => {
    const fetchMock = mockJson({
      field: 'station',
      information: '本站简介',
      title: ['本站'],
      content: ['本站正文'],
      response: { status: 200, errcode: 0, message: '数据加载完成！' },
    })

    const data = await siteApi.aboutStation()

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/site/about')
    const request = fetchMock.mock.calls[0]?.[1]
    expect(request?.method).toBe('POST')
    expect(JSON.parse(String(request?.body))).toEqual({ field: 'station' })
    expect(data).toEqual({
      field: 'station',
      information: '本站简介',
      sections: [{ title: '本站', content: '本站正文' }],
    })
  })

  it('reads, inputs and deletes manually loaded agent knowledge data', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })

    let fetchMock = mockJson({
      blogs: [
        {
          blog_id: '__MAX_INT64__',
          chunk_index: 1,
          title: '手动笔记',
          content: '正文\nimagex',
        },
      ],
      response: { status: 200, errcode: 0, message: '知识库内容加载完成！' },
    })
    const blogs = await agentApi.listBlogData()
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/agent/knowledge/blog')
    expect(blogs).toEqual([
      {
        blogId: '9223372036854775807',
        chunkIndex: 1,
        title: '手动笔记',
        content: '正文\nimagex',
      },
    ])

    fetchMock = mockJson({
      blog_id: '__MAX_INT64__',
      chunk_count: 1,
      embedded_count: 1,
      response: { status: 200, errcode: 0, message: '知识库内容输入完成！' },
    })
    await agentApi.inputBlogData(' 手动笔记 ', '正文\nimagex')
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/agent/knowledge/blog')
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ title: '手动笔记', content: '正文\nimagex' }),
    })

    fetchMock = mockJson({
      blog_id: '__MAX_INT64__',
      response: { status: 200, errcode: 0, message: '知识库内容删除完成！' },
    })
    await agentApi.deleteBlogData('9223372036854775807')
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/agent/knowledge/blog/9223372036854775807')
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({ method: 'DELETE' })
  })

  it('streams agent answers from SSE events across split chunks', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockStreamResponse([
      ': ping\n\n',
      [
        'data:{"type":"session","session_id":9223372036854775807,"message_id":"m1","status":200,"code":0}\n\n',
        'data:{"type":"sources","sources":[{"article_id":258987326284267520,"title":"项目说明","snippet":"片段","score":0.8,"chunk_index":0}],"status":200,"code":0}\n\n',
      ].join(''),
      'data:{"type":"delta","delta":"你","status":200,"code":0}\n\ndata:{"type":"delta","de',
      'lta":"好","status":200,"code":0}\n\ndata:{"type":"delta","delta":"!","status":200,"code":0}\n\ndata:{"type":"done","status":200,"code":0,"message":"ok"}\n\n',
    ])

    let sessionId = ''
    let done = false
    const deltas: string[] = []
    const sources: Array<{ articleId: string; title: string }> = []
    await agentApi.chatStream('0', '测试问题', 'user-1', {
      onSession: (nextSessionId) => {
        sessionId = nextSessionId
      },
      onSources: (items) => {
        sources.push(...items)
      },
      onDelta: (delta) => {
        deltas.push(delta)
      },
      onDone: () => {
        done = true
      },
    })

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/agent/chat/stream')
    const request = fetchMock.mock.calls[0]?.[1]
    expect(request?.method).toBe('POST')
    expect(new Headers(request?.headers).get('Accept')).toBe('text/event-stream')
    expect(new Headers(request?.headers).get('Authorization')).toBe('Bearer access')
    expect(request?.body).toBe(JSON.stringify({ session_id: 0, query: '测试问题', user: 'user-1' }))
    expect(sessionId).toBe('9223372036854775807')
    expect(sources).toMatchObject([{ articleId: '258987326284267520', title: '项目说明' }])
    expect(deltas.join('')).toBe('你好!')
    expect(done).toBe(true)
  })

  it('reads the current user subscription status', async () => {
    tokenVault.set({ accessToken: 'access', refreshToken: 'refresh' })
    const fetchMock = mockJson({
      email: 'test@example.com',
      subscribed: true,
      privacy_notice: '仅保存绑定邮箱。',
      response: { status: 200, errcode: 0, message: '订阅状态加载完成！' },
    })

    const status = await siteApi.subscriptionStatus()

    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/site/subscribe/status')
    expect(status).toMatchObject({
      email: 'test@example.com',
      subscribed: true,
      privacyNotice: '仅保存绑定邮箱。',
    })
  })
})
