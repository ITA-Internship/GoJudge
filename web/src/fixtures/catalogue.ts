import { parseCataloguePage } from '../catalogue/catalogueApi'
import type { LoadCataloguePage } from '../catalogue/catalogueData'

// Contract fixtures for the catalogue (SPEC-F02 §7.1). They stand in for F02-02
// until it exists: `npm run dev:fixtures` and the component tests use them.
// They are never part of `npm run build`.

interface ApiEntry {
  id: string
  title: string
  difficulty: number
  solved_state: 'unknown'
}

const entry = (n: number, title: string, difficulty: number): ApiEntry => ({
  id: `00000000-0000-4000-8000-${String(n).padStart(12, '0')}`,
  title,
  difficulty,
  solved_state: 'unknown',
})

/** The three titles of SPEC-F02 AC-11 and AC-15. */
export const SEARCH_FIXTURES: ApiEntry[] = [
  entry(1, 'Sum of Digits', 800),
  entry(2, 'Two Sum', 900),
  entry(3, 'Binary Search', 1000),
]

/** 25 published problems in the FR-08 order (AC-14). */
export const CATALOGUE_FIXTURES: ApiEntry[] = [
  ...SEARCH_FIXTURES,
  ...Array.from({ length: 22 }, (_, i) =>
    entry(i + 4, `Practice Problem ${String(i + 1).padStart(2, '0')}`, 1100 + i * 100),
  ),
]

const PAGE_SIZE = 20
const words = (text: string) => text.toLowerCase().split(/[^\p{L}\p{N}]+/u).filter(Boolean)

/** Answers like the endpoint: title search (FR-11) and pages of 20 (FR-09). */
export function fixtureResponse(entries: ApiEntry[], q: string, pageToken: string) {
  const wanted = words(q)
  const matches = entries.filter((e) => wanted.every((w) => words(e.title).some((t) => t.startsWith(w))))
  const start = pageToken === '' ? 0 : Number(pageToken)
  const end = start + PAGE_SIZE
  return { problems: matches.slice(start, end), next_page_token: end < matches.length ? String(end) : '' }
}

export function createFixtureLoader(entries: ApiEntry[]): LoadCataloguePage {
  return async ({ q, pageToken }) => parseCataloguePage(fixtureResponse(entries, q, pageToken))
}

/**
 * Loader for `npm run dev:fixtures`. The address selects what to check by hand:
 * ?fixture=empty, ?fixture=error, ?fixture=more-error (the second page fails) or
 * ?fixture=slow (no answer, so the page gives up after 10 seconds).
 */
export function createDevLoader(scenario: string | null): LoadCataloguePage {
  const load = createFixtureLoader(scenario === 'empty' ? [] : CATALOGUE_FIXTURES)
  return async (query, signal) => {
    if (scenario === 'slow') {
      return new Promise<never>(() => {})
    }
    await new Promise((resolve) => setTimeout(resolve, 400))
    if (scenario === 'error' || (scenario === 'more-error' && query.pageToken !== '')) {
      throw new Error('fixture: the catalogue is unavailable')
    }
    return load(query, signal)
  }
}
