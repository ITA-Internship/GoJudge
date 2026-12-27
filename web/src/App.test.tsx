import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { AuthContext } from './auth/AuthContext'
import type { AuthContextValue } from './auth/types'
import type { GoEditorProps } from './editor/GoEditor'
import { SEARCH_FIXTURES } from './fixtures/catalogue'

// Monaco does not run in jsdom; the editor itself has its own tests.
vi.mock('./editor/GoEditor', () => ({
  GoEditor: ({ problemId, initialValue }: GoEditorProps) => (
    <textarea aria-label={`editor ${problemId}`} defaultValue={initialValue} />
  ),
}))

const signedOut: AuthContextValue = {
  state: { status: 'signed-out', authError: null },
  signIn: async () => {},
  signUp: async () => {},
  signOut: async () => {},
  retryProfile: () => {},
}

function renderApp(path = '/') {
  return render(
    <AuthContext.Provider value={signedOut}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </AuthContext.Provider>,
  )
}

beforeEach(() => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => Response.json({ problems: SEARCH_FIXTURES, next_page_token: '' })),
  )
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('App', () => {
  it('opens the catalogue from the API without sign-in', async () => {
    renderApp()
    expect(await screen.findByRole('link', { name: 'Two Sum' })).toBeInTheDocument()
    expect(fetch).toHaveBeenCalledWith('/api/v1/problems', expect.anything())
  })

  it('shows the auth controls in the catalogue top bar while signed out (SPEC-F02 FR-07)', async () => {
    renderApp()
    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
    expect(await screen.findByRole('link', { name: 'Two Sum' })).toBeInTheDocument()
  })

  it('opens the problem page from a catalogue link and returns to the catalogue', async () => {
    renderApp()
    await userEvent.click(await screen.findByRole('link', { name: 'Two Sum' }))
    expect(screen.getByText('Problem details are not available yet.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('link', { name: 'Back to the problems' }))
    expect(await screen.findByRole('link', { name: 'Two Sum' })).toBeInTheDocument()
  })

  it('opens the problem page directly by its address, also for an ID with special characters', () => {
    renderApp('/problems/a%2Fb%3Fc')
    expect(screen.getByText('Problem details are not available yet.')).toBeInTheDocument()
  })

  it('opens the brand link at the catalogue', async () => {
    renderApp('/problems/p1')
    await userEvent.click(screen.getByRole('link', { name: /GoJudge/ }))
    expect(await screen.findByRole('link', { name: 'Two Sum' })).toBeInTheDocument()
  })

  it('keeps the editor preview and reports an unknown address', async () => {
    const preview = renderApp('/editor-preview')
    expect(await screen.findByLabelText('editor two-sum')).toBeInTheDocument()
    preview.unmount()

    renderApp('/unknown')
    expect(screen.getByText('Page not found.')).toBeInTheDocument()
  })

  it('does not match an address with an extra segment as a problem', () => {
    renderApp('/problems/a/b')
    expect(screen.getByText('Page not found.')).toBeInTheDocument()
  })

  it('renders auth controls in the top bar alongside the editor workspace', async () => {
    renderApp('/editor-preview')

    // The editor page is loaded lazily, so its top bar appears after the import.
    expect(await screen.findByLabelText('editor two-sum')).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
  })
})
