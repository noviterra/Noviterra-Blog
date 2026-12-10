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

export const authorChapters: readonly StoryChapter[] = [
  {
    id: 'morning',
    index: '01 / THE BEGINNING',
    title: '你好，我是这里的记录者。',
    text: '比起交一份完美的答卷，我更喜欢记录舞台背后的草稿。写程序时发现的新世界，散步时遇到的晚霞，可能都会在这里留下几行字。',
    image: '/images/cloud-house.svg',
    caption: '把日常收进一间小屋。',
  },
  {
    id: 'desk',
    index: '02 / THE WORKBENCH',
    title: '桌上总有一本摊开的笔记。',
    text: '遇到一个没想明白的问题，就先记下来。过几天再翻开，有时会发现真正有趣的地方不是答案，而是自己究竟想问什么。',
    image: '/images/desk-notes.svg',
    caption: '纸页、咖啡，和没有写完的问题。',
  },
  {
    id: 'coast',
    index: '03 / THE OPEN ROAD',
    title: '偶尔，把眼睛借给远方。',
    text: '不写代码的时候，也想去吹吹海风，看看陌生街道怎样醒来。如果你有喜欢的地方或想分享的文章，欢迎以后带到这里。',
    image: '/images/blue-coast.svg',
    caption: '把一点点蓝色寄给明天。',
  },
]

export const siteFacts: readonly SiteFact[] = [
  { label: '当前在线', value: '08', note: '示例人数 · 非实时统计' },
  { label: '开站时间', value: '2026', note: '示例年份 · 待更新' },
  { label: '小站版本', value: '0.1', note: '网页展示文案示例' },
]

export const siteChapters: readonly StoryChapter[] = [
  {
    id: 'snapshot',
    index: '01 / SITE SNAPSHOT',
    title: '小站一览',
    text: '一眼认识 Noviterra。下方数字都是展示示例，并非实时统计。',
    image: '/images/quiet-lake.svg',
    caption: '一座小站，也有自己的节奏。',
    facts: siteFacts,
  },
  {
    id: 'intent',
    index: '02 / INTENT',
    title: '为什么有这片天地？',
    text: '想有一个不被时间线推着走的地方。新文章慢慢来，旧文章也可以慢慢翻；网页足够轻，思想可以留得久一点。',
    image: '/images/cloud-house.svg',
    caption: '给想写下来的故事，留一扇窗。',
  },
  {
    id: 'design',
    index: '03 / DESIGN',
    title: '森林只是故事的第一页。',
    text: '远处是照片，近处是信纸和插画。第一眼留给风景，接下来的时间留给阅读。',
    image: '/images/desk-notes.svg',
    caption: '从风景走到书页。',
  },
  {
    id: 'next',
    index: '04 / NEXT',
    title: '它会怎样长大？',
    text: '将来，这里会接入站点介绍、更新记录和统计信息。当前的文本和数字仅用于展示布局。',
    image: '/images/blue-coast.svg',
    caption: '下一个故事，还在路上。',
  },
]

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
