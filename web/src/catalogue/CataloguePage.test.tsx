import { act, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactElement } from 'react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CataloguePage } from './CataloguePage'
import type { CatalogueEntry, CataloguePageData, LoadCataloguePage } from './catalogueData'
import { CATALOGUE_FIXTURES, createFixtureLoader, SEARCH_FIXTURES } from '../fixtures/catalogue'

// The AC numbers are those of SPEC-F02 §5.

const EMPTY_MESSAGE = 'There are no problems yet.'
const NO_MATCH_MESSAGE = 'No problems match your search.'
const ERROR_MESSAGE = 'The problems could not be loaded.'

const problem = (id: string, over: Partial<CatalogueEntry> = {}): CatalogueEntry => ({
  id,
  title: `Problem ${id}`,
  difficulty: 800,
  solvedState: 'unknown',
  ...over,
})
const page = (problems: CatalogueEntry[], nextPageToken = ''): CataloguePageData => ({ problems, nextPageToken })

// The page contains links, so it needs a router around it.
const renderPage = (ui: ReactElement) => render(<MemoryRouter>{ui}</MemoryRouter>)

const titles = () => screen.queryAllByRole('link').map((link) => link.textContent)
const searchBox = () => screen.getByRole('searchbox', { name: 'Search by title' })
const button = (name: string) => screen.getByRole('button', { name })

afterEach(() => {
  vi.useRealTimers()
})

