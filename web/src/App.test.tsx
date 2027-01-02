import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import type { ProblemDetails } from './api/problems'
import { AuthContext } from './auth/AuthContext'
import type { AuthContextValue, AuthSessionState } from './auth/types'
import type { GoEditorProps } from './editor/GoEditor'
import { BINARY_SEARCH_PROBLEM, SUM_HANDLER_PROBLEM } from './fixtures/problemDetails'

// Monaco does not run in jsdom; the editor itself has its own tests.
vi.mock('./editor/GoEditor', () => ({
  GoEditor: ({ problemId, initialValue }: GoEditorProps) => (
    <textarea aria-label={`editor ${problemId}`} defaultValue={initialValue} />
  ),
}))

const AUTHENTICATED_LEARNER: AuthSessionState = {
  status: 'authenticated',
  profile: {
    id: 'learner-1',
    email: 'learner@example.com',
    display_name: 'Learner',
    role: 'learner',
  },
  actionError: null,
}

const SIGNED_OUT: AuthSessionState = {
  status: 'signed-out',
  authError: null,
}

function makeAuth(state: AuthSessionState): AuthContextValue {
  return {
    state,
    signIn: vi.fn(async () => {}),
    signUp: vi.fn(async () => {}),
    signOut: vi.fn(async () => {}),
    retryProfile: vi.fn(),
  }
}

const MEDIUM_SUM_HANDLER: ProblemDetails = {
  ...SUM_HANDLER_PROBLEM,
  difficulty: 1600,
}

const INTEGRATION_PROBLEMS: readonly ProblemDetails[] = [BINARY_SEARCH_PROBLEM, MEDIUM_SUM_HANDLER]

