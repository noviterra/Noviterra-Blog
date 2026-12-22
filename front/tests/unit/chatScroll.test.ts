import { describe, expect, it } from 'vitest'
import { nextChatFollowState } from '@/utils/chatScroll'

describe('chat stream scroll following', () => {
  it('keeps following while the user remains near the bottom', () => {
    expect(nextChatFollowState(true, { scrollTop: 900, scrollHeight: 1400, clientHeight: 500 }, 880)).toBe(
      true,
    )
  })

  it('stops following as soon as the user scrolls upward', () => {
    expect(nextChatFollowState(true, { scrollTop: 760, scrollHeight: 1400, clientHeight: 500 }, 900)).toBe(
      false,
    )
  })

  it('does not resume when streamed content makes the page taller', () => {
    expect(nextChatFollowState(false, { scrollTop: 760, scrollHeight: 2000, clientHeight: 500 }, 760)).toBe(
      false,
    )
  })

  it('resumes following after the user scrolls back to the bottom', () => {
    expect(nextChatFollowState(false, { scrollTop: 1490, scrollHeight: 2000, clientHeight: 500 }, 1400)).toBe(
      true,
    )
  })
})
