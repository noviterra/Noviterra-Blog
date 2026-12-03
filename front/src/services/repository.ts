import type { BlogRepository } from '@/types/blog'
import { apiRepository } from './api'

/** Demo data is an explicit build-time opt-in, never a fallback for a broken real API.
 * Vite removes the demo import from a normal production build.
 */
export const repository: BlogRepository =
  import.meta.env.VITE_DATA_SOURCE === 'demo' ? (await import('@/data/demo')).demoRepository : apiRepository
