import type { DataSource } from '@/types/blog'

/** Only presentation settings live here. Article data is never maintained in this config. */
export const site = {
  ownerGithub: 'https://github.com/noviterra',
  commentAddress: '202701010000',
  location: import.meta.env.VITE_SITE_LOCATION || '地球上的某个角落',
  dataSource: (import.meta.env.VITE_DATA_SOURCE === 'demo' ? 'demo' : 'api') as DataSource,
  pageSize: 15,
} as const
