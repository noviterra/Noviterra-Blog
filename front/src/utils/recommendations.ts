import type { Post } from '@/types/blog'

function normalizedTags(tags: string[]) {
  return new Set(tags.map((tag) => tag.normalize('NFKC').toLowerCase().replace(/\s+/g, '')).filter(Boolean))
}

function similarTags(left: string, right: string) {
  if (Math.min(left.length, right.length) < 2) return false
  if (left.includes(right) || right.includes(left)) return true
  // 中文复合标签可共享一个词，例如「网络协议」和「计算机网络」。
  for (let i = 0; i < left.length - 1; i++) {
    const pair = left.slice(i, i + 2)
    if (/^\p{Script=Han}{2}$/u.test(pair) && right.includes(pair)) return true
  }
  return false
}

export function rankRecommendations(posts: Post[], currentId: string, tags: string[]): Post[] {
  const current = normalizedTags(tags)
  const relatedTags = [...current]
  const seen = new Set([currentId])
  const ranked = []
  for (const post of posts) {
    if (seen.has(post.id)) continue
    seen.add(post.id)
    let exact = 0
    let similar = 0
    for (const tag of normalizedTags(post.tags)) {
      if (current.has(tag)) exact++
      else if (relatedTags.some((other) => similarTags(tag, other))) similar++
    }
    ranked.push({ post, exact, similar })
  }
  return ranked
    .sort((a, b) => b.exact - a.exact || b.similar - a.similar || b.post.publishedAt - a.post.publishedAt)
    .map(({ post }) => post)
}
