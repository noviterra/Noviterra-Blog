import { describe, expect, it } from 'vitest'
import { safeAvatarUrl, safeExternalUrl, safeImageUrl } from '@/utils/url'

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

describe('user avatar URLs', () => {
  it('resolves generated avatar filenames through the avatar media path', () => {
    expect(safeAvatarUrl('avatar123456time1795265818000.jpg')).toBe(
      window.location.origin + '/media/useravatar/avatar123456time1795265818000.jpg',
    )
  })

  it('resolves file-service avatar filenames', () => {
    expect(safeAvatarUrl('avatar_user_noviterra_time_1797321682369.jpg')).toBe(
      window.location.origin + '/media/useravatar/avatar_user_noviterra_time_1797321682369.jpg',
    )
  })
  it('maps the stored owner avatar identifier to its jpg asset', () => {
    expect(safeAvatarUrl('writer')).toBe(window.location.origin + '/media/useravatar/writer.jpg')
  })

  it.each(['../avatar123time1.jpg', 'cover123time1.jpg', 'writer/evil.jpg', 'javascript:alert(1)'])(
    'rejects an invalid avatar filename: %s',
    (input) => {
      expect(safeAvatarUrl(input)).toBe('')
    },
  )
})

describe('external friend links', () => {
  it('accepts only absolute HTTP(S) destinations', () => {
    expect(safeExternalUrl('https://github.com/noviterra')).toBe('https://github.com/noviterra')
    expect(safeExternalUrl('javascript:alert(1)')).toBe('')
    expect(safeExternalUrl('/relative/path')).toBe('')
  })
})
