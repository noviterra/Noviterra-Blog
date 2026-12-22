import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const SESSION_KEY = 'noviterra:session'

async function loadBackendModule() {
  vi.resetModules()
  return import('@/services/backend')
}

function response(status: number, payload: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(payload),
  } as Response
}

beforeEach(() => {
  localStorage.clear()
  sessionStorage.clear()
})

afterEach(() => {
  localStorage.clear()
  sessionStorage.clear()
  vi.unstubAllGlobals()
})

describe('persistent browser login session', () => {
  it('stores tokens in localStorage and removes the legacy tab-only key', async () => {
    const { tokenVault } = await loadBackendModule()
    sessionStorage.setItem(SESSION_KEY, JSON.stringify({ accessToken: 'old', refreshToken: 'old' }))

    tokenVault.set({ accessToken: 'access-1', refreshToken: 'refresh-1' })

    expect(JSON.parse(localStorage.getItem(SESSION_KEY) || '{}')).toEqual({
      accessToken: 'access-1',
      refreshToken: 'refresh-1',
    })
    expect(sessionStorage.getItem(SESSION_KEY)).toBeNull()

    tokenVault.clear()
    expect(localStorage.getItem(SESSION_KEY)).toBeNull()
  })

  it('migrates an existing sessionStorage login when the new frontend loads', async () => {
    sessionStorage.setItem(
      SESSION_KEY,
      JSON.stringify({ accessToken: 'legacy-access', refreshToken: 'legacy-refresh' }),
    )

    const { tokenVault } = await loadBackendModule()

    expect(tokenVault.get()).toEqual({
      accessToken: 'legacy-access',
      refreshToken: 'legacy-refresh',
    })
    expect(JSON.parse(localStorage.getItem(SESSION_KEY) || '{}')).toEqual({
      accessToken: 'legacy-access',
      refreshToken: 'legacy-refresh',
    })
    expect(sessionStorage.getItem(SESSION_KEY)).toBeNull()
  })

  it('synchronizes login and logout changes from another tab', async () => {
    const { tokenVault } = await loadBackendModule()
    const onSet = vi.fn()
    const onClear = vi.fn()
    const onSync = vi.fn()
    tokenVault.onSet(onSet)
    tokenVault.onClear(onClear)
    tokenVault.onSync(onSync)

    const otherTab = { accessToken: 'tab-access', refreshToken: 'tab-refresh' }
    localStorage.setItem(SESSION_KEY, JSON.stringify(otherTab))
    window.dispatchEvent(
      new StorageEvent('storage', {
        key: SESSION_KEY,
        newValue: JSON.stringify(otherTab),
        storageArea: localStorage,
      }),
    )

    expect(tokenVault.get()).toEqual(otherTab)
    expect(onSet).toHaveBeenCalledWith(otherTab)
    expect(onSync).toHaveBeenCalledWith(otherTab)

    localStorage.removeItem(SESSION_KEY)
    window.dispatchEvent(
      new StorageEvent('storage', {
        key: SESSION_KEY,
        newValue: null,
        storageArea: localStorage,
      }),
    )

    expect(tokenVault.get()).toBeUndefined()
    expect(onClear).toHaveBeenCalledOnce()
    expect(onSync).toHaveBeenLastCalledWith(undefined)
  })

  it('reuses tokens rotated by another tab when a refresh request loses the race', async () => {
    const { backendRequest, tokenVault } = await loadBackendModule()
    tokenVault.set({ accessToken: 'expired-access', refreshToken: 'expired-refresh' })
    let calls = 0
    const fetchMock = vi.fn<typeof fetch>(async (_url, init) => {
      calls += 1
      if (calls === 1) return response(401, { message: '登录状态已失效' })
      if (calls === 2) {
        localStorage.setItem(
          SESSION_KEY,
          JSON.stringify({ accessToken: 'new-access', refreshToken: 'new-refresh' }),
        )
        return response(401, { message: '刷新凭证已被使用' })
      }
      expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer new-access')
      return response(200, {
        info: {
          id: 'noviterra',
          Role: 2,
          username: 'Werfy',
          email: '',
          avatar: '',
          age: 0,
          gender: 0,
          self_introduction: '',
        },
        response: { status: 200, errcode: 0, message: 'OK' },
      })
    })
    vi.stubGlobal('fetch', fetchMock)

    await backendRequest('user', '/info', {}, 'required')

    expect(calls).toBe(3)
    expect(tokenVault.get()).toEqual({ accessToken: 'new-access', refreshToken: 'new-refresh' })
  })
})
