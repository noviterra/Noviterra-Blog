import { categoryLink } from './articles'
import type { NavigationGroup } from '@/types/navigation'

export const articleNavigation = {
  label: '文章',
  to: categoryLink(),
} as const

export const navigation: readonly NavigationGroup[] = [
  {
    id: 'explore',
    label: '探索',
    items: [
      { label: '文章归档', to: '/archive', description: '沿时间回看小站记录' },
      { label: '友链', to: '/explore/friends', description: '拜访森林之外的邻居' },
      { label: '订阅', to: '/explore/subscribe', description: '把新故事带到你的阅读器' },
      { label: '站点留言', to: '/explore/feedback', description: '和整座小站说说话' },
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
