import { DEFAULT_API_TIMEOUT_MS } from './client'

export interface ProblemDetails {
  id: string
  title: string
  difficulty: number
  statement: string
  package: string
  symbol: string
  starter_template: string | null
}

export type ProblemApiErrorCode =
  | 'not_found'
  | 'service_unavailable'
  | 'network_error'
  | 'timeout'
  | 'invalid_response'
  | 'unexpected_error'

export class ProblemApiError extends Error {
  readonly code: ProblemApiErrorCode
  readonly status: number | null

  constructor(code: ProblemApiErrorCode, message: string, status: number | null = null) {
    super(message)
    this.name = 'ProblemApiError'
    this.code = code
    this.status = status
  }
}

export interface ProblemDetailsRequestOptions {
  signal?: AbortSignal
  timeoutMs?: number
}

export type ProblemDetailsLoader = (
  problemId: string,
  options?: ProblemDetailsRequestOptions,
) => Promise<ProblemDetails>

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value.trim() !== ''
}

function isNullableString(value: unknown): value is string | null {
  return value === null || typeof value === 'string'
}

/**
 * Validates the public problem-details payload and drops any unexpected fields.
 */
export function parseProblemDetails(value: unknown): ProblemDetails | null {
  if (!isRecord(value)) {
    return null
  }
  if (!isNonEmptyString(value.id) || !isNonEmptyString(value.title)) {
    return null
  }
  if (typeof value.difficulty !== 'number' || !Number.isInteger(value.difficulty)) {
    return null
  }
  if (typeof value.statement !== 'string') {
    return null
  }
  if (!isNonEmptyString(value.package) || !isNonEmptyString(value.symbol)) {
    return null
  }
  if (!isNullableString(value.starter_template)) {
    return null
  }

  return {
    id: value.id,
    title: value.title,
    difficulty: value.difficulty,
    statement: value.statement,
    package: value.package,
    symbol: value.symbol,
    starter_template: value.starter_template,
  }
}

function mapStatusError(status: number): ProblemApiError {
  if (status === 400 || status === 404) {
    return new ProblemApiError('not_found', 'Problem not found.', status)
  }
  if (status === 503) {
    return new ProblemApiError('service_unavailable', 'Problem details are temporarily unavailable.', status)
  }
  return new ProblemApiError('unexpected_error', 'Could not load this problem.', status)
}

export async function fetchProblemDetails(
  problemId: string,
  options: ProblemDetailsRequestOptions = {},
): Promise<ProblemDetails> {
  if (problemId.trim() === '') {
    throw new ProblemApiError('not_found', 'Problem not found.', 400)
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
    const response = await globalThis.fetch(`/api/v1/problems/${encodeURIComponent(problemId)}`, {
      method: 'GET',
      headers: {
        Accept: 'application/json',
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
      throw new ProblemApiError('invalid_response', 'Could not read problem details.', response.status)
    }

    const details = parseProblemDetails(payload)
    if (details === null || details.id.toLowerCase() !== problemId.trim().toLowerCase()) {
      throw new ProblemApiError('invalid_response', 'Could not read problem details.', response.status)
    }
    return details
  } catch (err) {
    if (err instanceof ProblemApiError) {
      throw err
    }
    if (timedOut) {
      throw new ProblemApiError('timeout', 'Loading problem details timed out.')
    }
    if (signal?.aborted) {
      throw err
    }
    throw new ProblemApiError('network_error', 'Could not reach the GoJudge API.')
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener('abort', onExternalAbort)
  }
}
