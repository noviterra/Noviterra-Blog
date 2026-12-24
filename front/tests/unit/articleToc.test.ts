import { createApp, nextTick, type App } from 'vue'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ArticleToc from '@/components/posts/ArticleToc.vue'
import { useReadingStore } from '@/stores/reading'

let app: App<Element> | undefined

afterEach(() => {
  app?.unmount()
  document.body.replaceChildren()
})

describe('article table of contents', () => {
  it('expands only the active branch and closes it when scrolling into another section', async () => {
    const host = document.createElement('div')
    document.body.append(host)
    const pinia = createPinia()
    app = createApp(ArticleToc).use(pinia)
    const reading = useReadingStore(pinia)
    reading.setArticle(
      '目录测试',
      [
        '# 第一章',
        '## 第一节',
        '### 第一小节',
        '## 第二节',
        '### 第二小节',
        '# 第二章',
        '## 第三节',
        '### 第三小节',
      ].join('\n\n'),
    )
    const tops = reading.headings.map((_, index) => 500 + index * 300)
    for (const [index, heading] of reading.headings.entries()) {
      const el = document.createElement('h' + heading.level)
      el.id = heading.id
      el.getBoundingClientRect = () => ({ top: tops[index]! }) as DOMRect
      document.body.append(el)
    }
    app.mount(host)
    await nextTick()

    const labels = () => [...host.querySelectorAll('nav a')].map((item) => item.textContent?.trim())
    expect(labels()).toEqual(['第一章', '第二章'])

    async function scrollToHeading(index: number, expected: string[]) {
      for (let i = 0; i < tops.length; i++) tops[i] = 100 + (i - index) * 300
      window.dispatchEvent(new Event('scroll'))
      await vi.waitFor(() => expect(labels()).toEqual(expected))
      expect(host.querySelector('a.active')?.getAttribute('href')).toBe('#article-heading-' + (index + 1))
    }
    await scrollToHeading(0, ['第一章', '第一节', '第二节', '第二章'])
    await scrollToHeading(1, ['第一章', '第一节', '第一小节', '第二节', '第二章'])
    await scrollToHeading(4, ['第一章', '第一节', '第二节', '第二小节', '第二章'])
    await scrollToHeading(7, ['第一章', '第二章', '第三节', '第三小节'])
    await scrollToHeading(2, ['第一章', '第一节', '第一小节', '第二节', '第二章'])
  })
})
