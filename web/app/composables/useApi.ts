import { browserEnglish } from '~/utils/lang'
import { serverMessages } from '~/utils/serverMessages'

export class ApiError extends Error {
  status: number

  constructor(message: string, status = 0) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export interface ApiOptions {
  method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'
  body?: Record<string, unknown>
  query?: Record<string, string | number | boolean | undefined>
}

export function useApi() {
  async function request<T>(path: string, opts: ApiOptions = {}): Promise<T> {
    const method = opts.method ?? 'GET'
    const headers: Record<string, string> = {
      'Accept': 'application/json',
      // The server writes its e-mails in this language.
      'Accept-Language': browserEnglish ? 'en' : 'cs',
    }
    if (method !== 'GET') {
      // Backend enforces Content-Type: application/json on every non-GET API request.
      headers['Content-Type'] = 'application/json'
    }

    try {
      return await $fetch<T>(path, {
        baseURL: '/api/v1',
        credentials: 'same-origin',
        method,
        headers,
        body: method !== 'GET' ? (opts.body ?? {}) : undefined,
        query: opts.query,
      })
    }
    catch (err: unknown) {
      const fetchErr = err as {
        status?: number
        statusCode?: number
        data?: { error?: unknown }
        response?: { status?: number, _data?: { error?: unknown } }
      }
      const status = fetchErr.status ?? fetchErr.statusCode ?? fetchErr.response?.status ?? 0
      const serverMsg = fetchErr.data?.error ?? fetchErr.response?._data?.error
      if (typeof serverMsg === 'string' && serverMsg.trim().length > 0) {
        throw new ApiError(browserEnglish ? serverMessages[serverMsg] ?? 'The server refused the request.' : serverMsg, status)
      }
      throw new ApiError(browserEnglish ? 'Could not reach the server. Please try again.' : 'Nepodařilo se spojit se serverem. Zkuste to prosím znovu.', status)
    }
  }

  return { request }
}