describe('CataloguePage', () => {
  it('FR-16: shows title, difficulty badge and a link to the details, and no marker for unknown', async () => {
    renderPage(<CataloguePage loadPage={async () => page([problem('p1', { title: 'Two Sum', difficulty: 900 })])} />)
    expect(screen.getByText('Loading problems…')).toBeInTheDocument()

    const link = await screen.findByRole('link', { name: 'Two Sum' })
    expect(link).toHaveAttribute('href', '/problems/p1')
    const cells = within(link.closest('tr')!).getAllByRole('cell')
    expect(cells.map((cell) => cell.textContent)).toEqual(['Two Sum', 'Easy', ''])
    const badge = within(cells[1]).getByText('Easy')
    expect(badge).toHaveClass('difficulty-badge', 'difficulty-easy')
    expect(badge).not.toHaveAttribute('title')
  })

  it('FR-16: renders Easy, Medium, and Hard badges for the corresponding difficulty ranges', async () => {
    const problems = [
      problem('easy', { title: 'Easy Task', difficulty: 1300 }),
      problem('medium', { title: 'Medium Task', difficulty: 1500 }),
      problem('hard', { title: 'Hard Task', difficulty: 2200 }),
    ]
    renderPage(<CataloguePage loadPage={async () => page(problems)} />)

    const easyBadge = await screen.findByText('Easy')
    expect(easyBadge).toHaveClass('difficulty-badge', 'difficulty-easy')
    expect(screen.getByText('Medium')).toHaveClass('difficulty-badge', 'difficulty-medium')
    expect(screen.getByText('Hard')).toHaveClass('difficulty-badge', 'difficulty-hard')
  })

  it('FR-16: shows a marker for the states that F02-04 will return', async () => {
    const problems = [problem('a', { solvedState: 'solved' }), problem('b', { solvedState: 'unsolved' })]
    renderPage(<CataloguePage loadPage={async () => page(problems)} />)
    expect(await screen.findByText('Solved')).toBeInTheDocument()
    expect(screen.getByText('Not solved')).toBeInTheDocument()
  })

  it('§9: shows a title with HTML as plain text', async () => {
    const title = '<img src=x onerror=alert(1)>'
    const { container } = renderPage(<CataloguePage loadPage={async () => page([problem('p1', { title })])} />)
    expect(await screen.findByText(title)).toBeInTheDocument()
    expect(container.querySelector('img')).toBeNull()
  })

  it('AC-05: shows the empty-catalogue message', async () => {
    renderPage(<CataloguePage loadPage={createFixtureLoader([])} />)
    expect(await screen.findByText(EMPTY_MESSAGE)).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('AC-06: shows an error with "Try again", which loads the list', async () => {
    const loadPage = vi.fn<LoadCataloguePage>(createFixtureLoader(SEARCH_FIXTURES))
    loadPage.mockRejectedValueOnce(new Error('503'))
    renderPage(<CataloguePage loadPage={loadPage} />)
    expect(await screen.findByRole('alert')).toHaveTextContent(ERROR_MESSAGE)
    expect(screen.queryByText(EMPTY_MESSAGE)).not.toBeInTheDocument()

    await userEvent.click(button('Try again'))
    expect(await screen.findByRole('link', { name: 'Two Sum' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('FR-20: stops waiting after 10 seconds and aborts the request', async () => {
    vi.useFakeTimers()
    let requestSignal: AbortSignal | undefined
    const loadPage: LoadCataloguePage = (_query, signal) => {
      requestSignal = signal
      return new Promise(() => {})
    }
    renderPage(<CataloguePage loadPage={loadPage} />)
    await act(() => vi.advanceTimersByTimeAsync(9_999))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    await act(() => vi.advanceTimersByTimeAsync(1))
    expect(screen.getByRole('alert')).toHaveTextContent(ERROR_MESSAGE)
    expect(requestSignal?.aborted).toBe(true)
  })

  it('AC-14: "Load more" shows 20 rows, then 25 without duplicates, and then disappears', async () => {
    renderPage(<CataloguePage loadPage={createFixtureLoader(CATALOGUE_FIXTURES)} />)
    await waitFor(() => expect(titles()).toHaveLength(20))

    await userEvent.click(button('Load more'))
    await waitFor(() => expect(titles()).toEqual(CATALOGUE_FIXTURES.map((p) => p.title)))
    expect(screen.queryByRole('button', { name: 'Load more' })).not.toBeInTheDocument()
    expect(screen.getByText('Problems shown: 25')).toBeInTheDocument()
  })

  it('FR-17: keeps the rows and blocks a second click while the next page loads', async () => {
    const loadPage = vi.fn<LoadCataloguePage>(async () => page([problem('a')], 'next'))
    renderPage(<CataloguePage loadPage={loadPage} />)
    await screen.findByText('Problem a')
    loadPage.mockReturnValueOnce(new Promise(() => {}))

    await userEvent.click(button('Load more'))
    expect(button('Load more')).toBeDisabled()
    expect(titles()).toEqual(['Problem a'])
    expect(loadPage).toHaveBeenLastCalledWith({ q: '', pageToken: 'next' }, expect.any(AbortSignal))
  })

  it('shows a problem once when it moved to the next page between two requests', async () => {
    const loadPage: LoadCataloguePage = async ({ pageToken }) =>
      pageToken === '' ? page([problem('a'), problem('b')], 'next') : page([problem('b'), problem('c')])
    renderPage(<CataloguePage loadPage={loadPage} />)
    await screen.findByText('Problem a')
    await userEvent.click(button('Load more'))
    await waitFor(() => expect(titles()).toEqual(['Problem a', 'Problem b', 'Problem c']))
  })

  it('FR-19: a failed next page hides the rows, and "Try again" starts from the first page', async () => {
    let fail = true
    const loadPage = vi.fn<LoadCataloguePage>(async ({ pageToken }) => {
      if (pageToken !== '' && fail) {
        throw new Error('503')
      }
      return page([problem('a')], 'next')
    })
    renderPage(<CataloguePage loadPage={loadPage} />)
    await screen.findByText('Problem a')
    await userEvent.click(button('Load more'))
    expect(await screen.findByRole('alert')).toBeInTheDocument()
    expect(titles()).toEqual([])

    fail = false
    await userEvent.click(button('Try again'))
    await screen.findByText('Problem a')
    expect(loadPage).toHaveBeenLastCalledWith({ q: '', pageToken: '' }, expect.any(AbortSignal))
  })

  it('AC-15: searches "sum", then "xyz", then clears the search', async () => {
    renderPage(<CataloguePage loadPage={createFixtureLoader(SEARCH_FIXTURES)} />)
    await waitFor(() => expect(titles()).toHaveLength(3))

    await userEvent.type(searchBox(), '  sum {Enter}')
    await waitFor(() => expect(titles()).toEqual(['Sum of Digits', 'Two Sum']))

    await userEvent.clear(searchBox())
    await userEvent.type(searchBox(), 'xyz')
    await userEvent.click(button('Search'))
    expect(await screen.findByText(NO_MATCH_MESSAGE)).toBeInTheDocument()
    expect(screen.queryByText(EMPTY_MESSAGE)).not.toBeInTheDocument()

    await userEvent.click(button('Clear'))
    await waitFor(() => expect(titles()).toHaveLength(3))
    expect(searchBox()).toHaveValue('')
    expect(screen.queryByRole('button', { name: 'Clear' })).not.toBeInTheDocument()
  })

  it('FR-18: does not search while typing, and a search restarts from the first page', async () => {
    const loadPage = vi.fn<LoadCataloguePage>(async () => page([problem('a')], 'next'))
    renderPage(<CataloguePage loadPage={loadPage} />)
    await screen.findByText('Problem a')
    await userEvent.click(button('Load more'))
    await waitFor(() => expect(loadPage).toHaveBeenCalledTimes(2))

    await userEvent.type(searchBox(), ' two sum ')
    expect(loadPage).toHaveBeenCalledTimes(2)
    await userEvent.click(button('Search'))
    expect(loadPage).toHaveBeenLastCalledWith({ q: 'two sum', pageToken: '' }, expect.any(AbortSignal))
  })

  it('FR-11: leading spaces do not count towards the 100-character limit', async () => {
    const loadPage = vi.fn<LoadCataloguePage>(createFixtureLoader([]))
    renderPage(<CataloguePage loadPage={loadPage} />)
    await screen.findByText(EMPTY_MESSAGE)

    const term = 'a'.repeat(100)
    await userEvent.click(searchBox())
    await userEvent.paste(`     ${term}`)
    await userEvent.click(button('Search'))
    expect(loadPage).toHaveBeenLastCalledWith({ q: term, pageToken: '' }, expect.any(AbortSignal))
  })

  it('FR-11: limits the trimmed search to 100 characters', async () => {
    const loadPage = vi.fn<LoadCataloguePage>(createFixtureLoader([]))
    renderPage(<CataloguePage loadPage={loadPage} />)
    await screen.findByText(EMPTY_MESSAGE)

    await userEvent.click(searchBox())
    await userEvent.paste(`  ${'b'.repeat(120)}`)
    await userEvent.click(button('Search'))
    expect(loadPage).toHaveBeenLastCalledWith({ q: 'b'.repeat(100), pageToken: '' }, expect.any(AbortSignal))
  })

  it('never shows a late answer of an earlier search', async () => {
    const answers: Record<string, (value: CataloguePageData) => void> = {}
    const loadPage: LoadCataloguePage = ({ q }) => new Promise((resolve) => (answers[q] = resolve))
    renderPage(<CataloguePage loadPage={loadPage} />)
    await userEvent.type(searchBox(), 'new{Enter}')

    await act(async () => answers[''](page([problem('old')])))
    expect(titles()).toEqual([])
    await act(async () => answers.new(page([problem('new')])))
    expect(titles()).toEqual(['Problem new'])
  })
})
