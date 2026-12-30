import { createPinia } from 'pinia'
import { createApp, type App } from 'vue'
import { RouterView } from 'vue-router'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { router } from '@/router'
import { demoRepository } from '@/data/demo'
import { commentApi } from '@/services/api'
import { repository } from '@/services/repository'

let app: App
let host: HTMLElement

beforeEach(() => {
  vi.stubGlobal('scrollTo', vi.fn())
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')))
  host = document.createElement('div')
  document.body.append(host)
  app = createApp(RouterView).use(createPinia())
})

afterEach(() => {
  app.unmount()
  host.remove()
  vi.unstubAllGlobals()
})

it.each([
  ['/', '首页'],
  ['/articles/study?q=Vue&tag=Vue', '文章列表'],
  ['/explore/feedback', '留言'],
  ['/explore/assistant', 'AI 助手'],
  ['/about/site', '关于本站'],
  ['/explore/friends', '友链'],
  ['/author/other', '个人主页'],
])('从 %s 进入个人主页时显示对应的返回按钮', async (source, label) => {
  await router.push(source)
  await router.push('/author/me')
  app.use(router).mount(host)
  expect(host.querySelector('.back-link')?.textContent?.trim()).toBe('返回' + label)
})

it('从文章评论头像进入个人主页，返回后定位到原评论', async () => {
  const source = '/posts/1003?from=articles'
  vi.spyOn(repository, 'getPost').mockImplementation(demoRepository.getPost)
  vi.spyOn(commentApi, 'top').mockResolvedValue([
    {
      id: '42',
      parentId: '0',
      name: '读者',
      speakerId: 'reader',
      avatar: '',
      content: '留言',
      publishedAt: 1,
    },
  ])
  const scroll = vi.fn()
  const original = Element.prototype.scrollIntoView
  Element.prototype.scrollIntoView = scroll
  try {
    await router.push(source)
    app.use(router).mount(host)
    const avatar = () => host.querySelector<HTMLAnchorElement>('#comment-42')
    await vi.waitFor(() => expect(avatar()).toBeTruthy())
    avatar()!.click()
    const back = () => host.querySelector<HTMLButtonElement>('.author-page .back-link')
    await vi.waitFor(() => expect(back()?.textContent?.trim()).toBe('返回文章评论区'))
    back()!.click()
    await vi.waitFor(() => expect(scroll).toHaveBeenCalled())
    expect(router.currentRoute.value.fullPath).toBe(source)
    expect(scroll.mock.contexts[0]).toBe(avatar())
  } finally {
    Element.prototype.scrollIntoView = original
  }
})
