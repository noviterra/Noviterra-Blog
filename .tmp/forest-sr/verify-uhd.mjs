import assert from 'node:assert/strict'
import { chromium } from '../../front/node_modules/playwright/index.mjs'
import { preview } from '../../front/node_modules/vite/dist/node/index.js'

const server = await preview({ build: { outDir: 'dist-demo' }, preview: { host: '127.0.0.1', port: 4179, strictPort: true } })
const base = 'http://127.0.0.1:4179'
let browser
try {
  browser = await chromium.launch({ executablePath: 'C:/Program Files/Google/Chrome/Application/chrome.exe' })
  const cases = [
    [1920, 1080, 1, '2304.webp?v=2', true],
    [3840, 2160, 1, '4096.webp', false],
    [1440, 1000, 2, '3072.webp?v=2', false],
    [390, 844, 3, 'portrait-2048.webp?v=2', true],
  ]
  for (const [width, height, dpr, file, shots] of cases) {
    const page = await browser.newPage({ viewport: { width, height }, deviceScaleFactor: dpr, colorScheme: 'light', reducedMotion: 'reduce' })
    const requests = []
    page.on('request', (request) => { if (request.url().includes('/images/forest-clear-')) requests.push(request.url()) })
    await page.goto(base, { waitUntil: 'load' })
    const image = page.locator('.forest-scene img')
    const src = await image.evaluate(async (element) => { await element.decode(); return element.currentSrc })
    assert.equal(src, `${base}/images/forest-clear-${file}`)
    assert.deepEqual(requests, [src], 'preload and picture must reuse one request')
    if (shots) {
      await page.screenshot({ path: `test-results/uhd-home-${width}.png`, scale: 'css' })
      for (const [route, appearance] of [['me','light'], ['site','dark']]) {
        await page.emulateMedia({ colorScheme: appearance, reducedMotion: 'no-preference' })
        await page.goto(`${base}/about/${route}`, { waitUntil: 'load' })
        const stage = page.locator('.story-stage')
        const heading = stage.getByRole('heading', { level: 1 })
        await heading.waitFor()
        const css = await stage.evaluate((element) => {
          const style = getComputedStyle(element)
          return [style.getPropertyValue('--story-scrim-end'), style.backgroundImage, style.backdropFilter]
        })
        assert.match(css[0], /31%/)
        assert.match(css[1], /^linear-gradient/)
        assert.equal(css[2], 'none')
        await page.locator('.forest-scene img').evaluate((element) => element.decode())
        await page.screenshot({ path: `test-results/uhd-about-${route}-${width}.png`, scale: 'css' })
      }
    }
    console.log(`${width}×${height} @${dpr}x: ${file}; one background request`)
    await page.close()
  }
} finally {
  await browser?.close()
  await new Promise((resolve, reject) => server.httpServer.close((error) => error ? reject(error) : resolve()))
}
