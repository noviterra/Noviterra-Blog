import { expect, test, type Page, type Request, type Route } from '@playwright/test'

async function assertNoOverflow(page: Page) {
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth),
  ).toBe(true)
}

test('首页直接进入内容，全局封面图固定在白板之下', async ({ page }, info) => {
  const errors: string[] = []
  page.on('pageerror', (error) => errors.push(error.message))
  await page.goto('/')
  // 全屏开场与林间小径都已删除，进入首页看到的就是内容本身
  await expect(page.getByRole('heading', { name: '最新手记' })).toBeInViewport()
  await expect(page.getByRole('heading', { name: '林间小径' })).toHaveCount(0)
  await expect(page.getByRole('heading', { name: '你好，' })).toHaveCount(0)
  await expect(page.locator('.post-card')).toHaveCount(3)
  await expect(page.locator('.post-author img')).toHaveCount(3)
  await expect(page.locator('.site-header')).toBeInViewport()

  // 底层封面图 + 上层半透明白板，两层都固定在视口上，不随滚轮移动
  const layers = await page.evaluate(() => ({
    cover: getComputedStyle(document.body, '::before').backgroundImage,
    coverPosition: getComputedStyle(document.body, '::before').position,
    board: getComputedStyle(document.body, '::after').backgroundColor,
  }))
  expect(layers.cover).toContain('default.jpg')
  expect(layers.coverPosition).toBe('fixed')
  expect(layers.board).not.toBe('rgba(0, 0, 0, 0)')

  // 公告一次只流动一条，当前条完整走完后才切入下一条
  await expect(page.locator('.notice-marquee .marquee-window .notice-item')).toHaveCount(1)
  const marquee = await page.evaluate(() => {
    const track = document.querySelector('.notice-marquee .notice-flow-track')
    const item = document.querySelector('.notice-marquee .marquee-window .notice-item')
    const host = document.querySelector('.notice-marquee .marquee-window')
    if (!track || !item || !host) return null
    return {
      items: document.querySelectorAll('.notice-marquee .marquee-window .notice-item').length,
      item: item.getBoundingClientRect().width,
      host: host.getBoundingClientRect().width,
      playState: getComputedStyle(track).animationPlayState,
      animationName: getComputedStyle(track).animationName,
      transform: getComputedStyle(track).transform,
      text: item.textContent || '',
    }
  })
  expect(marquee).not.toBeNull()
  if (marquee) {
    expect(marquee.items).toBe(1)
    expect(marquee.item).toBeGreaterThan(0)
    expect(marquee.host).toBeGreaterThan(0)
    expect(marquee.animationName).toContain('notice-flow')
    expect(marquee.playState).toBe('running')
    expect(marquee.text).not.toContain('- 慢慢逛')
    await page.waitForTimeout(500)
    const moved = await page.evaluate(
      () => getComputedStyle(document.querySelector('.notice-marquee .notice-flow-track')!).transform,
    )
    expect(moved).not.toBe(marquee.transform)
  }

  await page.locator('.doorway-grid').scrollIntoViewIfNeeded()
  await expect(page.locator('.doorway-grid')).toHaveAttribute('data-reveal', 'visible')
  await expect(page.getByRole('heading', { name: '今日，留一点空白。' })).toBeVisible()
  await expect(page.getByRole('link', { name: /去和助手聊聊/ })).toBeVisible()
  await expect(
    page
      .locator('.doorway-card')
      .nth(1)
      .getByRole('link', { name: /给站点留言/ }),
  ).toHaveAttribute('href', '/explore/feedback')
  await expect(page.getByRole('link', { name: '归档' })).toHaveCount(0)
  await expect(page.getByRole('link', { name: /看看关于本站/ })).toBeVisible()
  await page.screenshot({ path: info.outputPath('home-deck.png') })
  if (info.project.name === 'desktop-chromium') {
    await expect(page.getByRole('heading', { name: '今日光景' })).toBeVisible()
    // 装饰性小板子与标题上下方的说明文字都不再出现
    await expect(page.getByText('把今天过成喜欢的样子')).toHaveCount(0)
    await expect(page.getByText('认真生活，温柔记录。')).toHaveCount(0)
    await expect(page.getByText('保持好奇，')).toHaveCount(0)
    await expect(page.getByText('一隅天地，万物可爱。')).toHaveCount(0)
    await expect(page.locator('.left-rail').getByRole('link', { name: /^留言/ })).toBeVisible()
    await expect(page.locator('.left-rail').getByRole('link', { name: /AI 助手/ })).toBeVisible()
    await expect(page.locator('.left-rail').getByRole('link', { name: /^友链/ })).toBeVisible()
  } else {
    await expect(page.locator('.left-rail')).toBeHidden()
    await expect(page.locator('.right-rail')).toBeHidden()
  }
  await assertNoOverflow(page)
  expect(errors).toEqual([])
})

