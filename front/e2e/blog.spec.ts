import { expect, test, type Page, type Request, type Route } from '@playwright/test'

async function openGroup(page: Page, name: string) {
  const mobile = page.getByRole('button', { name: '展开导航' })
  if (await mobile.isVisible()) await mobile.click()
  await page.getByRole('button', { name, exact: true }).click()
}

async function assertNoOverflow(page: Page) {
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth),
  ).toBe(true)
}

test('forest comes first, then scroll reveals the home deck while navigation stays sticky', async ({
  page,
}, info) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  await page.goto('/')
  const greeting = page.getByRole('heading', { name: /欢迎走进\s*这片森林/ })
  await expect(greeting).toBeInViewport()
  await expect(page.getByRole('heading', { name: '林间小径' })).not.toBeInViewport()
  await expect(page.locator('.forest-scene img')).toHaveJSProperty('complete', true)
  await page
    .locator('.greeting')
    .evaluate((element) =>
      Promise.all(element.getAnimations({ subtree: true }).map((animation) => animation.finished)),
    )
  await page.screenshot({ path: info.outputPath('forest-first-screen.png') })
  await page.mouse.wheel(0, 760)
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(500)
  await expect
    .poll(() => page.evaluate(() => document.documentElement.style.getPropertyValue('--scene-shift')))
    .not.toBe('0px')
  await expect(page.locator('.site-header')).toBeInViewport()
  await expect(page.locator('.trail-panel')).toHaveAttribute('data-reveal', 'visible')
  await expect(page.getByRole('heading', { name: '最新手记' })).toBeVisible()
  await expect(page.locator('.post-card')).toHaveCount(3)
  await expect(page.getByRole('heading', { name: '今日，留一点空白。' })).toBeVisible()
  await page
    .locator('.trail-panel')
    .evaluate((element) =>
      Promise.all(element.getAnimations({ subtree: true }).map((animation) => animation.finished)),
    )
  await page.screenshot({ path: info.outputPath('forest-content.png') })
  if (info.project.name === 'desktop-chromium') {
    await expect(page.getByRole('heading', { name: '今日光景' })).toBeVisible()
  } else {
    await expect(page.locator('.left-rail')).toBeHidden()
    await expect(page.locator('.right-rail')).toBeHidden()
  }
  await assertNoOverflow(page)
  expect(errors).toEqual([])
})

test('study navigation, load-more, debounced search, tags, reading and theme persistence', async ({
  page,
}) => {
  await page.goto('/')
  await openGroup(page, '文章')
  await expect(page.locator('#nav-articles').getByRole('link')).toHaveCount(1)
  await page.locator('#nav-articles').getByRole('link', { name: /学习/ }).click()
  await expect(page).toHaveURL(/\/articles\/study$/)
  await expect(page.locator('.post-card')).toHaveCount(2)
  await page.getByRole('button', { name: '加载更多文章' }).click()
  await expect(page.locator('.post-card')).toHaveCount(5)
  const search = page.getByRole('searchbox', { name: '搜索文章' })
  await search.fill('TypeScript')
  await expect(page).toHaveURL(/q=TypeScript/)
  await expect(page.getByRole('heading', { name: '让 TypeScript 成为温柔的提醒' })).toBeVisible()
  await expect(page.locator('.post-card')).toHaveCount(1)
  await search.fill('')
  await expect(page.locator('.post-card')).toHaveCount(2)
  await page.getByRole('button', { name: 'Vue', exact: false }).click()
  await expect(page).toHaveURL(/tag=Vue/)
  await expect(page.locator('.post-card')).toHaveCount(1)
  await page.getByRole('button', { name: '全部标签' }).click()
  await page.getByRole('link', { name: '把 Vue 3 写得再轻盈一点' }).click()
  await expect(page).toHaveURL(/\/posts\/1003$/)
  await expect(page.getByText('一篇用于验证阅读排版的演示文章', { exact: false })).toBeVisible()
  await page.getByRole('button', { name: '切换深色模式' }).click()
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expect(page.getByRole('heading', { name: '把 Vue 3 写得再轻盈一点' }).first()).toBeVisible()
  await assertNoOverflow(page)
})

