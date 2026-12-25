import { ref } from 'vue'
import { defineStore } from 'pinia'
import { userApi } from '@/services/api'
import type { UserInfo } from '@/services/backend'

/**
 * 站主账号：先向 user 服务的 /host 取 host_id 再用它取公开资料。
 * 关于本站和作者页共用站主账号，供资料展示与身份判断使用。
 */
export const useOwnerStore = defineStore('owner', () => {
  const id = ref('')
  const profile = ref<UserInfo>()
  const state = ref<'idle' | 'loading' | 'ready' | 'failed'>('idle')
  let request: Promise<void> | undefined

  async function fetchOwner() {
    // 两个接口的字段名不同 host_id 是账号 资料里的 id 是用户主键
    const hostId = await userApi.getServerOwner()
    id.value = hostId
    profile.value = await userApi.getPublicProfile(hostId)
  }

  function load() {
    if (request) return request
    state.value = 'loading'
    request = (async () => {
      try {
        await fetchOwner()
        state.value = 'ready'
      } catch {
        state.value = 'failed'
        // 失败后允许下一次挂载重新拉取
        request = undefined
      }
    })()
    return request
  }

  return { id, profile, state, load }
})
