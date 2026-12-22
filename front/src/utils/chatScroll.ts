export interface ChatScrollPosition {
  scrollTop: number
  scrollHeight: number
  clientHeight: number
}

export const CHAT_FOLLOW_BOTTOM_THRESHOLD = 72

function distanceFromBottom(position: ChatScrollPosition): number {
  return Math.max(0, position.scrollHeight - position.scrollTop - position.clientHeight)
}

/**
 * Keep streaming output pinned to the bottom only while the user is following it.
 * Scrolling upward pauses auto-follow immediately; returning near the bottom resumes it.
 */
export function nextChatFollowState(
  current: boolean,
  position: ChatScrollPosition,
  previousScrollTop: number,
  threshold = CHAT_FOLLOW_BOTTOM_THRESHOLD,
): boolean {
  if (position.scrollTop + 1 < previousScrollTop) return false
  if (distanceFromBottom(position) <= threshold) return true
  return current
}
