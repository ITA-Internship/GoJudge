import { lazy, Suspense, type ReactNode } from 'react'
import { Link, Navigate, Route, Routes, useLocation } from 'react-router'
import type { ProblemDetailsLoader } from './api/problems'
import { AuthControls } from './auth/AuthControls'
import { CataloguePlaceholderPage } from './problem/CataloguePlaceholderPage'
import { ChunkErrorBoundary } from './problem/ChunkErrorBoundary'

// Keep the Markdown renderer and Monaco editor out of the initial catalogue bundle.
const LazyProblemDetailsPage = lazy(() =>
  import('./problem/ProblemDetailsPage').then((mod) => ({ default: mod.ProblemDetailsPage })),
)

export interface AppProps {
  catalogueElement?: ReactNode
  loadProblemDetails?: ProblemDetailsLoader
}

function NotFoundPage() {
  return (
    <main className="page-state" aria-label="Page not found">
      <section className="card page-state-card" role="status">
        <h1 className="page-state-title">Page not found</h1>
        <p className="page-state-text">The page you requested does not exist.</p>
        <div className="page-state-actions">
          <Link className="action-link" to="/">
            Back to catalogue
          </Link>
        </div>
      </section>
    </main>
  )
}

function ProblemPageLoadingFallback() {
  return (
    <main className="page-state" aria-label="Loading problem">
      <div className="card page-state-card">
        <p role="status" className="panel-state panel-loading">
          Loading problem…
        </p>
      </div>
    </main>
  )
}

function App({ catalogueElement, loadProblemDetails }: AppProps = {}) {
  const location = useLocation()

  return (
    <div className="app">
      <header className="topbar">
        <Link to="/" className="brand">
          <span className="brand-mark" aria-hidden="true">
            {'</>'}
          </span>
          <span className="brand-name">GoJudge</span>
        </Link>
        <div className="topbar-actions">
          <AuthControls />
        </div>
      </header>

      <Routes>
        <Route path="/" element={catalogueElement ?? <CataloguePlaceholderPage />} />
        <Route path="/problems" element={<Navigate to="/" replace />} />
        <Route
          path="/problems/:problemId"
          element={
            <ChunkErrorBoundary
              variant="page"
              resetKey={location.pathname}
              title="Could not load problem"
              message="The problem workspace could not be loaded."
            >
              <Suspense fallback={<ProblemPageLoadingFallback />}>
                <LazyProblemDetailsPage loadDetails={loadProblemDetails} />
              </Suspense>
            </ChunkErrorBoundary>
          }
        />
        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </div>
  )
}

export default App
