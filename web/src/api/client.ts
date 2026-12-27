import type { ApiClientErrorCode, UserProfile, UserRole } from './types'

export const DEFAULT_API_TIMEOUT_MS = 10_000

const VALID_ROLES: ReadonlySet<string> = new Set<UserRole>(['learner', 'administrator'])

export class ApiError extends Error {
  readonly code: ApiClientErrorCode
  readonly status: number | null

  constructor(code: ApiClientErrorCode, message: string, status: number | null = null) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}

export interface ProfileRequestOptions {
  signal?: AbortSignal
  timeoutMs?: number
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isNullableString(value: unknown): value is string | null {
  return value === null || typeof value === 'string'
}

export function parseUserProfile(value: unknown): UserProfile | null {
  if (!isRecord(value)) {
    return null
  }
  if (typeof value.id !== 'string' || value.id.trim() === '') {
    return null
  }
  if (!isNullableString(value.email) || !isNullableString(value.display_name)) {
    return null
  }
  if (typeof value.role !== 'string' || !VALID_ROLES.has(value.role)) {
    return null
  }

  return {
    id: value.id,
    email: value.email,
    display_name: value.display_name,
    role: value.role as UserRole,
  }
}

function mapStatusError(status: number): ApiError {
  if (status === 401) {
    return new ApiError('unauthorized', 'Sign-in is no longer valid. Please sign in again.', status)
  }
  if (status === 503) {
    return new ApiError('service_unavailable', 'Authentication service unavailable.', status)
  }
  return new ApiError('unexpected_error', 'Could not load your profile.', status)
}

export async function fetchCurrentUser(accessToken: string, options: ProfileRequestOptions = {}): Promise<UserProfile> {
  if (accessToken.trim() === '') {
    throw new ApiError('unauthorized', 'Sign-in is no longer valid. Please sign in again.', 401)
  }

  const { signal, timeoutMs = DEFAULT_API_TIMEOUT_MS } = options
  if (signal?.aborted) {
    throw signal.reason ?? new DOMException('Aborted', 'AbortError')
  }

  const controller = new AbortController()
  let timedOut = false

  const onExternalAbort = () => controller.abort(signal?.reason)
  signal?.addEventListener('abort', onExternalAbort, { once: true })

  const timer = setTimeout(() => {
    timedOut = true
    controller.abort()
  }, timeoutMs)

  try {
    const response = await globalThis.fetch('/api/v1/me', {
      method: 'GET',
      headers: {
        Accept: 'application/json',
        Authorization: `Bearer ${accessToken}`,
      },
      signal: controller.signal,
    })

    if (!response.ok) {
      throw mapStatusError(response.status)
    }

    let payload: unknown
    try {
      payload = await response.json()
    } catch (err) {
      if (controller.signal.aborted) {
        throw err
      }
      throw new ApiError('invalid_response', 'Could not read your profile.', response.status)
    }

    const profile = parseUserProfile(payload)
    if (profile === null) {
      throw new ApiError('invalid_response', 'Could not read your profile.', response.status)
    }
    return profile
  } catch (err) {
    if (err instanceof ApiError) {
      throw err
    }
    if (timedOut) {
      throw new ApiError('timeout', 'Loading your profile timed out.')
    }
    if (signal?.aborted) {
      throw err
    }
    throw new ApiError('network_error', 'Could not reach the GoJudge API.')
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener('abort', onExternalAbort)
  }
}
