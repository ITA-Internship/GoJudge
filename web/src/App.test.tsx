import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Link, MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { AuthContext } from './auth/AuthContext'
import type { AuthContextValue, AuthSessionState } from './auth/types'
import type { GoEditorProps } from './editor/GoEditor'
import { BINARY_SEARCH_PROBLEM, SUM_HANDLER_PROBLEM } from './fixtures/problemDetails'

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

function StubCatalogue() {
  return (
    <main aria-label="Catalogue">
      <h1>Problems</h1>
      <ul>
        <li>
          <Link to={`/problems/${BINARY_SEARCH_PROBLEM.id}`}>{BINARY_SEARCH_PROBLEM.title}</Link>
        </li>
        <li>
          <Link to={`/problems/${SUM_HANDLER_PROBLEM.id}`}>{SUM_HANDLER_PROBLEM.title}</Link>
        </li>
      </ul>
    </main>
  )
}

function mockProblemApiFetch() {
  const byId = new Map([
    [BINARY_SEARCH_PROBLEM.id, BINARY_SEARCH_PROBLEM],
    [SUM_HANDLER_PROBLEM.id, SUM_HANDLER_PROBLEM],
  ])

  return vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) => {
    const url = String(input)
    const prefix = '/api/v1/problems/'
    if (url.startsWith(prefix)) {
      const id = decodeURIComponent(url.slice(prefix.length))
      const problem = byId.get(id)
      if (problem) {
        return new Response(JSON.stringify(problem), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      return new Response(JSON.stringify({ error: { code: 'not_found', message: 'Problem not found.' } }), {
        status: 404,
      })
    }
    return new Response(null, { status: 404 })
  })
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('App routing and learner journey', () => {
  it('supports catalogue -> details -> editor navigation for a signed-in learner', async () => {
    const fetchMock = mockProblemApiFetch()

    render(
      <AuthContext.Provider value={makeAuth(AUTHENTICATED_LEARNER)}>
        <MemoryRouter initialEntries={['/']}>
          <App catalogueElement={<StubCatalogue />} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()

    await userEvent.click(screen.getByRole('link', { name: 'Binary Search' }))

    const details = await screen.findByLabelText('Problem details')
    expect(within(details).getByRole('heading', { level: 1, name: 'Binary Search' })).toBeInTheDocument()
    expect(await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).toHaveValue(
      BINARY_SEARCH_PROBLEM.starter_template,
    )
    expect(fetchMock).toHaveBeenCalledTimes(1)

    await userEvent.click(within(details).getByRole('link', { name: 'All problems' }))
    expect(await screen.findByRole('link', { name: 'Sum Handler' })).toBeInTheDocument()

    await userEvent.click(screen.getByRole('link', { name: 'Sum Handler' }))
    expect(await screen.findByLabelText(`editor ${SUM_HANDLER_PROBLEM.id}`)).toHaveValue(
      SUM_HANDLER_PROBLEM.starter_template,
    )
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('shows details and sign-in prompt when a visitor navigates from the catalogue', async () => {
    mockProblemApiFetch()

    render(
      <AuthContext.Provider value={makeAuth(SIGNED_OUT)}>
        <MemoryRouter initialEntries={['/']}>
          <App catalogueElement={<StubCatalogue />} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    await userEvent.click(screen.getByRole('link', { name: 'Binary Search' }))

    const details = await screen.findByLabelText('Problem details')
    expect(within(details).getByRole('heading', { level: 1, name: 'Binary Search' })).toBeInTheDocument()
    expect(screen.getByText('Sign in to solve this problem')).toBeInTheDocument()
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()
  })

  it('opens a problem directly by ID from the default landing page', async () => {
    mockProblemApiFetch()

    render(
      <AuthContext.Provider value={makeAuth(AUTHENTICATED_LEARNER)}>
        <MemoryRouter initialEntries={['/problems']}>
          <App />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    await userEvent.type(screen.getByLabelText('Problem ID'), BINARY_SEARCH_PROBLEM.id)
    await userEvent.click(screen.getByRole('button', { name: 'Open' }))

    expect(await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).toHaveValue(
      BINARY_SEARCH_PROBLEM.starter_template,
    )
  })

  it('shows a not-found page with a catalogue link for unknown routes', async () => {
    render(
      <AuthContext.Provider value={makeAuth(SIGNED_OUT)}>
        <MemoryRouter initialEntries={['/does-not-exist']}>
          <App catalogueElement={<StubCatalogue />} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(screen.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('link', { name: 'Back to catalogue' }))
    expect(await screen.findByRole('link', { name: 'Binary Search' })).toBeInTheDocument()
  })
})