test('旧归档地址定位到首页，时间轴支持双向滚动且不撑宽页面', async ({ page }, info) => {
  await page.goto('/archive')
  await expect(page).toHaveURL(/\/#archive$/)
  const timeline = page.getByRole('region', { name: '文章归档时间轴' })
  await expect(timeline).toBeInViewport()
  await expect(timeline.locator('li')).toHaveCount(14)
  await expect(timeline.locator('li').first()).toContainText('发布')
  const times = await timeline
    .locator('time')
    .evaluateAll((elements) => elements.map((element) => Date.parse((element as HTMLTimeElement).dateTime)))
  expect(times).toEqual([...times].sort((a, b) => a - b))
  await timeline.hover()
  await page.mouse.wheel(0, 250)
  await expect.poll(() => timeline.evaluate((el) => el.scrollLeft)).toBeGreaterThan(0)
  await page.mouse.wheel(0, -250)
  await expect.poll(() => timeline.evaluate((el) => el.scrollLeft)).toBe(0)
  const scrollbar = page.getByRole('slider', { name: '拖动查看归档' })
  await expect(scrollbar).toBeVisible()
  await scrollbar.focus()
  await scrollbar.press('End')
  await expect.poll(() => timeline.evaluate((el) => el.scrollLeft)).toBeGreaterThan(0)
  await scrollbar.press('Home')
  await expect.poll(() => timeline.evaluate((el) => el.scrollLeft)).toBe(0)
  const box = (await scrollbar.boundingBox())!
  const thumbFraction = await scrollbar.evaluate(
    (el) => parseFloat(getComputedStyle(el).getPropertyValue('--thumb-width')) / 100,
  )
  await page.mouse.move(box.x + (box.width * thumbFraction) / 2, box.y + box.height / 2)
  await page.mouse.down()
  await page.mouse.move(box.x + box.width * 0.8, box.y + box.height / 2, { steps: 8 })
  await page.mouse.up()
  await expect.poll(() => timeline.evaluate((el) => el.scrollLeft)).toBeGreaterThan(0)
  await scrollbar.press('Home')
  await expect.poll(() => timeline.evaluate((el) => el.scrollLeft)).toBe(0)
  await assertNoOverflow(page)
  await page.locator('#archive').screenshot({ path: info.outputPath('archive.png') })
})

test('公告详情在当前页居中弹窗展示，并保留正文换行与列表格式', async ({ page }, info) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: '最新手记' })).toBeVisible()

  const trigger = page.getByRole('button', { name: '查看详情' })
  await trigger.click()
  await expect(page).toHaveURL(/\/$/)
  await expect.poll(() => page.context().pages().length).toBe(1)

  const dialog = page.getByRole('dialog', { name: '全部公告' })
  await expect(dialog).toBeVisible()
  await expect(page.getByRole('heading', { name: '最新手记' })).toBeVisible()
  await expect(dialog.getByRole('heading', { name: '很高兴遇见你' })).toBeVisible()
  await expect(dialog.getByRole('navigation', { name: '公告分页' })).toContainText('第 1 / 1 页 · 共 1 条')
  await expect(dialog.getByText('Noviterra', { exact: false })).toBeVisible()
  await expect(dialog.locator('.article-prose')).toContainText('当前为独立演示模式')
  await expect(dialog.locator('.article-prose li')).toHaveCount(2)
  await expect(dialog.locator('.article-prose li').first()).toHaveText('慢慢逛，看看文章')

  const size = await page.evaluate(() => {
    const element = document.querySelector<HTMLElement>('.notice-detail-dialog')
    if (!element) return null
    const rect = element.getBoundingClientRect()
    return { width: rect.width, height: rect.height, viewportWidth: innerWidth, viewportHeight: innerHeight }
  })
  expect(size).not.toBeNull()
  if (size) {
    if (info.project.name === 'desktop-chromium') {
      expect(size.width).toBeLessThan(size.viewportWidth * 0.75)
    } else {
      expect(size.width).toBeLessThanOrEqual(size.viewportWidth - 20)
    }
    expect(size.height).toBeLessThan(size.viewportHeight * 0.85)
  }
  await page.screenshot({ path: info.outputPath('notice-details-open.png') })

  await page.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
  await expect(trigger).toBeFocused()

  await trigger.click()
  await expect(dialog).toBeVisible()
  await page.locator('.notice-modal-backdrop').click({ position: { x: 5, y: 5 } })
  await expect(dialog).toHaveCount(0)
  await assertNoOverflow(page)
  await page.screenshot({ path: info.outputPath('notice-details.png') })
})

