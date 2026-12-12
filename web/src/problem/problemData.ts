// The part of the problem data that the editor reads (CON-04 §3.2, T-04).
// The full problem shape and the API path belong to F03 and CON-03; until they
// are agreed, the editor receives a loader function, so a fixture can be used.

export interface ProblemForEditor {
  id: string
  /** Starter template text. Absent or null means "no template". */
  starterTemplate?: string | null
}

export type LoadProblem = (problemId: string, signal: AbortSignal) => Promise<ProblemForEditor>

export type LoadResult =
  | { ok: true; problem: ProblemForEditor }
  | { ok: false; error: 'timeout' | 'failed' }

/**
 * Calls the loader once. No automatic retry (SPEC-F04 FR-13).
 * The timeout value is SPEC-F04 OQ-13 and is passed in by the caller.
 */
export async function loadProblemOnce(
  load: LoadProblem,
  problemId: string,
  timeoutMs: number,
): Promise<LoadResult> {
  const controller = new AbortController()
  let timedOut = false
  const timer = setTimeout(() => {
    timedOut = true
    controller.abort()
  }, timeoutMs)

  try {
    const problem = await Promise.race([
      load(problemId, controller.signal),
      new Promise<never>((_, reject) => {
        controller.signal.addEventListener('abort', () => reject(new Error('aborted')), { once: true })
      }),
    ])
    return { ok: true, problem }
  } catch {
    return { ok: false, error: timedOut ? 'timeout' : 'failed' }
  } finally {
    clearTimeout(timer)
  }
}