function mockProblemsApi() {
  const byId = new Map(INTEGRATION_PROBLEMS.map((problem) => [problem.id, problem]))
  const catalogueResponse = {
    problems: INTEGRATION_PROBLEMS.map(({ id, title, difficulty }) => ({
      id,
      title,
      difficulty,
      solved_state: 'unknown',
    })),
    next_page_token: '',
  }

  return vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) => {
    const url = String(input)
    if (url === '/api/v1/problems' || url.startsWith('/api/v1/problems?')) {
      return new Response(JSON.stringify(catalogueResponse), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }

    const detailsPrefix = '/api/v1/problems/'
    if (url.startsWith(detailsPrefix)) {
      const id = decodeURIComponent(url.slice(detailsPrefix.length))
      const problem = byId.get(id)
      if (problem) {
        return new Response(JSON.stringify(problem), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      if (id.includes('/') || id.includes('?')) {
        return new Response(JSON.stringify({ error: { code: 'validation_error', message: 'Invalid ID.' } }), {
          status: 400,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      return new Response(JSON.stringify({ error: { code: 'not_found', message: 'Problem not found.' } }), {
        status: 404,
        headers: { 'Content-Type': 'application/json' },
      })
    }

    return new Response(null, { status: 404 })
  })
}

function renderApp(path = '/', authState: AuthSessionState = SIGNED_OUT) {
  return render(
    <AuthContext.Provider value={makeAuth(authState)}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </AuthContext.Provider>,
  )
}

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllEnvs()
})

describe('App routing and F02 + F03 learner journey', () => {
  it('opens the public catalogue from the API without sign-in and shows auth controls', async () => {
    const fetchMock = mockProblemsApi()
    const { container } = renderApp('/', SIGNED_OUT)

    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
    expect(await screen.findByRole('link', { name: 'Binary Search' })).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/problems', expect.anything())
    expect(container.querySelector('.page')).not.toHaveClass('page-workspace')
  })

  it('supports catalogue -> details -> editor -> catalogue -> second problem for a signed-in learner with matching difficulty badges', async () => {
    const fetchMock = mockProblemsApi()
    const { container } = renderApp('/', AUTHENTICATED_LEARNER)

    const binarySearchLink = await screen.findByRole('link', { name: 'Binary Search' })
    const binaryRowBadge = within(binarySearchLink.closest('tr')!).getByText('Easy')
    expect(binaryRowBadge).toHaveClass('difficulty-badge', 'difficulty-easy')

    await userEvent.click(binarySearchLink)

    const details = await screen.findByLabelText('Problem details')
    expect(container.querySelector('.page')).toHaveClass('page-workspace')
    expect(within(details).getByRole('heading', { level: 1, name: 'Binary Search' })).toBeInTheDocument()
    expect(within(details).getByText('Easy')).toHaveClass('difficulty-badge', 'difficulty-easy')
    expect(await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).toHaveValue(
      BINARY_SEARCH_PROBLEM.starter_template,
    )

    const detailsCallsAfterFirst = fetchMock.mock.calls.filter(([url]) => String(url).startsWith('/api/v1/problems/'))
    expect(detailsCallsAfterFirst).toHaveLength(1)

    await userEvent.click(within(details).getByRole('link', { name: 'All problems' }))

    const sumHandlerLink = await screen.findByRole('link', { name: 'Sum Handler' })
    const sumRowBadge = within(sumHandlerLink.closest('tr')!).getByText('Medium')
    expect(sumRowBadge).toHaveClass('difficulty-badge', 'difficulty-medium')

    await userEvent.click(sumHandlerLink)

    const sumDetails = await screen.findByLabelText('Problem details')
    expect(within(sumDetails).getByRole('heading', { level: 1, name: 'Sum Handler' })).toBeInTheDocument()
    expect(within(sumDetails).getByText('Medium')).toHaveClass('difficulty-badge', 'difficulty-medium')
    expect(await screen.findByLabelText(`editor ${MEDIUM_SUM_HANDLER.id}`)).toHaveValue(
      MEDIUM_SUM_HANDLER.starter_template,
    )

    const detailsCallsAfterSecond = fetchMock.mock.calls.filter(([url]) => String(url).startsWith('/api/v1/problems/'))
    expect(detailsCallsAfterSecond).toHaveLength(2)
  })

  it('shows details and sign-in prompt instead of the editor when a visitor opens a problem from the catalogue', async () => {
    mockProblemsApi()
    renderApp('/', SIGNED_OUT)

    await userEvent.click(await screen.findByRole('link', { name: 'Binary Search' }))

    const details = await screen.findByLabelText('Problem details')
    expect(within(details).getByRole('heading', { level: 1, name: 'Binary Search' })).toBeInTheDocument()
    expect(within(details).getByText('Easy')).toHaveClass('difficulty-badge', 'difficulty-easy')
    expect(screen.getByText('Sign in to solve this problem')).toBeInTheDocument()
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()
  })

  it('opens a problem directly by URL and returns to the catalogue via the brand link', async () => {
    mockProblemsApi()
    renderApp(`/problems/${BINARY_SEARCH_PROBLEM.id}`, AUTHENTICATED_LEARNER)

    expect(await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).toHaveValue(
      BINARY_SEARCH_PROBLEM.starter_template,
    )

    await userEvent.click(screen.getByRole('link', { name: /GoJudge/ }))
    expect(await screen.findByRole('link', { name: 'Binary Search' })).toBeInTheDocument()
  })

  it('redirects /problems to the catalogue', async () => {
    mockProblemsApi()
    renderApp('/problems', SIGNED_OUT)

    expect(await screen.findByRole('link', { name: 'Binary Search' })).toBeInTheDocument()
  })

  it('handles encoded special characters in problemId and 404/400 responses with a working catalogue link', async () => {
    const fetchMock = mockProblemsApi()
    renderApp('/problems/a%2Fb%3Fc', SIGNED_OUT)

    expect(await screen.findByRole('heading', { name: 'Problem not found' })).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/problems/a%2Fb%3Fc', expect.anything())

    await userEvent.click(screen.getByRole('link', { name: 'Back to catalogue' }))
    expect(await screen.findByRole('link', { name: 'Binary Search' })).toBeInTheDocument()
  })

  it('shows Problem not found for a missing problem ID', async () => {
    mockProblemsApi()
    renderApp('/problems/00000000-0000-4000-8000-000000000999', SIGNED_OUT)

    expect(await screen.findByRole('heading', { name: 'Problem not found' })).toBeInTheDocument()
  })

  it('reports unknown routes and extra path segments as Page not found', async () => {
    mockProblemsApi()

    const first = renderApp('/unknown', SIGNED_OUT)
    expect(screen.getByText('Page not found.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('link', { name: 'Back to the problems' }))
    expect(await screen.findByRole('link', { name: 'Binary Search' })).toBeInTheDocument()
    first.unmount()

    renderApp('/problems/a/b', SIGNED_OUT)
    expect(screen.getByText('Page not found.')).toBeInTheDocument()
  })

  it('does not expose /editor-preview outside fixtures mode', () => {
    renderApp('/editor-preview', SIGNED_OUT)

    expect(screen.getByText('Page not found.')).toBeInTheDocument()
    expect(screen.queryByLabelText('editor two-sum')).not.toBeInTheDocument()
  })

  it('mounts the lazy /editor-preview route with auth controls when running in fixtures mode', async () => {
    vi.stubEnv('MODE', 'fixtures')
    vi.resetModules()
    const [{ default: FixturesApp }, { AuthContext: FixturesAuthContext }, { MemoryRouter: FixturesMemoryRouter }] =
      await Promise.all([import('./App'), import('./auth/AuthContext'), import('react-router')])

    render(
      <FixturesAuthContext.Provider value={makeAuth(SIGNED_OUT)}>
        <FixturesMemoryRouter initialEntries={['/editor-preview']}>
          <FixturesApp />
        </FixturesMemoryRouter>
      </FixturesAuthContext.Provider>,
    )

    expect(await screen.findByLabelText('editor two-sum')).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
  })
})
