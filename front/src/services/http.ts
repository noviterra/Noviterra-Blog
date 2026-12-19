import { parse } from 'lossless-json'

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status?: number,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}
/** Preserve large integer literals before JS can round Go int64 Snowflake IDs. */
export function parseApiJson(text: string): unknown {
  return parse(text, undefined, (literal: string) => {
    const value = Number(literal)
    return /^-?\d+$/.test(literal) && !Number.isSafeInteger(value) ? literal : value
  }) as unknown
}
function httpErrorMessage(body: string): string | undefined {
  try {
    const raw = parseApiJson(body)
    if (typeof raw !== 'object' || raw === null) return
    const root = raw as Record<string, unknown>
    for (const candidate of [root.response, root.resp, root]) {
      if (typeof candidate !== 'object' || candidate === null) continue
      const value = candidate as Record<string, unknown>
      for (const key of ['message', 'error']) {
        const message = value[key]
        if (typeof message === 'string' && message.trim()) return message.trim()
      }
    }
  } catch {
    // Gateways sometimes return plain text or HTML; use the status-specific fallback instead.
  }
}
function httpStatusFallback(status: number): string {
  if (status === 401) return '登录状态已失效，请重新登录。'
  if (status === 403) return '当前账号没有执行此操作的权限。'
  if (status === 404) return '请求的内容暂时找不到了。'
  return '服务暂不可用，请稍后重试。'
}
export async function requestJson(
  url: string,
  options: RequestInit = {},
  timeoutMs = 12_000,
): Promise<unknown> {
  const timeout = AbortSignal.timeout(timeoutMs)
  const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout
  let response: Response
  const headers = new Headers(options.headers)
  headers.set('Accept', 'application/json')
  if (
    options.body &&
    !(typeof FormData !== 'undefined' && options.body instanceof FormData) &&
    !headers.has('Content-Type')
  )
    headers.set('Content-Type', 'application/json')
  try {
    response = await fetch(url, { ...options, headers, signal, credentials: 'omit' })
  } catch {
    if (options.signal?.aborted) throw options.signal.reason
    if (timeout.aborted) throw new ApiError('请求超时了，请稍后再试。')
    throw new ApiError('暂时连接不上服务，请检查服务地址或稍后重试。')
  }
  let body: string
  try {
    body = await response.text()
  } catch {
    if (options.signal?.aborted) throw options.signal.reason
    if (timeout.aborted) throw new ApiError('请求超时了，请稍后再试。')
    throw new ApiError('连接中断，请稍后重试。')
  }
  if (!response.ok) {
    throw new ApiError(
      httpErrorMessage(body) || httpStatusFallback(response.status),
      response.status,
    )
  }
  try {
    return parseApiJson(body)
  } catch {
    throw new ApiError('服务返回了无法识别的数据。')
  }
}
export async function requestStream(
  url: string,
  options: RequestInit = {},
  timeoutMs = 190_000,
): Promise<Response> {
  const timeout = AbortSignal.timeout(timeoutMs)
  const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout
  const headers = new Headers(options.headers)
  headers.set('Accept', 'text/event-stream')
  if (
    options.body &&
    !(typeof FormData !== 'undefined' && options.body instanceof FormData) &&
    !headers.has('Content-Type')
  )
    headers.set('Content-Type', 'application/json')
  let response: Response
  try {
    response = await fetch(url, { ...options, headers, signal, credentials: 'omit' })
  } catch {
    if (options.signal?.aborted) throw options.signal.reason
    if (timeout.aborted) throw new ApiError('请求超时了，请稍后再试。')
    throw new ApiError('暂时连接不上服务，请检查服务地址或稍后重试。')
  }
  if (!response.ok) {
    let body = ''
    try {
      body = await response.text()
    } catch {
      /* Fall back to the status message if the error body cannot be read. */
    }
    throw new ApiError(
      httpErrorMessage(body) || httpStatusFallback(response.status),
      response.status,
    )
  }
  return response
}
export function errorMessage(error: unknown): string {
  return error instanceof ApiError ? error.message : '加载时遇到一点问题，请稍后重试。'
}
