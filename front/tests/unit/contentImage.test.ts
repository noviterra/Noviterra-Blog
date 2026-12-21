import { describe, expect, it } from 'vitest'
import {
  contentImageMarkdown,
  contentImageFilename,
  contentImagePreviewSources,
  contentImageUrl,
  isTemporaryContentImageReference,
  newContentImageFilename,
  nextContentImagePlaceholder,
  normalizeContentImageMarkdown,
  parseContentImageLine,
  replaceContentImageReference,
  replaceContentImagesWithPlaceholder,
  uploadContentImagesSequentially,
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

  it('uses ordered local image placeholders until publication', () => {
    expect(nextContentImagePlaceholder([])).toBe('image1')
    expect(nextContentImagePlaceholder(['image1', 'image3'])).toBe('image2')
    expect(isTemporaryContentImageReference('image12')).toBe(true)
    expect(isTemporaryContentImageReference('image0')).toBe(false)
    expect(parseContentImageLine('"""image_image1"""')).toBe('image1')
    expect(contentImagePreviewSources('image1', 'blob:local-preview')).toEqual({
      primary: 'blob:local-preview',
      fallback: '',
    })
  })

  it('replaces only the complete image placeholder after an upload succeeds', () => {
    const content = ['"""image_image1"""', '"""image_image10"""', '![正文图片](image1)'].join('\n\n')
    const uploaded = 'article_content_werty_time_1797320446263.jpg'

    expect(replaceContentImageReference(content, 'image1', uploaded)).toBe(
      [`"""image_${uploaded}"""`, '"""image_image10"""', `![正文图片](${uploaded})`].join('\n\n'),
    )
  })

  it('uploads referenced images one by one in numeric placeholder order', async () => {
    const calls: string[] = []
    const images = [
      { filename: 'image10' },
      { filename: 'image2' },
      { filename: 'image1' },
      { filename: 'image1', uploadedName: 'already-uploaded.jpg' },
    ]

    await uploadContentImagesSequentially(images, async (image) => {
      calls.push(`start-${image.filename}`)
      await Promise.resolve()
      calls.push(`done-${image.filename}`)
    })

    expect(calls).toEqual([
      'start-image1',
      'done-image1',
      'start-image2',
      'done-image2',
      'start-image10',
      'done-image10',
    ])
  })
})
