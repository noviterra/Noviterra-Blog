import { createApp, nextTick, type App } from 'vue'
import { afterEach, expect, it, vi } from 'vitest'
import ArticleBody from '@/components/posts/ArticleBody.vue'

let app: App | undefined

afterEach(() => {
  app?.unmount()
  document.body.replaceChildren()
  Reflect.deleteProperty(HTMLDialogElement.prototype, 'showModal')
  Reflect.deleteProperty(HTMLDialogElement.prototype, 'close')
})

async function openPreview() {
  // jsdom 不提供模态层和指针捕获，固定视口为 800 × 600。
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
  }
  const host = document.createElement('main')
  document.body.append(host)
  app = createApp(ArticleBody, { content: '![湖面](/images/quiet-lake.svg)' })
  app.mount(host)
  const source = host.querySelector('img')!
  source.click()
  await nextTick()
  const dialog = host.querySelector('dialog')!
  const image = dialog.querySelector('img')!
  Object.defineProperties(dialog, { clientWidth: { value: 800 }, clientHeight: { value: 600 } })
  image.setPointerCapture = vi.fn()
  return { source, dialog, image }
}

it('consumes wheel events over the image and backdrop, then resets when reopened', async () => {
  const { source, dialog, image } = await openPreview()
  const wheel = async (target: Element, deltaY: number) => {
    const event = new WheelEvent('wheel', {
      bubbles: true,
      cancelable: true,
      deltaY,
      clientX: 400,
      clientY: 300,
    })
    target.dispatchEvent(event)
    await nextTick()
    expect(event.defaultPrevented).toBe(true)
  }
  const initial = image.style.transform
  await wheel(image, -100)
  expect(image.style.transform).not.toBe(initial)
  await wheel(dialog, 100)
  expect(image.style.transform).toBe(initial)
  await wheel(image, -100)
  image.click()
  await nextTick()
  expect(dialog.open).toBe(true)
  dialog.click()
  await nextTick()
  expect(dialog.isConnected).toBe(false)
  source.click()
  await nextTick()
  expect(document.querySelector<HTMLImageElement>('dialog img')?.style.transform).toBe(initial)
  document.querySelector('dialog button')?.dispatchEvent(new MouseEvent('click'))
  await nextTick()
  expect(document.querySelector('dialog')).toBeNull()
})

it('pans, pinches around the midpoint, and stops tracking released pointers', async () => {
  const { image } = await openPreview()
  function pointer(type: string, pointerId: number, x: number) {
    const event = new MouseEvent(type, { clientX: x, clientY: 300 })
    Object.defineProperty(event, 'pointerId', { value: pointerId })
    image.dispatchEvent(event)
  }
  pointer('pointerdown', 1, 300)
  pointer('pointermove', 1, 350)
  await nextTick()
  expect(image.style.transform).toBe('translate(50px, 0px) scale(1)')
  pointer('pointerdown', 2, 550)
  pointer('pointermove', 2, 750)
  pointer('pointercancel', 2, 750)
  pointer('pointerup', 1, 350)
  pointer('pointermove', 1, 400)
  await nextTick()
  expect(image.style.transform).toBe('translate(150px, 0px) scale(2)')
})
