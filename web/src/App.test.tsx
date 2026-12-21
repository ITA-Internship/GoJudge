import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { SEARCH_FIXTURES } from './fixtures/catalogue'

// Monaco does not run in jsdom; the editor page has its own tests.
vi.mock('./fixtures/EditorPreviewPage', () => ({ default: () => <p>editor preview</p> }))

function renderApp(path = '/') {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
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
    expect(await screen.findByText('editor preview')).toBeInTheDocument()
    preview.unmount()

    renderApp('/unknown')
    expect(screen.getByText('Page not found.')).toBeInTheDocument()
  })

  it('does not match an address with an extra segment as a problem', () => {
    renderApp('/problems/a/b')
    expect(screen.getByText('Page not found.')).toBeInTheDocument()
  })
})
