import type { DataSource } from '@/types/blog'

/** Only presentation settings live here. Article data is never maintained in this config. */
export const site = {
  name: 'Noviterra',
  subtitle: '一隅天地',
  owner: import.meta.env.VITE_SITE_OWNER || 'Noviterra',
  description: import.meta.env.VITE_SITE_DESCRIPTION || '在代码与生活之间，收集一点点美好。',
  location: import.meta.env.VITE_SITE_LOCATION || '地球上的某个角落',
  dataSource: (import.meta.env.VITE_DATA_SOURCE === 'demo' ? 'demo' : 'api') as DataSource,
  pageSize: 9,
} as const
