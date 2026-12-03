import { describe, expect, it } from 'vitest'
import { safeImageUrl } from '@/utils/url'

describe('article cover URLs', () => {
  it('resolves filenames against the configured same-origin media directory', () => {
    expect(safeImageUrl('cover123time456.jpg')).toBe(window.location.origin + '/media/cover123time456.jpg')
  })

  it('accepts explicit HTTP(S) media URLs', () => {
    expect(safeImageUrl('https://images.example.test/cover.jpg')).toBe(
      'https://images.example.test/cover.jpg',
    )
  })

  it.each([
    '',
    '//untrusted.example/image.jpg',
    'javascript:alert(1)',
    'data:image/svg+xml,evil',
    '../private.jpg',
    '%2e%2e/private.jpg',
  ])('rejects an unsafe media path: %s', (input) => {
    expect(safeImageUrl(input)).toBe('')
  })
})
