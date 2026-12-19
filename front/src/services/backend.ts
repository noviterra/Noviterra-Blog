import { LosslessNumber, stringify as stringifyJson } from 'lossless-json'
import { ApiError, requestJson, requestStream } from './http'
import { safeAvatarUrl } from '@/utils/url'

export type BackendService = 'identity' | 'article' | 'notice' | 'user' | 'comment' | 'site' | 'agent' | 'file'
export type AuthMode = 'none' | 'optional' | 'required'

export interface TokenPair {
  accessToken: string
  refreshToken: string
}
export interface UserInfo {
  id: string
  role: number
  isBlacklisted: boolean
  username: string
  email: string
  avatar: string
  age: number
  gender: number
  selfIntroduction: string
}
export interface FriendApplication {
  link: string
  link_name: string
  self_information: string
  email: string
  logo: string
}

const bases: Record<BackendService, string> = {
  identity: import.meta.env.VITE_IDENTITY_API_BASE || '/api/identity',
  article: import.meta.env.VITE_ARTICLE_API_BASE || '/api/article',
  notice: import.meta.env.VITE_NOTICE_API_BASE || '/api/notice',
  user: import.meta.env.VITE_USER_API_BASE || '/api/user',
  comment: import.meta.env.VITE_COMMENT_API_BASE || '/api/comment',
  site: import.meta.env.VITE_SITE_API_BASE || '/api/site',
  agent: import.meta.env.VITE_AGENT_API_BASE || '/api/agent',
  file: import.meta.env.VITE_FILE_API_BASE || '/api/file',
}
for (const service of Object.keys(bases) as BackendService[])
  bases[service] = bases[service].replace(/\/$/, '')

/** Keep tokens in memory and sessionStorage so browser restarts do not silently retain a login. */
function storedTokens(): TokenPair | undefined {
  try {
    const raw = sessionStorage.getItem('noviterra:session')
    if (!raw) return
    const value: unknown = JSON.parse(raw)
    if (
      typeof value === 'object' &&
      value !== null &&
      'accessToken' in value &&
      typeof value.accessToken === 'string' &&
      'refreshToken' in value &&
      typeof value.refreshToken === 'string'
    )
      return value as TokenPair
  } catch {
    // Disabled storage only limits session persistence; in-memory auth still works.
  }
  return
}
let tokens = storedTokens()
let clearedListener: (() => void) | undefined
let setListener: ((value: TokenPair) => void) | undefined
export const tokenVault = {
  get: () => tokens,
  onClear(listener: () => void) {
    clearedListener = listener
  },
  onSet(listener: (value: TokenPair) => void) {
    setListener = listener
  },
  set(value: TokenPair) {
    tokens = value
    setListener?.(value)
    try {
      sessionStorage.setItem('noviterra:session', JSON.stringify(value))
    } catch {
      /* Keep the session in memory. */
    }
  },
  clear() {
    tokens = undefined
    try {
      sessionStorage.removeItem('noviterra:session')
    } catch {
      /* Storage may be disabled. */
    }
    clearedListener?.()
  },
}

type Envelope = { errcode?: number; code?: number; status?: number; message?: string }
function asEnvelope(value: unknown): Envelope | undefined {
  if (typeof value !== 'object' || value === null) return
  const item = value as Record<string, unknown>
  if (typeof item.errcode === 'number' || typeof item.code === 'number') return item as Envelope
}
function envelopeOf(raw: unknown): Envelope | undefined {
  if (typeof raw !== 'object' || raw === null) return
  const value = raw as Record<string, unknown>
  return asEnvelope(value.response) ?? asEnvelope(value.resp) ?? asEnvelope(value)
}
function assertBackendSuccess(raw: unknown): void {
  const envelope = envelopeOf(raw)
  if (!envelope) return
  const code = envelope.errcode ?? envelope.code
  if (typeof code === 'number' && code !== 0)
    throw new ApiError(envelope.message || '服务未能完成请求。', envelope.status)
}
function objectData(raw: unknown, field?: string): Record<string, unknown> {
  if (typeof raw !== 'object' || raw === null) throw new ApiError('接口返回的数据结构不正确。')
  const value = raw as Record<string, unknown>
  const selected = field ? value[field] : value
  if (typeof selected !== 'object' || selected === null) throw new ApiError('接口返回的数据结构不正确。')
  return selected as Record<string, unknown>
}

