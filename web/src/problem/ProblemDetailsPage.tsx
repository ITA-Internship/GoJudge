import { useCallback, useEffect, useRef, useState, type CSSProperties } from 'react'
import { Link, useParams } from 'react-router'
import { DEFAULT_API_TIMEOUT_MS } from '../api/client'
import {
  fetchProblemDetails,
  ProblemApiError,
  type ProblemDetails,
  type ProblemDetailsLoader,
} from '../api/problems'
import { useAuth } from '../auth/AuthContext'
import { EditorPanel } from '../editor/EditorPanel'
import { utf8ByteLength } from '../editor/sourceRules'
import { getDifficultyInfo } from './difficulty'
import type { LoadProblem } from './problemData'
import { StatementView } from './StatementView'

const DEFAULT_MAX_SOURCE_BYTES = 64 * 1024
const DEFAULT_BLANK_POLICY = 'whitespace-is-blank' as const

// Width limits of the description panel; the editor keeps at least EDITOR_MIN_WIDTH.
const SIDE_MIN_WIDTH = 280
const EDITOR_MIN_WIDTH = 360
const SPLITTER_WIDTH = 8
const DEFAULT_SIDE_WIDTH = 440
const RESIZE_STEP = 24

const formatBytes = (n: number) => n.toLocaleString('en-US')

type PageLoadResult =
  | { kind: 'loaded'; problem: ProblemDetails }
  | { kind: 'not_found' }
  | { kind: 'error'; message: string }

export interface ProblemDetailsPageProps {
  problemId?: string
  loadDetails?: ProblemDetailsLoader
  timeoutMs?: number
  cataloguePath?: string
}

interface ProblemWorkspaceProps {
  problem: ProblemDetails
  timeoutMs: number
  cataloguePath: string
}

interface ProblemDetailsContentProps {
  problemId: string
  loadDetails: ProblemDetailsLoader
  timeoutMs: number
  cataloguePath: string
}

function ProblemNotFoundState({ cataloguePath }: { cataloguePath: string }) {
  return (
    <main className="page-state" aria-label="Problem not found">
      <section className="card page-state-card" role="status">
        <h1 className="page-state-title">Problem not found</h1>
        <p className="page-state-text">This problem does not exist or is not currently available.</p>
        <div className="page-state-actions">
          <Link className="action-link" to={cataloguePath}>
            Back to catalogue
          </Link>
        </div>
      </section>
    </main>
  )
}

