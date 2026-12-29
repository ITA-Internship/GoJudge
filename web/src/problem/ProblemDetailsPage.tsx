import { lazy, Suspense, useCallback, useState } from 'react'
import { Link, useParams } from 'react-router'
import { DEFAULT_API_TIMEOUT_MS } from '../api/client'
import { fetchProblemDetails, type ProblemDetails, type ProblemDetailsLoader } from '../api/problems'
import { useAuth } from '../auth/AuthContext'
import { utf8ByteLength } from '../editor/sourceRules'
import { ChunkErrorBoundary } from './ChunkErrorBoundary'
import { EditorAuthGate } from './EditorAuthGate'
import type { LoadProblem } from './problemData'
import { StatementView } from './StatementView'
import { useProblemDetails } from './useProblemDetails'
import { CATALOGUE_PATH } from '../routing/paths'
import { DifficultyBadge } from '../shared/DifficultyBadge'
import { EditorStatusBar } from '../shared/EditorStatusBar'
import { useWorkspaceSplit } from '../shared/useWorkspaceSplit'

// Load Monaco only when a signed-in learner actually opens the editor.
const LazyEditorPanel = lazy(() =>
  import('../editor/EditorPanel').then((mod) => ({ default: mod.EditorPanel })),
)

const DEFAULT_MAX_SOURCE_BYTES = 64 * 1024
const DEFAULT_BLANK_POLICY = 'whitespace-is-blank' as const

// Minimum width of the description panel; the editor keeps EDITOR_MIN_WIDTH.
const SIDE_MIN_WIDTH = 280
const DEFAULT_SIDE_WIDTH = 440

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
  const { workspaceRef, workspaceStyle, resizing, splitterProps } = useWorkspaceSplit({
    defaultSideWidth: DEFAULT_SIDE_WIDTH,
    sideMinWidth: SIDE_MIN_WIDTH,
  })

  // Hand the already-fetched starter template to EditorPanel so it makes no extra request.
  const loadEditorProblem = useCallback<LoadProblem>(
    async () => ({
      id: problem.id,
      starterTemplate: problem.starter_template,
    }),
    [problem.id, problem.starter_template],
  )

  return (
    <main
      ref={workspaceRef}
      className={resizing ? 'workspace workspace-resizing' : 'workspace'}
      style={workspaceStyle}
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
            <DifficultyBadge difficulty={problem.difficulty} />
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

      <div {...splitterProps} />

      <section className="card editor-card" aria-label="Solution workspace">
        <div className="card-tabs">
          <span className="tab tab-active">solution.go</span>
          <span className="lang-badge">Go</span>
        </div>

        <div className="editor-body">
          {authState.status === 'authenticated' ? (
            <ChunkErrorBoundary
              variant="panel"
              resetKey={problem.id}
              title="Could not load editor"
              message="The code editor could not be loaded."
            >
              <Suspense
                fallback={
                  <p role="status" className="panel-state panel-loading">
                    Loading editor…
                  </p>
                }
              >
                <LazyEditorPanel
                  key={problem.id}
                  problemId={problem.id}
                  loadProblem={loadEditorProblem}
                  timeoutMs={timeoutMs}
                  maxSourceBytes={DEFAULT_MAX_SOURCE_BYTES}
                  blankPolicy={DEFAULT_BLANK_POLICY}
                  onContentChange={(text, blank) => setInfo({ bytes: utf8ByteLength(text), blank })}
                />
              </Suspense>
            </ChunkErrorBoundary>
          ) : (
            <EditorAuthGate authState={authState} onSignIn={signIn} onRetryProfile={retryProfile} />
          )}
        </div>

        {authState.status === 'authenticated' && (
          <EditorStatusBar bytes={info.bytes} maxBytes={DEFAULT_MAX_SOURCE_BYTES} blank={info.blank} />
        )}
      </section>
    </main>
  )
}

function ProblemDetailsContent({ problemId, loadDetails, timeoutMs, cataloguePath }: ProblemDetailsContentProps) {
  const { result, retrying, retry } = useProblemDetails(problemId, loadDetails, timeoutMs)

  if (result === null) {
    return (
      <main className="page-state" aria-label="Loading problem">
        <div className="card page-state-card">
          <p role="status" className="panel-state panel-loading">
            {retrying ? 'Retrying…' : 'Loading problem…'}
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
            <button type="button" className="auth-btn-primary" onClick={retry}>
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
  cataloguePath = CATALOGUE_PATH,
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