test('study navigation, debounced search, tags, reading and theme persistence', async ({ page }, info) => {
  await page.goto('/')
  if (info.project.name === 'mobile-chromium') await page.getByRole('button', { name: '展开导航' }).click()
  await page.getByRole('link', { name: '文章', exact: true }).first().click()
  await expect(page).toHaveURL(/\/articles\/study$/)
  await expect(page.locator('.post-card')).toHaveCount(14)
  const search = page.getByRole('searchbox', { name: '搜索文章' })
  await search.fill('TypeScript')
  await expect(page).toHaveURL(/q=TypeScript/)
  await expect(page.getByRole('heading', { name: '让 TypeScript 成为温柔的提醒' })).toBeVisible()
  await expect(page.locator('.post-card')).toHaveCount(1)
  await search.fill('')
  await expect(page.locator('.post-card')).toHaveCount(14)
  await expect(search).toHaveJSProperty('spellcheck', false)
  const tags = page.locator('.tag-filter button')
  const labels = await tags.allTextContents()
  await page.getByRole('button', { name: 'Vue', exact: true }).click()
  await expect(page.locator('.post-card')).toHaveCount(1)
  await expect(tags).toHaveText(labels)
  await expect(page).toHaveURL(/tag=Vue/)
  await expect(page.getByRole('button', { name: 'Vue', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await page.getByRole('button', { name: 'TypeScript', exact: true }).click()
  await expect(page.locator('.post-card')).toHaveCount(1)
  await expect(page.locator('.post-card')).toContainText('TypeScript')
  await expect(tags).toHaveText(labels)
  await page.getByRole('button', { name: '全部标签' }).click()
  await page.getByRole('link', { name: '把 Vue 3 写得再轻盈一点' }).click()
  await expect(page).toHaveURL(/\/posts\/1003\?from=articles$/)
  await expect(page.getByText('一篇用于验证阅读排版的演示文章', { exact: false })).toBeVisible()
  await page.getByRole('button', { name: '切换深色模式' }).click()
  await page.reload()
  await expect(page.locator('html')).toHaveClass(/dark/)
  await expect(page.getByRole('heading', { name: '把 Vue 3 写得再轻盈一点' }).first()).toBeVisible()
  await assertNoOverflow(page)
})

test('首页文章入口在当前标签页打开正文', async ({ page }) => {
  await page.goto('/')
  const card = page.locator('.post-card').first()
  const title = card.getByRole('heading').getByRole('link')
  for (const link of [card.locator('.post-cover-link'), title, card.locator('.post-footer a')]) {
    await expect(link).not.toHaveAttribute('target', '_blank')
  }
  await title.click()
  await expect(page).toHaveURL(/\/posts\/\d+\?from=home$/)
  await page.getByRole('link', { name: '返回首页' }).click()
  await expect(page).toHaveURL(/\/$/)
})

test('作者推荐按标签排序，翻页后在当前标签页打开文章', async ({ page }) => {
  await page.route('**/api/user/profile/demo', (route) =>
    route.fulfill({ json: { info: { id: 'demo', username: '演示作者', role: 2 } } }),
  )
  await page.goto('/posts/1003')
  await expect(page.getByRole('link', { name: '进入作者主页' })).toHaveAttribute('href', '/author/demo')
  const reading = page.getByRole('region', { name: '猜你想读' })
  await expect(reading.getByRole('link')).toHaveCount(10)
  await expect(reading.getByRole('link').first()).toHaveText('[学习]从一个按钮开始，认真对待体验')
  await expect(reading.locator('a[href="/posts/1003"]')).toHaveCount(0)
  await reading.getByRole('button', { name: '下一页' }).click()
  await expect(reading.getByRole('link')).toHaveCount(3)
  await expect(reading.locator('.rank').first()).toHaveText('11')
  const article = reading.getByRole('link').first()
  const href = await article.getAttribute('href')
  await article.click()
  await expect(page).toHaveURL(href!)
  await expect(page.locator('.reading-card')).toBeVisible()
  await assertNoOverflow(page)
})

test('从正文和作者卡片进入主页，刷新后仍能返回原文', async ({ page }) => {
  const post = '/posts/1003?from=home'
  await page.goto(post)
  for (const link of [page.locator('.author-name'), page.getByRole('link', { name: '进入作者主页' })]) {
    await link.click()
    await expect(page).toHaveURL('/author/demo')
    await page.reload()
    await page.getByRole('button', { name: '返回文章', exact: true }).click()
    await expect(page).toHaveURL(post)
    await expect(page.getByRole('link', { name: '返回首页' })).toBeVisible()
  }
})

test('从关于本站查看站主后可返回，直接访问主页可回到首页', async ({ page }) => {
  await page.route('**/api/user/host', (route) => route.fulfill({ json: { host_id: 'demo' } }))
  await page.goto('/about/site')
  await page.getByRole('link', { name: '查看站主主页' }).click()
  await page.getByRole('button', { name: '返回关于本站' }).click()
  await expect(page).toHaveURL('/about/site')
  await page.goto('/author/demo')
  await page.getByRole('button', { name: '返回首页' }).click()
  await expect(page).toHaveURL('/')
})

test('阅读到当前章节时展开目录并允许点击子标题', async ({ page }, info) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/posts/1003')
  const toc = page.getByRole('navigation', { name: '文章标题导航' })
  await expect(toc.locator('.level-1')).toHaveCount(1)
  await expect(toc.locator('.level-2')).toHaveCount(0)
  await toc.locator('.level-1').click()
  await expect(toc.locator('.level-2')).toHaveCount(3)
  if (info.project.name === 'desktop-chromium') {
    await toc.getByRole('link', { name: '一点点灵感' }).click()
  } else {
    await page.locator('#article-heading-3').evaluate((el) => el.scrollIntoView({ block: 'start' }))
  }
  await expect(toc.getByRole('link', { name: '一点点灵感' })).toHaveAttribute('aria-current', 'location')
  await page.evaluate(() => window.scrollTo(0, 0))
  await expect(toc.locator('.level-2')).toHaveCount(0)
})

test('友链跑马灯不再暂停，点击友链先播出发动画再驶向小岛', async ({ page, context }) => {
  await mockFriendLinks(page)
  await context.route('https://friend-1.example.com/**', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'text/html',
      body: '<!doctype html><title>neighbor</title><h1>邻居的小岛</h1>',
    }),
  )
  await page.goto('/explore/friends')
  await expect(page.getByRole('heading', { level: 1, name: '远方的来客' })).toBeVisible()
  await expect(page.getByText('5 个链接')).toBeVisible()
  await expect(page.getByRole('heading', { name: '友情链接', exact: true })).toHaveCount(0)
  await expect(page.getByText('这些是通过审核的友情链接')).toHaveCount(0)
  await expect(page.locator('.marquee-segment img')).toHaveCount(10)
  await expect(page.getByRole('button', { name: '暂停跑马灯' })).toHaveCount(0)
  const track = page.locator('.marquee-card .marquee-track')
  await expect(track).toHaveCSS('animation-play-state', 'running')
  const before = await track.evaluate((element) => getComputedStyle(element).transform)
  await page.waitForTimeout(600)
  expect(await track.evaluate((element) => getComputedStyle(element).transform)).not.toBe(before)

  const popupPromise = context.waitForEvent('page')
  await page.locator('.friend-list a').first().click()
  const popup = await popupPromise
  await expect(popup).toHaveURL(/\/jump\.html\?/)
  await expect(popup.getByRole('heading', { name: '即将进入一个新的小道' })).toBeVisible()
  await expect(popup.getByText('潮汐邮局')).toBeVisible()
  await popup.waitForURL('https://friend-1.example.com/**', { timeout: 10_000 })

  await page.goto('/explore/feedback')
  await expect(page.getByRole('heading', { level: 1, name: '和这座小站说说话' })).toBeVisible()
  await expect(page.getByRole('heading', { level: 2, name: '站点留言板' })).toBeVisible()
  await expect(page.getByText('这里不是打分')).toHaveCount(0)
  await page.goto('/articles/study')
  await expect(page.getByRole('heading', { level: 1, name: '学习札记' })).toBeVisible()
  await expect(page.getByText('写给未来自己的学习札记')).toHaveCount(0)
  await assertNoOverflow(page)
})

