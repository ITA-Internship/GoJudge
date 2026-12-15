import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, fetchCurrentUser, parseUserProfile } from './client'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      'Content-Type': 'application/json',
      'Cache-Control': 'no-store',
    },
  })
}

afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('parseUserProfile', () => {
  it('accepts valid learner and administrator profiles and strips unknown fields', () => {
    expect(
      parseUserProfile({
        id: '6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c',
        email: 'learner@example.com',
        display_name: 'Learner',
        role: 'learner',
        extra: 'ignored',
      }),
    ).toEqual({
      id: '6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c',
      email: 'learner@example.com',
      display_name: 'Learner',
      role: 'learner',
    })

    expect(
      parseUserProfile({
        id: '9b2e4d10-8a7c-4f21-b63e-4c1a0e9f8d7b',
        email: null,
        display_name: null,
        role: 'administrator',
      }),
    ).toEqual({
      id: '9b2e4d10-8a7c-4f21-b63e-4c1a0e9f8d7b',
      email: null,
      display_name: null,
      role: 'administrator',
    })
  })

  it.each([
    null,
    'string',
    [],
    { id: '', email: null, display_name: null, role: 'learner' },
    { id: 'u1', email: 123, display_name: null, role: 'learner' },
    { id: 'u1', email: null, display_name: {}, role: 'learner' },
    { id: 'u1', email: null, display_name: null, role: 'superadmin' },
    { id: 'u1', email: undefined, display_name: null, role: 'learner' },
  ])('rejects invalid payload %o', (payload) => {
    expect(parseUserProfile(payload)).toBeNull()
  })
})

describe('fetchCurrentUser', () => {
  it('sends Bearer token to GET /api/v1/me without body or query params', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({
        id: '6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c',
        email: 'learner@example.com',
        display_name: 'Learner',
        role: 'learner',
      }),
    )

    const profile = await fetchCurrentUser('synthetic-access-token')

    expect(profile).toEqual({
      id: '6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c',
      email: 'learner@example.com',
      display_name: 'Learner',
      role: 'learner',
    })
    expect(fetchSpy).toHaveBeenCalledTimes(1)
    const [url, init] = fetchSpy.mock.calls[0]
    expect(url).toBe('/api/v1/me')
    expect(init?.method).toBe('GET')
    expect(init?.body).toBeUndefined()
    expect(init?.headers).toEqual({
      Accept: 'application/json',
      Authorization: 'Bearer synthetic-access-token',
    })
  })

  it('rejects blank access token without calling fetch', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    await expect(fetchCurrentUser('   ')).rejects.toMatchObject({ code: 'unauthorized', status: 401 })
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('aborts immediately without calling fetch when signal is already aborted', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    const controller = new AbortController()
    controller.abort()

    await expect(fetchCurrentUser('tok', { signal: controller.signal })).rejects.toMatchObject({ name: 'AbortError' })
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('maps 401 response strictly by status without leaking the bearer token', async () => {
    const secretToken = 'secret-bearer-token-value'
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({ error: { code: 'unauthorized', message: 'Authentication required.' } }, 401),
    )

    try {
      await fetchCurrentUser(secretToken)
      expect.unreachable('expected fetchCurrentUser to reject')
    } catch (err) {
      expect(err).toBeInstanceOf(ApiError)
      const apiErr = err as ApiError
      expect(apiErr.code).toBe('unauthorized')
      expect(apiErr.status).toBe(401)
      expect(apiErr.message).toBe('Sign-in is no longer valid. Please sign in again.')
      expect(apiErr.message).not.toContain(secretToken)
    }
  })

  it('maps 503 and other 5xx responses to safe fixed messages regardless of body', async () => {
    vi.spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(jsonResponse({ error: { code: 'proxy_error', message: 'internal stack trace' } }, 503))
      .mockResolvedValueOnce(new Response('Bad Gateway', { status: 502 }))

    await expect(fetchCurrentUser('tok')).rejects.toMatchObject({
      code: 'service_unavailable',
      status: 503,
      message: 'Authentication service unavailable.',
    })
    await expect(fetchCurrentUser('tok')).rejects.toMatchObject({
      code: 'unexpected_error',
      status: 502,
      message: 'Could not load your profile.',
    })
  })

  it('throws invalid_response on malformed JSON or invalid schema', async () => {
    vi.spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(jsonResponse({ id: 'u1', role: 'unknown' }, 200))
      .mockResolvedValueOnce(new Response('not-json', { status: 200 }))

    await expect(fetchCurrentUser('tok')).rejects.toMatchObject({ code: 'invalid_response', status: 200 })
    await expect(fetchCurrentUser('tok')).rejects.toMatchObject({ code: 'invalid_response', status: 200 })
  })

  it('maps network failure and timeout to distinct ApiError codes', async () => {
    vi.spyOn(globalThis, 'fetch').mockRejectedValueOnce(new TypeError('Failed to fetch'))
    await expect(fetchCurrentUser('tok')).rejects.toMatchObject({ code: 'network_error', status: null })

    vi.useFakeTimers()
    vi.spyOn(globalThis, 'fetch').mockImplementationOnce(
      (_url, init) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')))
        }),
    )

    const pending = fetchCurrentUser('tok', { timeoutMs: 50 })
    const assertion = expect(pending).rejects.toMatchObject({ code: 'timeout' })
    await vi.advanceTimersByTimeAsync(50)
    await assertion
  })

  it('propagates in-flight caller abort without mapping to network_error', async () => {
    const controller = new AbortController()
    vi.spyOn(globalThis, 'fetch').mockImplementation(
      (_url, init) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')))
        }),
    )

    const pending = fetchCurrentUser('tok', { signal: controller.signal })
    controller.abort()
    await expect(pending).rejects.toMatchObject({ name: 'AbortError' })
  })
})
