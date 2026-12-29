import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import {
  CATALOGUE_TIMEOUT_MS,
  loadPageWithTimeout,
  type CatalogueEntry,
  type LoadCataloguePage,
  type SolvedState,
} from './catalogueData'
import { DifficultyBadge } from '../shared/DifficultyBadge'
import { problemPath } from '../routing/paths'

/** SPEC-F02 FR-11: the server rejects a search longer than this after trimming. */
const MAX_QUERY_LENGTH = 100

/**
 * Applies the FR-11 limit to the trimmed text: leading spaces are kept as typed
 * and not counted, so pasting "   term" never cuts the end of the term.
 */
function limitQuery(value: string): string {
  const leading = value.length - value.trimStart().length
  return value.slice(0, leading + MAX_QUERY_LENGTH)
}

/** One request. A new object is created for every run, so it also identifies the run. */
interface ListRequest {
  q: string
  pageToken: string
  /** Rows of the earlier pages; empty for the first page. */
  previous: CatalogueEntry[]
}

type ListResult =
  | { kind: 'ready'; problems: CatalogueEntry[]; nextPageToken: string }
  | { kind: 'error' }

const firstPage = (q: string): ListRequest => ({ q, pageToken: '', previous: [] })

/** Adds a page without repeating a problem that moved between two requests (AC-14). */
function appendPage(previous: CatalogueEntry[], page: CatalogueEntry[]): CatalogueEntry[] {
  const shown = new Set(previous.map((p) => p.id))
  return [...previous, ...page.filter((p) => !shown.has(p.id))]
}

export interface CataloguePageProps {
  /** Must be a stable reference: a new function on every render reloads forever. */
  loadPage: LoadCataloguePage
  timeoutMs?: number
}

export function CataloguePage({ loadPage, timeoutMs = CATALOGUE_TIMEOUT_MS }: CataloguePageProps) {
  const [input, setInput] = useState('')
  const [request, setRequest] = useState(() => firstPage(''))
  // The result is stored with its request. A result of an earlier search is
  // never shown for the current one.
  const [loaded, setLoaded] = useState<{ request: ListRequest; result: ListResult } | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    const { q, pageToken, previous } = request
    loadPageWithTimeout(loadPage, { q, pageToken }, timeoutMs, controller.signal).then(
      (page) => {
        if (!controller.signal.aborted) {
          const problems = appendPage(previous, page.problems)
          setLoaded({ request, result: { kind: 'ready', problems, nextPageToken: page.nextPageToken } })
        }
      },
      () => {
        if (!controller.signal.aborted) {
          setLoaded({ request, result: { kind: 'error' } })
        }
      },
    )
    return () => controller.abort()
  }, [request, loadPage, timeoutMs])

  const result = loaded?.request === request ? loaded.result : null

  const search = (event: FormEvent) => {
    event.preventDefault()
    setRequest(firstPage(input.trim()))
  }

  const clear = () => {
    setInput('')
    setRequest(firstPage(''))
  }

  return (
    <main className="catalogue">
      <h1 className="catalogue-title">Problems</h1>

      <form role="search" className="catalogue-search" onSubmit={search}>
        <input
          type="search"
          aria-label="Search by title"
          placeholder="Search by title"
          value={input}
          onChange={(e) => setInput(limitQuery(e.target.value))}
        />
        <button type="submit">Search</button>
        {(input !== '' || request.q !== '') && (
          <button type="button" onClick={clear}>
            Clear
          </button>
        )}
      </form>

      <CatalogueList
        request={request}
        result={result}
        onLoadMore={(problems, pageToken) => setRequest({ q: request.q, pageToken, previous: problems })}
        onRetry={() => setRequest(firstPage(request.q))}
      />
    </main>
  )
}

interface CatalogueListProps {
  request: ListRequest
  /** null while the request is running. */
  result: ListResult | null
  onLoadMore: (problems: CatalogueEntry[], pageToken: string) => void
  onRetry: () => void
}

function CatalogueList({ request, result, onLoadMore, onRetry }: CatalogueListProps) {
  if (result?.kind === 'error') {
    // FR-19: rows of earlier pages are not shown next to an error. "Try again"
    // starts from the first page, so a rejected page token cannot fail forever.
    return (
      <div role="alert" className="card panel-state panel-error">
        <p>The problems could not be loaded.</p>
        <button type="button" onClick={onRetry}>
          Try again
        </button>
      </div>
    )
  }

  const loadingMore = result === null && request.previous.length > 0
  if (result === null && !loadingMore) {
    return (
      <p role="status" className="card panel-state panel-loading">
        Loading problems…
      </p>
    )
  }

  const problems = result?.problems ?? request.previous
  const nextPageToken = result?.nextPageToken ?? ''

  if (problems.length === 0) {
    return (
      <p role="status" className="card panel-state">
        {request.q === '' ? 'There are no problems yet.' : 'No problems match your search.'}
      </p>
    )
  }

  return (
    <>
      <table className="card catalogue-table">
        <thead>
          <tr>
            <th scope="col">Title</th>
            <th scope="col">Difficulty</th>
            <th scope="col">Status</th>
          </tr>
        </thead>
        <tbody>
          {problems.map((problem) => (
            <tr key={problem.id}>
              <td>
                <Link to={problemPath(problem.id)}>{problem.title}</Link>
              </td>
              <td>
                <DifficultyBadge difficulty={problem.difficulty} />
              </td>
              <td>
                <SolvedMarker state={problem.solvedState} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p role="status" className="catalogue-count">
        {loadingMore ? 'Loading more problems…' : `Problems shown: ${problems.length}`}
      </p>
      {(loadingMore || nextPageToken !== '') && (
        <button
          type="button"
          className="catalogue-more"
          disabled={loadingMore}
          onClick={() => onLoadMore(problems, nextPageToken)}
        >
          Load more
        </button>
      )}
    </>
  )
}

/** FR-16: no marker for `unknown`, which is every entry until F02-04. */
function SolvedMarker({ state }: { state: SolvedState }) {
  switch (state) {
    case 'solved':
      return <span className="pill pill-ok">Solved</span>
    case 'unsolved':
      return <span className="pill pill-muted">Not solved</span>
    case 'unknown':
      return null
  }
}