test('友链申请在当前页面打开，登录用户可从弹窗提交', async ({ page, context }) => {
  await mockFriendLinks(page)
  await page.addInitScript(() => {
    localStorage.setItem(
      'noviterra:session',
      JSON.stringify({ accessToken: 'demo-access', refreshToken: 'demo-refresh' }),
    )
  })
  await page.route('**/api/user/info', (route) =>
    route.fulfill({
      json: { info: { id: 'reader01', role: 0, username: '访客', email: 'reader@example.com' } },
    }),
  )
  await page.route('**/api/file/upload/image', (route) =>
    route.fulfill({ json: { file_name: 'friend-logo.jpg' } }),
  )
  await page.route('**/api/site/friendlink/apply', (route) =>
    route.fulfill({ json: { response: { status: 200, errcode: 0, message: '友链申请已提交' } } }),
  )

  await page.goto('/explore/friends')
  const trigger = page.getByRole('button', { name: '申请交互友链' })
  const dialog = page.getByRole('dialog', { name: '申请交换友链' })
  await expect(dialog).toBeHidden()
  await trigger.click()
  await expect(dialog).toBeVisible()
  await expect(page).toHaveURL(/\/explore\/friends$/)
  expect(context.pages()).toHaveLength(1)
  await expect(dialog.getByText('Noviterra', { exact: true })).toBeVisible()
  await expect(dialog.getByRole('link', { name: 'https://noviterra.top', exact: true })).toBeVisible()
  await expect(dialog.getByRole('link', { name: /noviterra_default_logo\.jpg/ })).toHaveAttribute(
    'href',
    'https://noviterra.top/static/friendlink/noviterra_default_logo.jpg',
  )
  await expect(dialog.getByText('go go go')).toBeVisible()
  await expect(dialog.getByText('需要登录；申请会保存', { exact: false })).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  await expect(trigger).toBeFocused()
  await trigger.click()
  await dialog.getByLabel('站点名称').fill('演示小站')
  await dialog.getByLabel('站点地址').fill('https://reader.example.com')
  await dialog.getByLabel('站点简介').fill('演示站点简介')
  await dialog.locator('input[type="file"]').setInputFiles('public/favicon.svg')
  await expect(dialog.getByRole('alert')).toContainText('网站 Logo 仅支持')
  await dialog.locator('input[type="file"]').setInputFiles({
    name: 'logo.jpg',
    mimeType: 'image/jpeg',
    buffer: Buffer.from('demo image'),
  })
  await expect(dialog.getByLabel('联系邮箱')).toHaveValue('reader@example.com')
  const request = page.waitForRequest('**/api/site/friendlink/apply')
  await dialog.getByRole('button', { name: '提交友链申请' }).click()
  expect((await request).postDataJSON()).toEqual({
    link: 'https://reader.example.com',
    link_name: '演示小站',
    self_information: '演示站点简介',
    email: 'reader@example.com',
    link_logo: 'friend-logo.jpg',
  })
  await expect(dialog).toBeHidden()
  await expect(page.getByText('友链申请已提交')).toBeVisible()
  await assertNoOverflow(page)
})

