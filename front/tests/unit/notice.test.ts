import { describe, expect, it, vi } from 'vitest'
import { createApp, nextTick } from 'vue'
import NoticeStrip from '@/components/home/NoticeStrip.vue'
import { repository } from '@/services/repository'
import { plainNoticeText } from '@/utils/notice'

it('limits the marquee to three notices and shows full bodies across detail pages', async () => {
  const notices = Array.from({ length: 7 }, (_, index) => ({
    title: '公告' + index,
    publisher: '站长',
    publishedAt: Date.UTC(2026, 11, 7 - index),
    message: '**完整正文' + index + '**',
  }))
  const fetchPage = vi.spyOn(repository, 'getNotices').mockImplementation(async (page, size) => ({
    items: notices.slice((page - 1) * size, page * size),
    totalCount: notices.length,
  }))
  const host = document.createElement('div')
  document.body.append(host)
  const app = createApp(NoticeStrip)
  const flush = async () => {
    await Promise.resolve()
    await nextTick()
  }
  try {
    app.mount(host)
    await flush()
    expect(fetchPage).toHaveBeenCalledWith(1, 3, expect.any(AbortSignal))
    expect(host.querySelectorAll('.reduced-notice-list .notice-item')).toHaveLength(3)
    host.querySelector<HTMLButtonElement>('.notice-details-trigger')!.click()
    await flush()
    const dialog = document.querySelector('[role="dialog"]')!
    expect(dialog.querySelectorAll('.article-prose strong')).toHaveLength(5)
    const next = dialog.querySelector<HTMLButtonElement>('.notice-pager button:last-child')!
    next.click()
    await flush()
    expect(fetchPage).toHaveBeenLastCalledWith(2, 5, expect.any(AbortSignal))
    expect([...dialog.querySelectorAll('.article-prose strong')].map((el) => el.textContent)).toEqual([
      '完整正文5',
      '完整正文6',
    ])
    expect(next.disabled).toBe(true)
  } finally {
    app.unmount()
    host.remove()
    fetchPage.mockRestore()
  }
})

describe('notice marquee text', () => {
  it('turns paragraph breaks and dash lists into one readable line', () => {
    expect(plainNoticeText('第一段\n\n- 列表一\n- 列表二\n\n结尾')).toBe('第一段 列表一 列表二 结尾')
  })

  it('keeps ordinary hyphenated text intact', () => {
    expect(plainNoticeText('状态：on-line')).toBe('状态：on-line')
  })

  it('removes Markdown controls from formatted notice summaries', () => {
    expect(plainNoticeText('## **通知**\n\n1. [查看详情](https://example.com)')).toBe('通知 查看详情')
  })
})
