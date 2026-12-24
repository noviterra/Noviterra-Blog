import { createApp, type App } from 'vue'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ManageView from '@/views/ManageView.vue'
import { tokenVault } from '@/services/backend'

let app: App<Element> | undefined

afterEach(() => {
  app?.unmount()
  tokenVault.clear()
  vi.unstubAllGlobals()
  document.body.replaceChildren()
})

describe('dashboard totals', () => {
  it('shows the server article and user totals on first entering the dashboard', async () => {
    tokenVault.set({ accessToken: 'test-access', refreshToken: 'test-refresh' })
    let articleTotal = 42
    let memberTotal = 31
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        const path = url.split('?')[0]
        const response = { status: 200, errcode: 0, message: 'OK' }
        const payload = {
          '/api/user/info': { info: { id: '123456', Role: 2, username: '测试站主' } },
          '/api/site/dashboard/home': {},
          '/api/article/list': { articles_list: [], total_count: articleTotal },
          '/api/user/batchinfo': { users: [], total: memberTotal },
          '/api/site/friendlink/admin/list': { friend_links: [] },
          '/api/comment/admin/comments': { comments: [], total_count: 0 },
          '/api/notice/message/admin/list': { notices: [], total: 0 },
          '/api/agent/status': { enabled: false, configured: false },
        }[path!]
        if (!payload) throw new Error('unexpected request: ' + url)
        return { ok: true, status: 200, text: async () => JSON.stringify({ ...payload, response }) }
      }),
    )
    const host = document.createElement('div')
    document.body.append(host)
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/', component: { template: '<div />' } }],
    })
    await router.push('/')
    app = createApp(ManageView).use(createPinia()).use(router)
    app.mount(host)

    function button(label: string) {
      return [...host.querySelectorAll<HTMLButtonElement>('.dashboard-nav button')].find((el) =>
        el.textContent?.trim().startsWith(label),
      )
    }

    await vi.waitFor(() => {
      expect(button('文章管理')?.querySelector('.nav-count')?.textContent).toBe('42')
      expect(button('用户管理')?.querySelector('.nav-count')?.textContent).toBe('31')
      expect(button('AI 助手')?.querySelector('.nav-count')).toBeNull()
    })
    articleTotal = 0
    button('文章管理')?.click()
    await vi.waitFor(() => expect(button('文章管理')?.querySelector('.nav-count')?.textContent).toBe('0'))
    memberTotal = 35
    button('用户管理')?.click()
    await vi.waitFor(() => expect(button('用户管理')?.querySelector('.nav-count')?.textContent).toBe('35'))
  })
})