test('留言和回复的头像进入公开主页，每次点击刷新资料', async ({ page }) => {
  let profileRequests = 0
  const rootComment = {
    comment_id: 42,
    speaker_id: 'reader01',
    speaker_name: '来访读者',
    speaker_avatar: '',
    content: '留下了一条留言',
    speak_time: 1797578327,
  }
  await page.route('**/api/comment/comment/top', (route) =>
    route.fulfill({ json: { comments: [{ ...rootComment, count: 1 }] } }),
  )
  await page.route('**/api/comment/comment/tree', (route) =>
    route.fulfill({
      json: {
        comments: [
          { ...rootComment, comment_id: 43, parent_id: 42, speaker_id: 'writer02', speaker_name: '回复作者' },
        ],
      },
    }),
  )
  await page.route(/\/api\/user\/profile\/(reader01|writer02)$/, (route) => {
    const id = new URL(route.request().url()).pathname.split('/').at(-1)
    if (id === 'reader01') profileRequests += 1
    return route.fulfill({
      json: {
        info: {
          id,
          username: id === 'reader01' ? '来访读者' : '回复作者',
          role: id === 'reader01' ? 1 : 0,
          self_introduction: id === 'reader01' ? `公开简介第 ${profileRequests} 版` : '回复作者的简介',
        },
      },
    })
  })
  await page.route(/\/api\/article\/list\/(publish|like)\?/, (route) => {
    const url = new URL(route.request().url())
    const kind = url.searchParams.get('fields')
    const title = kind === 'like' ? '点赞的手记' : kind === 'collect' ? '收藏的手记' : '发布的手记'
    return route.fulfill({
      json: {
        articles_list: [{ article_id: 1003, title, cover: '', information: '', created_at: 1797578327 }],
        total_count: 1,
      },
    })
  })

  await page.goto('/explore/feedback')
  const avatar = page.getByRole('link', { name: '查看 来访读者 的个人主页' })
  await avatar.click()
  await expect(page).toHaveURL(/\/author\/reader01$/)
  await expect(page.getByRole('heading', { name: '来访读者', exact: true })).toBeVisible()
  await expect(page.getByText('公开简介第 1 版')).toBeVisible()
  await expect(page.locator('.author-hero .role-badge')).toHaveText('管理员')
  await expect(page.getByRole('link', { name: '发布的手记' })).toBeVisible()
  await page.getByRole('tab', { name: '点赞的文章' }).click()
  await expect(page.getByRole('link', { name: '点赞的手记' })).toBeVisible()
  await page.getByRole('tab', { name: '收藏的文章' }).click()
  await expect(page.getByRole('link', { name: '收藏的手记' })).toBeVisible()
  await page.getByRole('button', { name: '返回站点评论区' }).click()
  await expect(avatar).toBeInViewport()
  await avatar.click()
  await expect(page.getByText('公开简介第 2 版')).toBeVisible()
  await expect(page.getByRole('tab', { name: '发布的文章' })).toHaveAttribute('aria-selected', 'true')
  await page.goBack()
  await page.getByRole('button', { name: '展开 1 条回复' }).click()
  await page.getByRole('link', { name: '查看 回复作者 的个人主页' }).click()
  await expect(page).toHaveURL(/\/author\/writer02$/)
  await expect(page.getByText('回复作者的简介')).toBeVisible()
  await page.getByRole('button', { name: '返回站点评论区' }).click()
  await expect(page.getByRole('link', { name: '查看 回复作者 的个人主页' })).toBeInViewport()
  await assertNoOverflow(page)
})

