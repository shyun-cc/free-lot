export interface Lot {
  id: string
  code: string
  name: string
  currency: string
  timeZone: string
}

export interface Access {
  role: 'admin' | 'operator' | 'owner'
  lots: Lot[]
  plate?: string
  chargingEnabled: boolean
  demoPayments: boolean
}

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

export type Request = <T>(path: string, method?: 'GET' | 'POST' | 'PUT' | 'DELETE', body?: unknown, signal?: AbortSignal) => Promise<T>

export function client(token: string): Request {
  return async <T>(path: string, method = 'GET', body?: unknown, signal?: AbortSignal): Promise<T> => {
    const response = await fetch('/api/v1' + path, {
      method, signal, cache: 'no-store',
      headers: {
        Authorization: 'Bearer ' + token,
        ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    if (!response.ok) {
      const detail = await response.json().catch(() => null) as { error?: string } | null
      const messages: Record<number, string> = {
        400: '提交的数据不符合要求，请检查填写内容。',
        401: '凭据无效，请重新连接。',
        403: '该凭据无权访问此功能或车场。',
        404: '找不到该记录或功能尚未启用。',
        409: '数据已变更、存在冲突或被其他记录引用，请刷新后重试。',
      }
      throw new ApiError(response.status, messages[response.status] ?? detail?.error ?? '服务暂时不可用。')
    }
    return (response.status === 204 ? undefined : await response.json()) as T
  }
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message
  return '请求失败，请检查网络后重试。'
}

export function dateTime(value: string, zone: string): string {
  return new Intl.DateTimeFormat('zh-CN', {
    timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23',
  }).format(new Date(value))
}

export function money(minor: number, currency: string): string {
  const format = new Intl.NumberFormat('zh-CN', { style: 'currency', currency })
  return format.format(minor / 10 ** (format.resolvedOptions().maximumFractionDigits ?? 2))
}

export function localInput(date: Date): string {
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000)
  return local.toISOString().slice(0, 23)
}
