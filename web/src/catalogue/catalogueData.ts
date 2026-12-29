// Catalogue data as the UI uses it (SPEC-F02 §7.1) and the request with its
// time limit. Where the data comes from (API or fixtures) is the loader's job.

export type SolvedState = 'solved' | 'unsolved' | 'unknown'

/** SPEC-F02 FR-03: an entry has exactly these fields. */
export interface CatalogueEntry {
  id: string
  title: string
  difficulty: number
  solvedState: SolvedState
}

export interface CataloguePageData {
  problems: CatalogueEntry[]
  /** Opaque. An empty string means the last page. */
  nextPageToken: string
}

export interface CatalogueQuery {
  /** Title search, already trimmed. An empty string means no search. */
  q: string
  /** An empty string means the first page. */
  pageToken: string
}

export type LoadCataloguePage = (query: CatalogueQuery, signal: AbortSignal) => Promise<CataloguePageData>

/** SPEC-F02 FR-20, NFR-06: the catalogue request must finish within 10 seconds. */
export const CATALOGUE_TIMEOUT_MS = 10_000

export type CatalogueErrorCode = 'network_error' | 'service_unavailable' | 'unexpected_error' | 'invalid_response'

/** A failed catalogue request. The page shows one message for all codes (FR-19); the code is for diagnosis. */
export class CatalogueApiError extends Error {
  readonly code: CatalogueErrorCode
  readonly status: number | null

  constructor(code: CatalogueErrorCode, message: string, status: number | null = null) {
    super(message)
    this.name = 'CatalogueApiError'
    this.code = code
    this.status = status
  }
}

/**
 * Calls the loader once and rejects after timeoutMs or when the caller aborts.
 * The race makes the limit hold even if a loader ignores its signal.
 */
export async function loadPageWithTimeout(
  load: LoadCataloguePage,
  query: CatalogueQuery,
  timeoutMs: number,
  callerSignal: AbortSignal,
): Promise<CataloguePageData> {
  const controller = new AbortController()
  const abort = () => controller.abort()
  const timer = setTimeout(abort, timeoutMs)
  callerSignal.addEventListener('abort', abort, { once: true })

  try {
    return await Promise.race([
      load(query, controller.signal),
      new Promise<never>((_, reject) => {
        controller.signal.addEventListener('abort', () => reject(new Error('catalogue request aborted')), {
          once: true,
        })
      }),
    ])
  } finally {
    clearTimeout(timer)
    callerSignal.removeEventListener('abort', abort)
  }
}
