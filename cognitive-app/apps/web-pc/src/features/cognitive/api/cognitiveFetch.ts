import { getToken, silentRefreshToken } from '@dintal/auth'

let refreshInFlight: Promise<boolean> | null = null

function isCognitiveApiRequest(input: RequestInfo | URL): boolean {
  const rawUrl = input instanceof Request ? input.url : input.toString()
  const origin = typeof window === 'undefined' ? 'http://localhost' : window.location.origin
  const url = new URL(rawUrl, origin)
  return url.origin === origin && (url.pathname === '/api' || url.pathname.startsWith('/api/'))
}

function withAccessToken(input: RequestInfo | URL, init: RequestInit, token: string | null): RequestInit {
  const headers = new Headers(input instanceof Request ? input.headers : undefined)
  new Headers(init.headers).forEach((value, key) => headers.set(key, value))
  if (token && !headers.has('Authorization')) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  return { ...init, headers }
}

async function refreshOnce(): Promise<boolean> {
  if (!refreshInFlight) {
    refreshInFlight = silentRefreshToken().finally(() => {
      refreshInFlight = null
    })
  }
  return refreshInFlight
}

/**
 * Cognitive API fetch boundary. It adds the Keycloak access token to same-origin
 * /api requests and retries once after a coordinated silent refresh on 401.
 */
export async function cognitiveFetch(input: RequestInfo | URL, init: RequestInit = {}): Promise<Response> {
  if (!isCognitiveApiRequest(input)) {
    return fetch(input, init)
  }

  const token = getToken()
  const response = await fetch(input, withAccessToken(input, init, token))
  if (response.status !== 401 || !token || init.signal?.aborted) {
    return response
  }

  if (!(await refreshOnce())) {
    return response
  }
  return fetch(input, withAccessToken(input, init, getToken()))
}
