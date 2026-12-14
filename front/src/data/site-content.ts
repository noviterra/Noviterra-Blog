/** 每个对象是独立展示块，未来只需由前端适配层映射真实响应。 */
export interface StoryChapter {
  id: string
  index: string
  title: string
  text: string
  image: string
  caption: string
  imageAlt?: string
  facts?: readonly SiteFact[]
}
export interface SiteFact {
  label: string
  value: string
  note: string
}
export interface FriendSite {
  id: string
  name: string
  link: string
  description: string
  logo: string
}

export const friends: readonly FriendSite[] = [
  {
    id: 'tide',
    name: '潮汐邮局',
    link: '#',
    description: '收藏海边手记与写给远方的信。',
    logo: '/images/friends/tide.svg',
  },
  {
    id: 'light',
    name: '灯下工坊',
    link: '#',
    description: '一张写着代码、画着草图的工作桌。',
    logo: '/images/friends/light.svg',
  },
  {
    id: 'moon',
    name: '月台书房',
    link: '#',
    description: '为晚归的人留一盏灯、几页书。',
    logo: '/images/friends/moon.svg',
  },
  {
    id: 'cloud',
    name: '云层观测站',
    link: '#',
    description: '从晴天与旅行中捡一些灵感。',
    logo: '/images/friends/cloud.svg',
  },
  {
    id: 'orange',
    name: '橘子手帐',
    link: '#',
    description: '用插画写下普通日子的闪光片段。',
    logo: '/images/friends/orange.svg',
  },
]
