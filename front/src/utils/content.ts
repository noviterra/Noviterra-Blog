import DOMPurify from 'dompurify'
import { marked } from 'marked'

/** This is a display renderer, not an editor. All backend/user HTML is sanitized before v-html. */
export function renderContent(
  source: string,
  format = import.meta.env.VITE_ARTICLE_CONTENT_FORMAT || 'markdown',
): string {
  if (format === 'text') {
    const text = document.createElement('div')
    text.textContent = source
    return '<p>' + text.innerHTML.replace(/\n/g, '<br>') + '</p>'
  }
  const html = format === 'html' ? source : marked.parse(source, { async: false, gfm: true })
  const clean = DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true },
    FORBID_TAGS: ['form', 'input', 'button', 'style', 'iframe', 'video', 'audio'],
    FORBID_ATTR: ['style', 'id', 'name', 'srcset'],
  })
  const container = document.createElement('div')
  container.innerHTML = clean
  for (const anchor of container.querySelectorAll('a')) {
    const href = anchor.getAttribute('href') || ''
    if (!/^(https?:|mailto:|\/(?!\/)|#)/i.test(href)) {
      anchor.removeAttribute('href')
      continue
    }
    if (/^https?:/i.test(href)) {
      anchor.target = '_blank'
      anchor.rel = 'noopener noreferrer'
      anchor.referrerPolicy = 'no-referrer'
    }
  }
  for (const image of container.querySelectorAll('img')) {
    const src = image.getAttribute('src') || ''
    if (!/^(https?:\/\/|\/(?!\/))/i.test(src)) {
      image.remove()
      continue
    }
    image.setAttribute('loading', 'lazy')
    image.setAttribute('decoding', 'async')
    image.setAttribute('referrerpolicy', 'no-referrer')
  }
  return container.innerHTML
}
