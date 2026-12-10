import type { CommentItem } from '@/services/api'

/** Build the full reply forest returned for one root comment. */
export function buildCommentForest(rootId: string, records: CommentItem[]): CommentItem[] {
  const nodes = new Map(records.map((record) => [record.id, { ...record, children: [] as CommentItem[] }]))
  const roots: CommentItem[] = []
  for (const node of nodes.values()) {
    const parent = nodes.get(node.parentId)
    if (!parent || parent.id === node.id) {
      roots.push(node)
      continue
    }
    // A direct child may name the root itself; nested children attach to their reply.
    if (node.parentId === rootId) roots.push(node)
    else parent.children?.push(node)
  }
  return roots
}
