import type { Post } from '@/types/blog'

/** 分类是展示配置，不是后端分类模型。后台提供分类字段后应在适配层改用真实字段。 */
export interface ArticleCategory {
  slug: string
  title: string
  description: string
  matchTags: readonly string[]
}

export const articleCategories: readonly [ArticleCategory, ...ArticleCategory[]] = [
  {
    slug: 'study',
    title: '学习',
    description: '写给未来自己的学习札记：关于代码、设计，还有尚未解开的好奇心。',
    matchTags: [
      '学习',
      '技术',
      'Vue',
      'Vue 3',
      'TypeScript',
      '编程',
      'Go',
      'JavaScript',
      '前端',
      '后端',
      '设计',
    ],
  },
]

export const defaultArticleCategory = articleCategories[0]
export const findCategory = (slug: unknown) => articleCategories.find((category) => category.slug === slug)

export function belongsToCategory(post: Post, category: ArticleCategory): boolean {
  return post.tags.some((tag) =>
    category.matchTags.some((match) => match.toLowerCase() === tag.trim().toLowerCase()),
  )
}

export function categoryLink(category = defaultArticleCategory, query?: { q?: string; tag?: string }) {
  return { name: 'article-category', params: { category: category.slug }, query } as const
}
