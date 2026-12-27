import { lazy, Suspense } from 'react'
import { Link, Outlet, Route, Routes } from 'react-router'
import { AuthControls } from './auth/AuthControls'
import { CataloguePage } from './catalogue/CataloguePage'
import { createApiLoader } from './catalogue/catalogueApi'
import type { LoadCataloguePage } from './catalogue/catalogueData'
import { CATALOGUE_PATH, EDITOR_PREVIEW_PATH, PROBLEM_PATH } from './routing/paths'

// Monaco is large. It is loaded only with the page that needs it, so that the
// catalogue stays fast (SPEC-F02 NFR-03).
const EditorPreviewPage = lazy(() => import('./fixtures/EditorPreviewPage'))

// The catalogue fixtures are used only by `npm run dev:fixtures`. In a build the
// condition is always false, so they are left out of the bundle. Only the
// catalogue fixtures are excluded: /editor-preview is a public route in every
// build, and its page renders fixtures/problems there too.
const fixtures = import.meta.env.MODE === 'fixtures' ? import('./fixtures/catalogue') : null
const loadFromFixtures: LoadCataloguePage = async (query, signal) => {
  const { createDevLoader } = await fixtures!
  return createDevLoader(new URLSearchParams(window.location.search).get('fixture'))(query, signal)
}
const loadCataloguePage = fixtures ? loadFromFixtures : createApiLoader()

function App() {
  return (
    <Routes>
      <Route
        path={EDITOR_PREVIEW_PATH}
        element={
          <Suspense fallback={<p role="status">Loading the editor…</p>}>
            <EditorPreviewPage />
          </Suspense>
        }
      />
      <Route element={<PageLayout />}>
        <Route index element={<CataloguePage loadPage={loadCataloguePage} />} />
        <Route path={PROBLEM_PATH} element={<ProblemPlaceholder />} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  )
}

/** The top bar around every page except the editor preview, which has its own. */
function PageLayout() {
  return (
    <div className="page">
      <header className="topbar">
        <Link className="brand" to={CATALOGUE_PATH}>
          <span className="brand-mark" aria-hidden="true">
            {'</>'}
          </span>
          <span className="brand-name">GoJudge</span>
        </Link>
        <div className="topbar-actions">
          {/* Sign-in is optional here: the catalogue is public (SPEC-F02 FR-07). */}
          <AuthControls />
        </div>
      </header>
      <Outlet />
    </div>
  )
}

// F03-02 (S4-04) replaces this page with the problem details.
function ProblemPlaceholder() {
  return (
    <main className="catalogue">
      <p>Problem details are not available yet.</p>
      <Link to={CATALOGUE_PATH}>Back to the problems</Link>
    </main>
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
