import { ref } from 'vue'
import { defineStore } from 'pinia'
import { userApi } from '@/services/api'
import { site } from '@/config/site'

export interface UserProfileSummary {
  name: string
  avatar: string
  role: number
}

/** 文章作者信息缓存：同一发布者只请求一次公开资料，供文章卡片与后台文章管理复用。 */
export const useUserProfilesStore = defineStore('userProfiles', () => {
  const profiles = ref<Record<string, UserProfileSummary>>({})
  const failed = ref<Record<string, boolean>>({})
  const requests = new Map<string, Promise<void>>()

  async function resolveUser(userId: string): Promise<void> {
    const id = userId.trim()
    if (!id) return
    if (site.dataSource === 'demo') {
      profiles.value = {
        ...profiles.value,
        [id]: { name: '演示作者', avatar: '/images/avatar.svg', role: 0 },
      }
      return
    }
    if (profiles.value[id]) return
    const existing = requests.get(id)
    if (existing) return existing

    const request = userApi
      .getPublicProfile(id)
      .then((profile) => {
        profiles.value = {
          ...profiles.value,
          [id]: {
            name: profile.username.trim() || '未设置昵称',
            avatar: profile.avatar,
            role: profile.role,
          },
        }
      })
      .catch(() => {
        failed.value = { ...failed.value, [id]: true }
      })
      .finally(() => {
        requests.delete(id)
      })
    requests.set(id, request)
    return request
  }

  async function resolveMany(userIds: string[]): Promise<void> {
    const unique = [...new Set(userIds.map((id) => id.trim()).filter(Boolean))]
    await Promise.all(unique.map(resolveUser))
  }

  function displayName(userId: string): string {
    if (!userId) return '加载用户信息失败'
    return profiles.value[userId]?.name ?? (failed.value[userId] ? '加载用户信息失败' : '正在加载…')
  }

  function roleOf(userId: string): number | undefined {
    return profiles.value[userId]?.role
  }

  function avatarOf(userId: string): string {
    return profiles.value[userId]?.avatar || '/media/useravatar/default.jpg'
  }

  return {
    resolveUser,
    resolveMany,
    displayName,
    avatarOf,
    roleOf,
  }
})