test('explore menus open dedicated pages without submitting demo content', async ({ page }) => {
  await page.goto('/')
  await mockFriendLinks(page)
  await openGroup(page, '探索')
  const menu = page.locator('#nav-explore')
  await expect(menu.getByRole('link')).toHaveCount(3)
  await page.keyboard.press('Escape')
  await expect(menu).toBeHidden()
  await expect(page.getByRole('button', { name: '探索', exact: true })).toBeFocused()
  await page.getByRole('button', { name: '探索', exact: true }).click()
  await menu.getByRole('link', { name: /^友链/ }).click()
  await expect(page.getByRole('heading', { name: '友链', exact: true })).toBeVisible()
  await expect(page.locator('.marquee-segment img')).toHaveCount(10)
  await page.getByRole('button', { name: '暂停跑马灯' }).click()
  await expect(page.locator('.marquee-track')).toHaveCSS('animation-play-state', 'paused')
  await openGroup(page, '探索')
  await menu.getByRole('link', { name: /^订阅/ }).click()
  await page.getByText('RSS 阅读器', { exact: true }).click()
  await expect(page.getByText('现在还没有可用的 RSS 地址。', { exact: false })).toBeVisible()
  await openGroup(page, '探索')
  await menu.getByRole('link', { name: /^站点评价/ }).click()
  await page.getByRole('radio', { name: '5 分' }).check()
  await page.getByLabel('感受或建议（选填）').fill('喜欢这片树林')
  await page.getByRole('button', { name: '预览评价' }).click()
  await expect(page.getByRole('status')).toContainText('未发送或保存')
  await assertNoOverflow(page)
})

/** 与后端 GetAboutData 契约一致的演示数据 POST JSON body -> {field,information,title[],content[],response} */
const aboutFixtures = {
  me: {
    field: 'me',
    information: '我是这座小站的记录者，一个热衷于记录的普通人。',
    title: ['记录者', '关于本站'],
    content: [
      '暂时没想好怎么写这段......先空住。',
      '我是 Werfy，Noviterra 的独立开发者与维护者，欢迎随时联系我。\nEmail：anyoneuolo@gmail.com / 3489673482@qq.com',
    ],
    response: { status: 200, errcode: 0, message: '数据加载完成！' },
  },
  station: {
    field: 'station',
    information: '这里没有更新频率的承诺，只有认真写下的记录。',
    title: ['用来记录的小站', '本站的真实面貌', '阅读与反馈'],
    content: [
      '这是由 Werfy 独立开发的全栈项目 Noviterra，用来记录经历中的所闻所感。',
      '本站采用前后端分离架构，并使用 Docker 一键部署。',
      '如果你在使用 Noviterra 时遇到了问题，也欢迎随时来 call 我。',
    ],
    response: { status: 200, errcode: 0, message: '数据加载完成！' },
  },
}

function aboutPayloadFor(field: unknown) {
  if (field === 'me') return aboutFixtures.me
  if (field === 'station') return aboutFixtures.station
  return null
}

function respondWithAboutPayload(route: Route, field: unknown) {
  const payload = aboutPayloadFor(field)
  if (!payload) {
    route.fulfill({
      status: 400,
      contentType: 'application/json',
      body: JSON.stringify({
        field: '',
        information: '',
        title: null,
        content: null,
        response: { status: 400, errcode: 1, message: '关于内容分类格式错误！' },
      }),
    })
    return
  }
  route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(payload) })
}

async function mockAboutApi(page: Page, onCall?: (request: Request) => void) {
  await page.route('**/api/site/about', (route) => {
    const request = route.request()
    onCall?.(request)
    if (request.method() !== 'POST') {
      route.fulfill({ status: 405, contentType: 'text/plain', body: '405 method not allowed' })
      return
    }
    respondWithAboutPayload(route, JSON.parse(request.postData() ?? '{}').field)
  })
}
async function mockFriendLinks(page: Page) {
  const names = ['潮汐邮局', '灯下工坊', '月台书房', '云层观测站', '橘子手帐']
  await page.route('**/api/site/friendlink/list', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        friend_links: names.map((name, index) => ({
          link: `https://friend-${index + 1}.example.com/`,
          link_name: name,
          link_logo: `logo${name}`,
          self_information: `演示友链 ${index + 1}`,
        })),
        response: { status: 200, errcode: 0, message: '友链列表获取成功' },
      }),
    }),
  )
}


