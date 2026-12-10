import { describe, expect, it } from 'vitest'
import { buildCommentForest } from '@/utils/comments'
import type { CommentItem } from '@/services/api'

function comment(id: string, parentId: string): CommentItem {
  return {
    id,
    parentId,
    name: id,
    avatar: '',
    content: id,
    publishedAt: 1,
  }
}

describe('comment forest', () => {
  it('restores arbitrary reply depth from parent_id', () => {
    const forest = buildCommentForest('root', [
      comment('a', 'root'),
      comment('b', 'a'),
      comment('c', 'b'),
      comment('d', 'root'),
    ])

    expect(forest.map((item) => item.id)).toEqual(['a', 'd'])
    expect(forest[0]?.children?.[0]?.id).toBe('b')
    expect(forest[0]?.children?.[0]?.children?.[0]?.id).toBe('c')
  })

  it('keeps replies visible when a parent is absent', () => {
    const forest = buildCommentForest('root', [comment('orphan', 'missing')])
    expect(forest.map((item) => item.id)).toEqual(['orphan'])
  })
})
