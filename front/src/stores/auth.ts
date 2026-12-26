import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ApiError, errorMessage } from '@/services/http'
import {
  backendRequest,
  jsonBody,
  parseTokenPair,
  parseUserInfo,
  tokenVault,
  type TokenPair,
  type UserInfo,
} from '@/services/backend'
import { site } from '@/config/site'

export const useAuthStore = defineStore('auth', () => {
  const session = ref<TokenPair | undefined>(tokenVault.get())
  const user = ref<UserInfo>()
  const loadingUser = ref(false)
  const error = ref('')
  const isAuthenticated = computed(() => Boolean(session.value?.accessToken))
  const isPublisher = computed(() => isAuthenticated.value && (user.value?.role ?? 0) > 0)
  const isSuperAdmin = computed(() => (user.value?.role ?? 0) >= 2)

  tokenVault.onSet((pair) => {
    session.value = pair
  })
  tokenVault.onClear(() => {
    session.value = undefined
    user.value = undefined
  })
  tokenVault.onSync((pair) => {
    session.value = pair
    if (!pair) {
      user.value = undefined
      return
    }
    if (site.dataSource !== 'demo') void loadUser().catch(() => undefined)
  })

  function setSession(pair: TokenPair) {
    tokenVault.set(pair)
    session.value = pair
    error.value = ''
  }
  function clearSession() {
    tokenVault.clear()
    session.value = undefined
    user.value = undefined
  }
  function signOut() {
    clearSession()
  }
  async function loadUser() {
    if (!isAuthenticated.value) return
    loadingUser.value = true
    try {
      user.value = parseUserInfo(await backendRequest('user', '/info', {}, 'required'))
      error.value = ''
    } catch (cause) {
      if (cause instanceof ApiError && cause.status === 401) clearSession()
      error.value = errorMessage(cause)
      throw cause
    } finally {
      loadingUser.value = false
    }
  }
  async function loginById(id: string, password: string) {
    const raw = await backendRequest('identity', '/login/id', jsonBody({ id, password }))
    setSession(parseTokenPair(raw))
    try {
      await loadUser()
    } catch {
      /* Credentials are accepted; profile loading can be retried separately. */
    }
  }
  async function loginByEmail(email: string, verificationCode: string) {
    const raw = await backendRequest(
      'identity',
      '/login/email',
      jsonBody({ email, verification_code: verificationCode }),
    )
    setSession(parseTokenPair(raw))
    try {
      await loadUser()
    } catch {
      /* Credentials are accepted; profile loading can be retried separately. */
    }
  }
  async function initialize() {
    if (site.dataSource === 'demo' || !isAuthenticated.value) return
    try {
      await loadUser()
    } catch {
      /* The page can show an actionable sign-in state. */
    }
  }
  return {
    session,
    user,
    loadingUser,
    error,
    isAuthenticated,
    isPublisher,
    isSuperAdmin,
    setSession,
    clearSession,
    signOut,
    loginById,
    loginByEmail,
    loadUser,
    initialize,
  }
})
