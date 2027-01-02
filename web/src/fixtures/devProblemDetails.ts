import { ProblemApiError, type ProblemDetails, type ProblemDetailsLoader } from '../api/problems'
import { SEARCH_FIXTURES } from './catalogue'
import { BINARY_SEARCH_PROBLEM, SUM_HANDLER_PROBLEM } from './problemDetails'

// Dev-only adapter for `npm run dev:fixtures` so clicking Binary Search in the
// fixture catalogue opens consistent problem details without a running backend.
// Excluded from production builds via import.meta.env.MODE === 'fixtures'.

const catalogueBinarySearch = SEARCH_FIXTURES.find((entry) => entry.title === 'Binary Search')

const DEMO_PROBLEMS: readonly ProblemDetails[] = [
  ...(catalogueBinarySearch
    ? [
        {
          ...BINARY_SEARCH_PROBLEM,
          id: catalogueBinarySearch.id,
          title: catalogueBinarySearch.title,
          difficulty: catalogueBinarySearch.difficulty,
        },
      ]
    : []),
  BINARY_SEARCH_PROBLEM,
  SUM_HANDLER_PROBLEM,
]

const DEMO_PROBLEMS_BY_ID = new Map<string, ProblemDetails>(
  DEMO_PROBLEMS.map((problem) => [problem.id.toLowerCase(), problem]),
)

function waitWithSignal(delayMs: number, signal?: AbortSignal): Promise<void> {
  if (signal?.aborted) {
    return Promise.reject(signal.reason ?? new DOMException('Aborted', 'AbortError'))
  }
  return new Promise((resolve, reject) => {
    const onAbort = () => {
      clearTimeout(timer)
      reject(signal?.reason ?? new DOMException('Aborted', 'AbortError'))
    }
    const timer = setTimeout(() => {
      signal?.removeEventListener('abort', onAbort)
      resolve()
    }, delayMs)
    signal?.addEventListener('abort', onAbort, { once: true })
  })
}

export function createDevProblemDetailsLoader(scenario: string | null, delayMs = 250): ProblemDetailsLoader {
  return async (problemId, options = {}) => {
    const { signal } = options
    if (signal?.aborted) {
      throw signal.reason ?? new DOMException('Aborted', 'AbortError')
    }

    if (scenario === 'slow') {
      return new Promise<never>((_resolve, reject) => {
        signal?.addEventListener(
          'abort',
          () => reject(signal.reason ?? new DOMException('Aborted', 'AbortError')),
          { once: true },
        )
      })
    }

    if (delayMs > 0) {
      await waitWithSignal(delayMs, signal)
    }

    if (scenario === 'error') {
      throw new ProblemApiError('service_unavailable', 'Problem details are temporarily unavailable.', 503)
    }

    const match = DEMO_PROBLEMS_BY_ID.get(problemId.trim().toLowerCase())
    if (!match) {
      throw new ProblemApiError('not_found', 'Problem not found.', 404)
    }

    return match
  }
}