for (const aboutRoute of [
  { label: '关于我', path: '/about/me', field: 'me' },
  { label: '关于本站', path: '/about/site', field: 'station' },
] as const) {
  test(`${aboutRoute.label} 以 POST 请求体读取关于数据并渲染章节`, async ({ page }, info) => {
    const calls: Request[] = []
    await mockAboutApi(page, (request) => calls.push(request))
    await page.goto('/')
    await openGroup(page, '关于')
    await page
      .locator('#nav-about')
      .getByRole('link', { name: new RegExp('^' + aboutRoute.label) })
      .click()
    await expect(page).toHaveURL(new RegExp(aboutRoute.path + '$'))
    await expect(page.getByRole('heading', { level: 1, name: aboutRoute.label })).toBeVisible()
    await expect(page.locator('.static-intro')).toContainText(aboutFixtures[aboutRoute.field].information)
    for (const title of aboutFixtures[aboutRoute.field].title) {
      await expect(page.getByRole('heading', { level: 2, name: title })).toBeVisible()
    }
    if (aboutRoute.field === 'me') {
      // 后端正文里的单个换行符必须被适配层转成真实分段（Email 行独立于自我介绍段）
      const contact = page.locator('.article-prose p').filter({ hasText: '我是 Werfy' }).first()
      await expect(contact).toBeVisible()
      await expect(contact).not.toContainText('Email：')
      await expect(page.locator('.article-prose p').filter({ hasText: 'Email：' }).first()).toBeVisible()
    }
    expect(calls.length).toBeGreaterThan(0)
    for (const call of calls) {
      expect(call.method()).toBe('POST')
      expect(call.headers()['content-type']).toContain('application/json')
      expect(JSON.parse(call.postData() ?? '{}')).toEqual({ field: aboutRoute.field })
    }
    await assertNoOverflow(page)
    await page.screenshot({ path: info.outputPath('about-' + aboutRoute.field + '.png') })
  })
}

test('关于页面在后端业务失败时展示可重试的错误态', async ({ page }) => {
  let failed = false
  await page.route('**/api/site/about', (route) => {
    if (!failed) {
      failed = true
      route.fulfill({
        status: 400,
        contentType: 'application/json',
        body: JSON.stringify({
          field: '',
          information: '',
          title: null,
          content: null,
          response: { status: 400, errcode: 1, message: '关于内容分类格式错误！' },
        }),
      })
      return
    }
    respondWithAboutPayload(route, 'station')
  })
  await page.goto('/about/site')
  await expect(page.getByRole('heading', { name: '关于的内容暂时打不开' })).toBeVisible()
  await expect(page.getByRole('alert').getByText('关于内容分类格式错误！')).toBeVisible()
  await page.getByRole('button', { name: /重新加载/ }).click()
  await expect(page.getByRole('heading', { level: 2, name: '本站的真实面貌' })).toBeVisible()
})

test('短视口下关于长文仍然完整可读', async ({ page }, info) => {
  test.skip(info.project.name !== 'mobile-chromium', 'Mobile viewport check')
  await mockAboutApi(page)
  await page.goto('/about/site')
  await expect(page.getByRole('heading', { level: 1, name: '关于本站' })).toBeVisible()
  await page.setViewportSize({ width: 390, height: 360 })
  await expect(page.getByRole('heading', { level: 2, name: '阅读与反馈' })).toBeVisible()
  await assertNoOverflow(page)
})

test('reduced-motion keeps all copy available and parks the background and logos', async ({ page }) => {
  await mockFriendLinks(page)
  await mockAboutApi(page)
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await page.getByRole('link', { name: /沿着小径往下走/ }).click()
  await expect(page.getByRole('heading', { name: '林间小径' })).toBeInViewport()
  // reduced-motion 下实现直接不写入变量（空串）或停在 0px，两者都算静止
  expect(['', '0px']).toContain(
    await page.evaluate(() => document.documentElement.style.getPropertyValue('--scene-shift')),
  )
  await page.goto('/explore/friends')
  await expect(page.getByRole('button', { name: '暂停跑马灯' })).toBeHidden()
  await expect(page.locator('.marquee-track')).toHaveCSS('animation-name', 'none')
  await page.goto('/about/site')
  await expect(page.getByRole('heading', { level: 1, name: '关于本站', exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { level: 2, name: '阅读与反馈' })).toBeVisible()
  await assertNoOverflow(page)
})
