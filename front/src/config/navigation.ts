import { articleCategories, categoryLink } from './articles'
import type { NavigationGroup } from '@/types/navigation'

export const navigation: readonly NavigationGroup[] = [
  {
    id: 'articles',
    label: '文章',
    items: [
      ...articleCategories.map((category) => ({
        label: category.title,
        to: categoryLink(category),
        description: '代码、设计与学习札记',
      })),
      { label: '文章归档', to: '/archive', description: '沿时间回看小站记录' },
    ],
  },
  {
    id: 'explore',
    label: '探索',
    items: [
      { label: '友链', to: '/explore/friends', description: '拜访森林之外的邻居' },
      { label: '订阅', to: '/explore/subscribe', description: '把新故事带到你的阅读器' },
      { label: '站点评价', to: '/explore/feedback', description: '留下一点使用感受' },
      { label: '站点助手', to: '/explore/assistant', description: '试用后端 Agent 接口' },
    ],
  },
  {
    id: 'about',
    label: '关于',
    items: [
      { label: '关于我', to: '/about/me', description: '遇见写下这些文字的人' },
      { label: '关于本站', to: '/about/site', description: '一座小站如何慢慢长成' },
    ],
  },
]
