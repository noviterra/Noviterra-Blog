import { describe, expect, it } from 'vitest'
import {
  contentImageMarkdown,
  contentImageFilename,
  contentImagePreviewSources,
  contentImageUrl,
  newContentImageFilename,
  normalizeContentImageMarkdown,
  parseContentImageLine,
  replaceContentImagesWithPlaceholder,
} from '@/utils/contentImage'

describe('article content images', () => {
  it('generates unique millisecond filenames without an article id', () => {
    const first = newContentImageFilename(1_795_265_818_000)
    const second = newContentImageFilename(1_795_265_818_000)

    expect(first).toBe('content_image1795265818000.jpg')
    expect(second).toBe('content_image1795265818001.jpg')
  })

  it('accepts current, legacy and local placeholder filenames', () => {
    expect(contentImageFilename('article_content_noviterra_time_1797320446263.jpg')).toBe(
      'article_content_noviterra_time_1797320446263.jpg',
    )
    expect(contentImageUrl('article_content_noviterra_time_1797320446263.jpg')).toBe(
      '/static/articlecontent/article_content_noviterra_time_1797320446263.jpg',
    )
    expect(contentImageFilename('article_content_noviterra_time_1797320446263.png')).toBe('')
    expect(contentImageFilename('content_258498352218406912_image_time_1797320446263.jpg')).toBe(
      'content_258498352218406912_image_time_1797320446263.jpg',
    )
    expect(contentImageFilename('content_258498352218406912_image_time_1797320446263.png')).toBe('')
    expect(
      normalizeContentImageMarkdown('正文\n\narticle_content_noviterra_time_1797320446263.jpg\n\n结尾'),
    ).toContain('![正文图片](article_content_noviterra_time_1797320446263.jpg)')
  })
  it('accepts only project content-image filenames', () => {
    expect(contentImageFilename('content_image1795265818000.jpg')).toBe('content_image1795265818000.jpg')
    expect(contentImageFilename('/static/articlecontent/content_image1795265818000.jpg')).toBe(
      'content_image1795265818000.jpg',
    )
    expect(contentImageUrl('content_image1795265818000.jpg')).toBe(
      '/static/articlecontent/content_image1795265818000.jpg',
    )
    expect(contentImageFilename('../secret.jpg')).toBe('')
  })

  it('tries the uploaded static image before falling back to a temporary preview', () => {
    expect(
      contentImagePreviewSources('content_image1795265818000.jpg', 'blob:http://localhost/temporary-preview'),
    ).toEqual({
      primary: '/static/articlecontent/content_image1795265818000.jpg',
      fallback: 'blob:http://localhost/temporary-preview',
    })
  })

  it('turns a standalone filename into a Markdown image', () => {
    expect(normalizeContentImageMarkdown('正文\n\ncontent_image1795265818000.jpg\n\n结尾')).toContain(
      '![正文图片](content_image1795265818000.jpg)',
    )
  })

  it('replaces every loaded image with imagex before knowledge submission', () => {
    const content = [
      '开头',
      'content_image1795265818000.jpg',
      '![正文图片](content_image1795265818001.jpg)',
      '![外链图片](https://example.com/image.png)',
      '<img src="https://example.com/raw.png">',
      '结尾',
    ].join('\n\n')

    expect(replaceContentImagesWithPlaceholder(content)).toBe(
      ['开头', 'imagex', 'imagex', 'imagex', 'imagex', '结尾'].join('\n\n'),
    )
  })

  it('supports the new image token and keeps legacy rendering compatible', () => {
    const reference = 'content_image1795265818002.jpg'
    const token = contentImageMarkdown(reference)
    expect(token).toBe(`"""image_${reference}"""`)
    expect(parseContentImageLine(token)).toBe(reference)
    expect(normalizeContentImageMarkdown(`正文\n\n${token}\n\n结尾`)).toContain(`![正文图片](${reference})`)
    expect(replaceContentImagesWithPlaceholder(`正文\n\n${token}\n\n结尾`)).toBe('正文\n\nimagex\n\n结尾')
  })
})
