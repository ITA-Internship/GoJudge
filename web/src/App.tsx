import type { ReactNode } from 'react'
import { Link, Navigate, Route, Routes } from 'react-router'
import type { ProblemDetailsLoader } from './api/problems'
import { AuthControls } from './auth/AuthControls'
import { CataloguePlaceholderPage } from './problem/CataloguePlaceholderPage'
import { ProblemDetailsPage } from './problem/ProblemDetailsPage'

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

function App({ catalogueElement, loadProblemDetails }: AppProps = {}) {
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
        <Route path="/problems/:problemId" element={<ProblemDetailsPage loadDetails={loadProblemDetails} />} />
        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </div>
  )
}

export default App