function ProblemWorkspace({ problem, timeoutMs, cataloguePath }: ProblemWorkspaceProps) {
  const { state: authState, signIn, retryProfile } = useAuth()
  const [info, setInfo] = useState({ bytes: 0, blank: true })
  const workspace = useRef<HTMLElement>(null)
  const [sideWidth, setSideWidth] = useState(DEFAULT_SIDE_WIDTH)
  const [maxSideWidth, setMaxSideWidth] = useState(DEFAULT_SIDE_WIDTH)
  const [resizing, setResizing] = useState(false)

  // Hand the already-fetched starter template to EditorPanel so it makes no extra request.
  const loadEditorProblem = useCallback<LoadProblem>(
    async () => ({
      id: problem.id,
      starterTemplate: problem.starter_template,
    }),
    [problem.id, problem.starter_template],
  )

  const difficulty = getDifficultyInfo(problem.difficulty)
  const usedPercent = Math.min(100, (info.bytes / DEFAULT_MAX_SOURCE_BYTES) * 100)

  const resizeTo = (width: number) => {
    const total = workspace.current?.clientWidth ?? 0
    if (total <= 0) {
      return
    }
    const maxWidth = Math.max(SIDE_MIN_WIDTH, total - SPLITTER_WIDTH - EDITOR_MIN_WIDTH)
    setMaxSideWidth(maxWidth)
    setSideWidth(Math.round(Math.max(SIDE_MIN_WIDTH, Math.min(width, maxWidth))))
  }

  return (
    <main
      ref={workspace}
      className={resizing ? 'workspace workspace-resizing' : 'workspace'}
      style={{ '--side-width': `${sideWidth}px` } as CSSProperties}
    >
      <aside className="card problem-card" aria-label="Problem details">
        <div className="card-tabs">
          <span className="tab tab-active">Description</span>
          <Link className="card-back-link" to={cataloguePath}>
            All problems
          </Link>
        </div>

        <div className="problem-body">
          <h1 className="problem-title">{problem.title}</h1>
          <div className="tags">
            <span
              className={`tag difficulty-badge difficulty-${difficulty.level}`}
              title={`Difficulty rating: ${problem.difficulty}`}
            >
              {difficulty.label}
            </span>
          </div>

          <dl className="facts problem-contract" aria-label="Submission contract">
            <div>
              <dt>Package</dt>
              <dd>{problem.package}</dd>
            </div>
            <div>
              <dt>Symbol</dt>
              <dd>{problem.symbol}</dd>
            </div>
          </dl>

          <StatementView statement={problem.statement} />
        </div>
      </aside>

      <div
        className="splitter"
        role="separator"
        aria-orientation="vertical"
        aria-label="Resize panels"
        aria-valuemin={SIDE_MIN_WIDTH}
        aria-valuemax={Math.max(maxSideWidth, sideWidth)}
        aria-valuenow={sideWidth}
        tabIndex={0}
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId)
          setResizing(true)
        }}
        onPointerMove={(e) => {
          if (e.currentTarget.hasPointerCapture(e.pointerId)) {
            resizeTo(e.clientX - (workspace.current?.getBoundingClientRect().left ?? 0))
          }
        }}
        onPointerUp={() => setResizing(false)}
        onPointerCancel={() => setResizing(false)}
        onKeyDown={(e) => {
          if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
            e.preventDefault()
            resizeTo(sideWidth + (e.key === 'ArrowLeft' ? -RESIZE_STEP : RESIZE_STEP))
          }
        }}
      />

      <section className="card editor-card" aria-label="Solution workspace">
        <div className="card-tabs">
          <span className="tab tab-active">solution.go</span>
          <span className="lang-badge">Go</span>
        </div>

        <div className="editor-body">
          {authState.status === 'authenticated' && (
            <EditorPanel
              key={problem.id}
              problemId={problem.id}
              loadProblem={loadEditorProblem}
              timeoutMs={timeoutMs}
              maxSourceBytes={DEFAULT_MAX_SOURCE_BYTES}
              blankPolicy={DEFAULT_BLANK_POLICY}
              onContentChange={(text, blank) => setInfo({ bytes: utf8ByteLength(text), blank })}
            />
          )}

          {authState.status === 'loading' && (
            <p role="status" className="panel-state panel-loading">
              Checking sign-in status…
            </p>
          )}

          {authState.status === 'signed-out' && (
            <div className="panel-state editor-gate">
              <p className="editor-gate-title">Sign in to solve this problem</p>
              <p className="editor-gate-hint">Sign in to open the Go editor and write your solution.</p>
              <button type="button" className="auth-btn-primary" onClick={() => void signIn()}>
                Sign in
              </button>
            </div>
          )}

          {authState.status === 'error' && (
            <div role="alert" className="panel-state editor-gate">
              <p className="editor-gate-title">Sign in to solve this problem</p>
              <p className="editor-gate-hint">{authState.message}</p>
              {authState.reason === 'unauthorized' || authState.reason === 'token_error' ? (
                <button type="button" className="auth-btn-primary" onClick={() => void signIn()}>
                  Sign in
                </button>
              ) : (
                <button type="button" className="auth-btn-secondary" onClick={retryProfile}>
                  Try again
                </button>
              )}
            </div>
          )}

          {authState.status === 'unconfigured' && (
            <div className="panel-state editor-gate">
              <p className="editor-gate-title">Sign in to solve this problem</p>
              <p className="editor-gate-hint">Authentication is not configured in this environment.</p>
            </div>
          )}
        </div>

        {authState.status === 'authenticated' && (
          <p className="status-bar" aria-live="polite">
            <span className="size">
              Size: {formatBytes(info.bytes)} / {formatBytes(DEFAULT_MAX_SOURCE_BYTES)} bytes
              <span className="meter" aria-hidden="true">
                <span style={{ width: `${usedPercent}%` }} />
              </span>
            </span>
            <span className={info.blank ? 'pill pill-muted' : 'pill pill-ok'}>Blank: {info.blank ? 'yes' : 'no'}</span>
          </p>
        )}
      </section>
    </main>
  )
}

function ProblemDetailsContent({ problemId, loadDetails, timeoutMs, cataloguePath }: ProblemDetailsContentProps) {
  const [attempt, setAttempt] = useState(0)
  const [loaded, setLoaded] = useState<{ attempt: number; result: PageLoadResult } | null>(null)

  useEffect(() => {
    let active = true
    let timedOut = false
    const controller = new AbortController()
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

  const result: PageLoadResult | null = loaded?.attempt === attempt ? loaded.result : null

  if (result === null) {
    return (
      <main className="page-state" aria-label="Loading problem">
        <div className="card page-state-card">
          <p role="status" className="panel-state panel-loading">
            {attempt > 0 ? 'Retrying…' : 'Loading problem…'}
          </p>
        </div>
      </main>
    )
  }

  if (result.kind === 'not_found') {
    return <ProblemNotFoundState cataloguePath={cataloguePath} />
  }

  if (result.kind === 'error') {
    return (
      <main className="page-state" aria-label="Problem unavailable">
        <section className="card page-state-card" role="alert">
          <h1 className="page-state-title">Could not load problem</h1>
          <p className="page-state-text">{result.message}</p>
          <div className="page-state-actions">
            <button type="button" className="auth-btn-primary" onClick={() => setAttempt((n) => n + 1)}>
              Try again
            </button>
            <Link className="action-link" to={cataloguePath}>
              Back to catalogue
            </Link>
          </div>
        </section>
      </main>
    )
  }

  return (
    <ProblemWorkspace
      key={result.problem.id}
      problem={result.problem}
      timeoutMs={timeoutMs}
      cataloguePath={cataloguePath}
    />
  )
}

export function ProblemDetailsPage({
  problemId: problemIdProp,
  loadDetails = fetchProblemDetails,
  timeoutMs = DEFAULT_API_TIMEOUT_MS,
  cataloguePath = '/',
}: ProblemDetailsPageProps) {
  const params = useParams<{ problemId: string }>()
  const trimmedId = (problemIdProp ?? params.problemId ?? '').trim()

  if (trimmedId === '') {
    return <ProblemNotFoundState cataloguePath={cataloguePath} />
  }

  return (
    <ProblemDetailsContent
      key={trimmedId}
      problemId={trimmedId}
      loadDetails={loadDetails}
      timeoutMs={timeoutMs}
      cataloguePath={cataloguePath}
    />
  )
}
