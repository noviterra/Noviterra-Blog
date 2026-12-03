import { expect, test, type Page } from '@playwright/test'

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

async function scrollStoryTo(page: Page, chapter: number) {
  await page.locator('.scroll-story').evaluate((track, index) => {
    const stage = track.querySelector<HTMLElement>('.story-stage')!
    const runway = track.querySelector<HTMLElement>('.story-runway')!
    const steps = Number((track as HTMLElement).style.getPropertyValue('--story-steps'))
    const top = track.getBoundingClientRect().top + window.scrollY - parseFloat(getComputedStyle(stage).top)
    window.scrollTo({ top: top + (runway.offsetHeight * index) / steps, behavior: 'instant' })
  }, chapter)
}

for (const route of [
  {
    label: '关于我',
    first: 'morning',
    second: 'desk',
    last: 'coast',
    index: 2,
    image: '/images/desk-notes.svg',
  },
  {
    label: '关于本站',
    first: 'snapshot',
    second: 'intent',
    last: 'next',
    index: 3,
    image: '/images/cloud-house.svg',
  },
]) {
  test(`${route.label} dissolves chapters in both directions and hides completed scenes`, async ({
    page,
  }, info) => {
    await page.goto('/')
    await openGroup(page, '关于')
    await page
      .locator('#nav-about')
      .getByRole('link', { name: new RegExp(`^${route.label}`) })
      .click()
    const story = page.locator('.scroll-story')
    await expect(story).toHaveClass(/is-cinematic/)
    const stage = story.locator('.story-stage')
    await expect(stage.getByRole('heading', { name: route.label, exact: true })).toBeVisible()
    const fit = await stage.evaluate((el) => {
      const bounds = el.getBoundingClientRect()
      const nav = document.querySelector('.site-header')!.getBoundingClientRect()
      return {
        x: bounds.x,
        right: bounds.right,
        width: document.documentElement.clientWidth,
        topGap: bounds.top - nav.bottom,
        bottomGap: window.innerHeight - bounds.bottom,
      }
    })
    expect(fit.x).toBe(0)
    expect(fit.right).toBe(fit.width)
    expect(Math.abs(fit.topGap)).toBeLessThanOrEqual(1)
    expect(Math.abs(fit.bottomGap)).toBeLessThanOrEqual(1)
    const chapter = (id: string) => story.locator(`[data-chapter="${id}"]`)
    const first = chapter(route.first)
    const second = chapter(route.second)
    const last = chapter(route.last)
    await expect(first).toBeInViewport()
    await expect(second).toBeHidden()
    await expect(last).toBeHidden()
    if (route.first === 'snapshot') await expect(first.getByText('示例人数 · 非实时统计')).toBeVisible()

    await scrollStoryTo(page, 0.5)
    await expect(first).toHaveAttribute('data-painted', '')
    await expect(second).toHaveAttribute('data-painted', '')
    const faded = await first.evaluate((el) => {
      const css = getComputedStyle(el)
      return { opacity: Number(css.opacity), blur: Number(css.filter.match(/blur\((.*?)px/)?.[1]) }
    })
    expect(faded.opacity).toBeGreaterThan(0)
    expect(faded.opacity).toBeLessThan(1)
    expect(faded.blur).toBeGreaterThan(0)
    await expect
      .poll(() =>
        stage.evaluate((el) => Number((el as HTMLElement).style.getPropertyValue('--story-progress'))),
      )
      .toBeGreaterThan(0)
    expect(await first.locator('.shot-copy').evaluate((el) => getComputedStyle(el).transform)).not.toBe(
      await first.locator('.shot-image').evaluate((el) => getComputedStyle(el).transform),
    )
    await expect(story.locator('.story-stage')).toHaveCSS('position', 'sticky')

    await scrollStoryTo(page, 1)
    await expect(first).toBeHidden()
    await expect(first).toHaveAttribute('inert', '')
    await expect(second.getByRole('heading')).toBeVisible()
    await expect(second.locator('img')).toHaveAttribute('src', route.image)
    await expect(second).toHaveCSS('opacity', '1')
    await expect(story.getByRole('button', { name: '下一章节' })).toBeInViewport()
    await expect(page.getByRole('button', { name: '回到顶部' })).toHaveCount(0)
    await page.screenshot({ path: info.outputPath('about-narrative.png') })

    await story.getByRole('button', { name: new RegExp(`^第 ${route.index + 1} 章`) }).click()
    await expect(last).toHaveCSS('opacity', '1')
    await expect(second).toBeHidden()
    await expect(last).toBeInViewport()

    // Reversing through the same range uses the same blur/opacity frames, not a second animation.
    await scrollStoryTo(page, 0.5)
    await expect(first).toHaveAttribute('data-painted', '')
    await expect(second).toHaveAttribute('data-painted', '')
    await expect(last).toBeHidden()
    await scrollStoryTo(page, 0)
    await expect(first.getByRole('heading')).toBeVisible()
    await expect(second).toBeHidden()
    await expect
      .poll(() =>
        stage.evaluate((el) => Number((el as HTMLElement).style.getPropertyValue('--story-progress'))),
      )
      .toBe(0)
    await assertNoOverflow(page)
  })
}

test('short viewport switches to normal flow so tall chapters always fit', async ({ page }, info) => {
  test.skip(info.project.name !== 'mobile-chromium', 'Mobile viewport check')
  await page.goto('/about/site')
  const story = page.locator('.scroll-story')
  await expect(story).toHaveClass(/is-cinematic/)
  await page.setViewportSize({ width: 390, height: 360 })
  await expect(story).not.toHaveClass(/is-cinematic/)
  await expect(story.getByRole('heading', { name: '小站一览' })).toBeVisible()
  await expect(story.getByRole('heading', { name: '它会怎样长大？' })).toBeVisible()
})

test('reduced-motion keeps all copy available and parks the background and logos', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await page.getByRole('link', { name: /沿着小径往下走/ }).click()
  await expect(page.getByRole('heading', { name: '林间小径' })).toBeInViewport()
  expect(await page.evaluate(() => document.documentElement.style.getPropertyValue('--scene-shift'))).toBe(
    '0px',
  )
  await page.goto('/explore/friends')
  await expect(page.getByRole('button', { name: '暂停跑马灯' })).toBeHidden()
  await expect(page.locator('.marquee-track')).toHaveCSS('animation-name', 'none')
  await page.goto('/about/site')
  await expect(page.locator('.scroll-story')).not.toHaveClass(/is-cinematic/)
  await expect(page.getByRole('heading', { name: '小站一览' })).toBeVisible()
  await expect(page.getByRole('heading', { name: '它会怎样长大？' })).toBeVisible()
  await assertNoOverflow(page)
})