/** 与后端 GetAboutData 契约一致的演示数据 POST JSON body -> {field,information,title[],content[],response} */
const aboutFixtures = {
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

test('点击关于本站直接进入关于本站并以 POST 请求体读取数据', async ({ page }, info) => {
  const calls: Request[] = []
  await mockAboutApi(page, (request) => calls.push(request))
  await page.goto('/')
  if (info.project.name === 'mobile-chromium') await page.getByRole('button', { name: '展开导航' }).click()
  await page.getByRole('link', { name: '关于本站', exact: true }).click()
  await expect(page).toHaveURL(/\/about\/site$/)
  await expect(page.getByRole('heading', { level: 1, name: '关于本站', exact: true })).toBeVisible()
  await expect(page.locator('.static-intro')).toContainText(aboutFixtures.station.information)
  for (const title of aboutFixtures.station.title) {
    await expect(page.getByRole('heading', { level: 2, name: title })).toBeVisible()
  }
  expect(calls.length).toBeGreaterThan(0)
  for (const call of calls) {
    expect(call.method()).toBe('POST')
    expect(call.headers()['content-type']).toContain('application/json')
    expect(JSON.parse(call.postData() ?? '{}')).toEqual({ field: 'station' })
  }
  await assertNoOverflow(page)
  await page.screenshot({ path: info.outputPath('about-station.png') })
})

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

test('reduced-motion keeps all copy available and parks both marquees', async ({ page }) => {
  await mockFriendLinks(page)
  await mockAboutApi(page)
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  // 不再有需要滚动触发的开场，所有文案直接可读
  await expect(page.getByRole('heading', { name: '最新手记' })).toBeVisible()
  await expect(page.getByRole('heading', { name: '今日，留一点空白。' })).toBeVisible()
  await expect(page.locator('.notice-marquee .notice-flow-track')).toHaveCSS('animation-name', 'none')
  await expect(page.locator('.notice-marquee .reduced-notice-list')).toBeVisible()
  await page.goto('/explore/friends')
  await expect(page.getByRole('button', { name: '暂停跑马灯' })).toHaveCount(0)
  await expect(page.locator('.marquee-card .marquee-track')).toHaveCSS('animation-name', 'none')
  await page.goto('/about/site')
  await expect(page.getByRole('heading', { level: 1, name: '关于本站', exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { level: 2, name: '阅读与反馈' })).toBeVisible()
  await assertNoOverflow(page)
})
