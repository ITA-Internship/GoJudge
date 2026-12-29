import { lazy, Suspense } from 'react'
import { Link, Navigate, Outlet, Route, Routes, useLocation, useMatch } from 'react-router'
import { fetchProblemDetails, type ProblemDetailsLoader } from './api/problems'
import { AuthControls } from './auth/AuthControls'
import { CataloguePage } from './catalogue/CataloguePage'
import { createApiLoader } from './catalogue/catalogueApi'
import type { LoadCataloguePage } from './catalogue/catalogueData'
import { ChunkErrorBoundary } from './problem/ChunkErrorBoundary'
import { CATALOGUE_PATH, EDITOR_PREVIEW_PATH, PROBLEM_PATH } from './routing/paths'

// Monaco and Markdown stay out of the initial catalogue bundle so the catalogue loads fast.
// Dev fixtures and /editor-preview are used only by `npm run dev:fixtures`.
// In a production build the condition is always false, so Vite excludes them from the bundle.
const EditorPreviewPage =
  import.meta.env.MODE === 'fixtures' ? lazy(() => import('./fixtures/EditorPreviewPage')) : null
const LazyProblemDetailsPage = lazy(() =>
  import('./problem/ProblemDetailsPage').then((mod) => ({ default: mod.ProblemDetailsPage })),
)

const catalogueFixtures = import.meta.env.MODE === 'fixtures' ? import('./fixtures/catalogue') : null
const loadCatalogueFromFixtures: LoadCataloguePage = async (query, signal) => {
  const { createDevLoader } = await catalogueFixtures!
  return createDevLoader(new URLSearchParams(window.location.search).get('fixture'))(query, signal)
}
const defaultCatalogueLoader = catalogueFixtures ? loadCatalogueFromFixtures : createApiLoader()

const problemDetailsFixtures = import.meta.env.MODE === 'fixtures' ? import('./fixtures/devProblemDetails') : null
const loadProblemDetailsFromFixtures: ProblemDetailsLoader = async (problemId, options) => {
  const { createDevProblemDetailsLoader } = await problemDetailsFixtures!
  return createDevProblemDetailsLoader(new URLSearchParams(window.location.search).get('fixture'))(problemId, options)
}
const defaultProblemDetailsLoader = problemDetailsFixtures ? loadProblemDetailsFromFixtures : fetchProblemDetails

export interface AppProps {
  loadProblemDetails?: ProblemDetailsLoader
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

function App({ loadProblemDetails = defaultProblemDetailsLoader }: AppProps = {}) {
  const location = useLocation()

  return (
    <Routes>
      {EditorPreviewPage && (
        <Route
          path={EDITOR_PREVIEW_PATH}
          element={
            <ChunkErrorBoundary
              variant="page"
              resetKey={location.pathname}
              title="Could not load editor preview"
              message="The editor preview could not be loaded."
            >
              <Suspense fallback={<p role="status">Loading the editor…</p>}>
                <EditorPreviewPage />
              </Suspense>
            </ChunkErrorBoundary>
          }
        />
      )}
      <Route element={<PageLayout />}>
        <Route index element={<CataloguePage loadPage={defaultCatalogueLoader} />} />
        <Route path="/problems" element={<Navigate to={CATALOGUE_PATH} replace />} />
        <Route
          path={PROBLEM_PATH}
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
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  )
}

/** The top bar around every page except the editor preview, which has its own. */
function PageLayout() {
  const isProblemPage = useMatch(PROBLEM_PATH) !== null

  return (
    <div className={isProblemPage ? 'page page-workspace' : 'page'}>
      <header className="topbar">
        <Link className="brand" to={CATALOGUE_PATH}>
          <span className="brand-mark" aria-hidden="true">
            {'</>'}
          </span>
          <span className="brand-name">GoJudge</span>
        </Link>
        <div className="topbar-actions">
          <AuthControls />
        </div>
      </header>
      <Outlet />
    </div>
  )
}

function NotFound() {
  return (
    <main className="catalogue">
      <p>Page not found.</p>
      <Link to={CATALOGUE_PATH}>Back to the problems</Link>
    </main>
  )
}

export default App