let refreshRequest: Promise<TokenPair> | undefined
async function refreshTokens(): Promise<TokenPair> {
  if (refreshRequest) return refreshRequest
  const refreshToken = tokenVault.get()?.refreshToken
  if (!refreshToken) throw new ApiError('登录状态已失效，请重新登录。', 401)
  refreshRequest = (async () => {
    const raw = await requestJson(bases.identity + '/server/refreshaccesstoken', {
      method: 'POST',
      body: JSON.stringify({ refreshToken }),
    })
    assertBackendSuccess(raw)
    const token = objectData(raw, 'token')
    if (typeof token.accessToken !== 'string' || typeof token.refreshToken !== 'string')
      throw new ApiError('登录服务返回的凭证格式不正确。')
    const next = { accessToken: token.accessToken, refreshToken: token.refreshToken }
    tokenVault.set(next)
    return next
  })()
    .catch((error: unknown) => {
      tokenVault.clear()
      throw error
    })
    .finally(() => {
      refreshRequest = undefined
    })
  return refreshRequest
}

/** Centralizes API base selection, bearer tokens, refresh and Go business-envelope errors. */
export async function backendRequest(
  service: BackendService,
  path: string,
  init: RequestInit = {},
  auth: AuthMode = 'none',
  timeoutMs = 12_000,
): Promise<unknown> {
  const url = bases[service] + path
  const execute = (accessToken?: string) =>
    requestJson(
      url,
      {
        ...init,
        headers: {
          ...init.headers,
          ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        },
      },
      timeoutMs,
    )
  let accessToken = tokenVault.get()?.accessToken
  if (auth === 'required' && !accessToken) throw new ApiError('请先登录账号。', 401)
  try {
    const raw = await execute(auth === 'none' ? undefined : accessToken)
    assertBackendSuccess(raw)
    return raw
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401 || auth === 'none') throw error
    try {
      const next = await refreshTokens()
      accessToken = next.accessToken
      const raw = await execute(accessToken)
      assertBackendSuccess(raw)
      return raw
    } catch (refreshError) {
      tokenVault.clear()
      throw refreshError
    }
  }
}
export async function backendStreamRequest(
  service: BackendService,
  path: string,
  init: RequestInit = {},
  auth: AuthMode = 'required',
  timeoutMs = 190_000,
): Promise<Response> {
  const url = bases[service] + path
  const execute = (accessToken?: string) =>
    requestStream(
      url,
      {
        ...init,
        headers: {
          ...init.headers,
          ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        },
      },
      timeoutMs,
    )
  let accessToken = tokenVault.get()?.accessToken
  if (auth === 'required' && !accessToken) throw new ApiError('请先登录账号。', 401)
  try {
    return await execute(auth === 'none' ? undefined : accessToken)
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401 || auth === 'none') throw error
    try {
      const next = await refreshTokens()
      accessToken = next.accessToken
      return await execute(accessToken)
    } catch (refreshError) {
      tokenVault.clear()
      throw refreshError
    }
  }
}

export function int64Id(value: string): LosslessNumber {
  if (!/^[1-9]\d*$/.test(value)) throw new ApiError('编号格式不正确。')
  return new LosslessNumber(value)
}

export function jsonBody(value: unknown): RequestInit {
  const body = stringifyJson(value)
  if (!body) throw new ApiError('请求数据无法序列化。')
  return { method: 'POST', body }
}

export function parseTokenPair(raw: unknown): TokenPair {
  const token = objectData(raw, 'token')
  if (typeof token.accessToken !== 'string' || typeof token.refreshToken !== 'string')
    throw new ApiError('登录服务返回的凭证格式不正确。')
  return { accessToken: token.accessToken, refreshToken: token.refreshToken }
}

export function parseUserInfo(raw: unknown): UserInfo {
  const info = objectData(raw, 'info')
  const id = info.id
  const role = info.Role ?? info.role
  if (typeof id !== 'string' || typeof role !== 'number') throw new ApiError('用户资料返回格式不正确。')
  return {
    id,
    role,
    username: typeof info.username === 'string' ? info.username : '',
    email: typeof info.email === 'string' ? info.email : '',
    avatar: typeof info.avatar === 'string' ? safeAvatarUrl(info.avatar) : '',
    age: typeof info.age === 'number' ? info.age : 0,
    gender: typeof info.gender === 'number' ? info.gender : 0,
    selfIntroduction: typeof info.self_introduction === 'string' ? info.self_introduction : '',
    isBlacklisted: info.is_blacklisted === true,
  }
}

export function backendMessage(raw: unknown, fallback: string): string {
  if (typeof raw !== 'object' || raw === null) return fallback
  const root = raw as Record<string, unknown>
  for (const candidate of [root.response, root.resp, root]) {
    if (typeof candidate === 'object' && candidate !== null) {
      const message = (candidate as Record<string, unknown>).message
      if (typeof message === 'string' && message.trim()) return message
    }
  }
  return fallback
}
