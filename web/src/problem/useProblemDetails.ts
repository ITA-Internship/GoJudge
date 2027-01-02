import { useCallback, useEffect, useState } from 'react'
import { ProblemApiError, type ProblemDetails, type ProblemDetailsLoader } from '../api/problems'

export type ProblemDetailsLoadResult =
  | { kind: 'loaded'; problem: ProblemDetails }
  | { kind: 'not_found' }
  | { kind: 'error'; message: string }

export interface UseProblemDetailsResult {
  result: ProblemDetailsLoadResult | null
  retrying: boolean
  retry: () => void
}

/**
 * Loads public problem details with cancellation, manual retry, and a UI
 * deadline guard that holds even when a custom loader ignores AbortSignal.
 */
export function useProblemDetails(
  problemId: string,
  loadDetails: ProblemDetailsLoader,
  timeoutMs: number,
): UseProblemDetailsResult {
  const [attempt, setAttempt] = useState(0)
  const [loaded, setLoaded] = useState<{ attempt: number; result: ProblemDetailsLoadResult } | null>(null)

  useEffect(() => {
    let active = true
    let timedOut = false
    const controller = new AbortController()
    // Keep a UI-level deadline alongside fetchProblemDetails's network timeout
    // so custom loaders that ignore AbortSignal still fail cleanly after timeoutMs.
    const timer = setTimeout(() => {
      timedOut = true
      controller.abort()
      if (active) {
        setLoaded({
          attempt,
          result: { kind: 'error', message: 'Loading problem details timed out.' },
        })
      }
    }, timeoutMs)

    loadDetails(problemId, { signal: controller.signal, timeoutMs })
      .then((problem) => {
        if (!active || timedOut) {
          return
        }
        setLoaded({ attempt, result: { kind: 'loaded', problem } })
      })
      .catch((err: unknown) => {
        if (!active || timedOut) {
          return
        }
        if (err instanceof ProblemApiError && err.code === 'not_found') {
          setLoaded({ attempt, result: { kind: 'not_found' } })
          return
        }
        const message = err instanceof ProblemApiError ? err.message : 'Could not load this problem.'
        setLoaded({ attempt, result: { kind: 'error', message } })
      })
      .finally(() => {
        clearTimeout(timer)
      })

    return () => {
      active = false
      clearTimeout(timer)
      controller.abort()
    }
  }, [attempt, problemId, loadDetails, timeoutMs])

  const retry = useCallback(() => {
    setAttempt((n) => n + 1)
  }, [])

  const result = loaded?.attempt === attempt ? loaded.result : null

  return {
    result,
    retrying: attempt > 0,
    retry,
  }
}
