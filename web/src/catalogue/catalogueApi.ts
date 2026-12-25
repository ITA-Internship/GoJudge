import {
  CatalogueApiError,
  type CatalogueEntry,
  type CataloguePageData,
  type LoadCataloguePage,
  type SolvedState,
} from './catalogueData'

// Client for GET /api/v1/problems (SPEC-F02 §7.1). The endpoint is public, so no
// token is sent (FR-07). ETag and Cache-Control (FR-14) are handled by the browser.
// Failures use CatalogueApiError. The page shows one fixed message for all of
// them (FR-19), so the code is only for diagnosis.

const PROBLEMS_PATH = '/api/v1/problems'
const SOLVED_STATES: readonly unknown[] = ['solved', 'unsolved', 'unknown'] satisfies SolvedState[]

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function invalid(what: string): CatalogueApiError {
  return new CatalogueApiError('invalid_response', `catalogue response: invalid ${what}`)
}

function parseEntry(raw: unknown): CatalogueEntry {
  if (
    !isRecord(raw) ||
    typeof raw.id !== 'string' ||
    raw.id === '' ||
    typeof raw.title !== 'string' ||
    !Number.isInteger(raw.difficulty) ||
    !SOLVED_STATES.includes(raw.solved_state)
  ) {
    throw invalid('entry')
  }
  // Only the contract fields are copied: anything else never reaches the page.
  return {
    id: raw.id,
    title: raw.title,
    difficulty: raw.difficulty as number,
    solvedState: raw.solved_state as SolvedState,
  }
}

/** Checks the response against the contract. A mismatch is an error, not an empty list. */
export function parseCataloguePage(raw: unknown): CataloguePageData {
  if (!isRecord(raw) || !Array.isArray(raw.problems) || typeof raw.next_page_token !== 'string') {
    throw invalid('page')
  }
  return { problems: raw.problems.map(parseEntry), nextPageToken: raw.next_page_token }
}

/** baseUrl is empty in the browser (same origin) and set only by the integration test. */
export function createApiLoader(baseUrl = ''): LoadCataloguePage {
  return async ({ q, pageToken }, signal) => {
    const params = new URLSearchParams()
    if (q !== '') {
      params.set('q', q)
    }
    if (pageToken !== '') {
      params.set('page_token', pageToken)
    }
    const search = params.size > 0 ? `?${params}` : ''

    let response: Response
    try {
      response = await fetch(`${baseUrl}${PROBLEMS_PATH}${search}`, {
        headers: { Accept: 'application/json' },
        signal,
      })
    } catch (err) {
      if (signal.aborted) {
        throw err
      }
      throw new CatalogueApiError('network_error', 'Could not reach the GoJudge API.')
    }

    if (!response.ok) {
      const code = response.status === 503 ? 'service_unavailable' : 'unexpected_error'
      throw new CatalogueApiError(code, `catalogue request failed with status ${response.status}`, response.status)
    }

    let body: unknown
    try {
      body = await response.json()
    } catch (err) {
      if (signal.aborted) {
        throw err
      }
      throw invalid('page')
    }
    return parseCataloguePage(body)
  }
}
