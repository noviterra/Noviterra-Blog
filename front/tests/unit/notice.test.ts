import { describe, expect, it } from 'vitest'
import { plainNoticeText } from '@/utils/notice'

describe('notice marquee text', () => {
  it('turns paragraph breaks and dash lists into one readable line', () => {
    expect(plainNoticeText('第一段\n\n- 列表一\n- 列表二\n\n结尾')).toBe('第一段 列表一 列表二 结尾')
  })

  it('keeps ordinary hyphenated text intact', () => {
    expect(plainNoticeText('状态：on-line')).toBe('状态：on-line')
  })
})
