import { StrictMode } from 'react'
import { act, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchProblemDetails, ProblemApiError, type ProblemDetails, type ProblemDetailsLoader } from '../api/problems'
import { AuthContext } from '../auth/AuthContext'
import type { AuthContextValue, AuthSessionState } from '../auth/types'
import type { GoEditorProps } from '../editor/GoEditor'
import { BINARY_SEARCH_PROBLEM, SUM_HANDLER_PROBLEM } from '../fixtures/problemDetails'
import { ProblemDetailsPage } from './ProblemDetailsPage'

const markdownRenderSpy = vi.fn()

vi.mock('react-markdown', async (importOriginal) => {
  const mod = await importOriginal<typeof import('react-markdown')>()
  const ActualMarkdown = mod.default
  return {
    ...mod,
    default: function SpyMarkdown(props: Parameters<typeof ActualMarkdown>[0]) {
      markdownRenderSpy(props.children)
      return ActualMarkdown(props)
    },
  }
})

vi.mock('../editor/GoEditor', () => ({
  GoEditor: ({ problemId, initialValue, onContentChange }: GoEditorProps) => (
    <textarea
      aria-label={`editor ${problemId}`}
      defaultValue={initialValue}
      onChange={(e) => onContentChange?.(e.target.value, e.target.value.trim() === '')}
    />
  ),
}))

const AUTHENTICATED_STATE: AuthSessionState = {
  status: 'authenticated',
  profile: {
    id: 'user-1',
    email: 'learner@example.com',
    display_name: 'Learner',
    role: 'learner',
  },
  actionError: null,
}

const SIGNED_OUT_STATE: AuthSessionState = {
  status: 'signed-out',
  authError: null,
}

function makeAuthValue(state: AuthSessionState, overrides: Partial<AuthContextValue> = {}): AuthContextValue {
  return {
    state,
    signIn: vi.fn(async () => {}),
    signUp: vi.fn(async () => {}),
    signOut: vi.fn(async () => {}),
    retryProfile: vi.fn(),
    ...overrides,
  }
}

function renderPage(options: {
  route?: string
  auth?: AuthContextValue
  loadDetails?: ProblemDetailsLoader
  timeoutMs?: number
}) {
  const {
    route = `/problems/${BINARY_SEARCH_PROBLEM.id}`,
    auth = makeAuthValue(AUTHENTICATED_STATE),
    loadDetails,
    timeoutMs = 10_000,
  } = options

  return {
    auth,
    ...render(
      <AuthContext.Provider value={auth}>
        <MemoryRouter initialEntries={[route]}>
          <Routes>
            <Route path="/" element={<p>Catalogue Home</p>} />
            <Route
              path="/problems/:problemId"
              element={<ProblemDetailsPage loadDetails={loadDetails} timeoutMs={timeoutMs} />}
            />
          </Routes>
        </MemoryRouter>
      </AuthContext.Provider>,
    ),
  }
}

afterEach(() => {
  markdownRenderSpy.mockClear()
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('ProblemDetailsPage', () => {
  it('renders published details, public example, and starter template with a single request', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)

    renderPage({ loadDetails })

    const detailsPanel = await screen.findByLabelText('Problem details')
    expect(within(detailsPanel).getByRole('heading', { level: 1, name: 'Binary Search' })).toBeInTheDocument()
    expect(within(detailsPanel).getByText('Easy')).toBeInTheDocument()

    const contract = within(detailsPanel).getByLabelText('Submission contract')
    expect(within(contract).getByText('binarysearch')).toBeInTheDocument()
    expect(within(contract).getByText('func BinarySearch(nums []int, target int) int')).toBeInTheDocument()
    expect(within(detailsPanel).getByText(/target = 9/)).toBeInTheDocument()

    const editor = await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)
    expect(editor).toHaveValue(BINARY_SEARCH_PROBLEM.starter_template)
    expect(screen.queryByText(/No usable starter template/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /run|submit/i })).not.toBeInTheDocument()

    expect(loadDetails).toHaveBeenCalledTimes(1)
    expect(loadDetails).toHaveBeenCalledWith(BINARY_SEARCH_PROBLEM.id, expect.objectContaining({ timeoutMs: 10_000 }))
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it.each([
    ['null', null],
    ['whitespace-only', '   \n\t  '],
  ])('opens an empty editor with notice when starter_template is %s and sends one request', async (_label, template) => {
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce({
      ...BINARY_SEARCH_PROBLEM,
      starter_template: template,
    })

    renderPage({ loadDetails })

    const editor = await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)
    expect(editor).toHaveValue('')
    expect(screen.getByText(/No usable starter template is available/)).toBeInTheDocument()
    expect(loadDetails).toHaveBeenCalledTimes(1)
  })

  it('shows details and a sign-in prompt instead of the editor for a visitor', async () => {
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)
    const { auth } = renderPage({
      auth: makeAuthValue(SIGNED_OUT_STATE),
      loadDetails,
    })

    const detailsPanel = await screen.findByLabelText('Problem details')
    expect(within(detailsPanel).getByRole('heading', { level: 1, name: 'Binary Search' })).toBeInTheDocument()
    const contract = within(detailsPanel).getByLabelText('Submission contract')
    expect(within(contract).getByText('binarysearch')).toBeInTheDocument()
    expect(screen.getByText('Sign in to solve this problem')).toBeInTheDocument()
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(auth.signIn).toHaveBeenCalledTimes(1)
  })

  it.each<[string, AuthSessionState]>([
    ['loading', { status: 'loading' }],
    ['unconfigured', { status: 'unconfigured' }],
    ['error', { status: 'error', reason: 'service_unavailable', message: 'Profile unavailable.', actionError: null }],
  ])('does not mount the editor while auth is %s', async (_label, authState) => {
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)
    renderPage({ auth: makeAuthValue(authState), loadDetails })

    await screen.findByLabelText('Problem details')
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()
  })

  it('renders unsafe statement content, package, and symbol safely as text', async () => {
    const unsafeProblem = {
      ...BINARY_SEARCH_PROBLEM,
      package: '<b>pkg</b>',
      symbol: '<script>window.__sym=1</script>',
      statement:
        '# Heading\n\n```go\nfunc F() {}\n```\n\n<img src=x onerror=alert(1)>\n\n[a](javascript:alert(1)) [b](https://go.dev)\n\n![d](https://example.com/d.png)\n',
    }
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce(unsafeProblem)

    const { container } = renderPage({
      auth: makeAuthValue(SIGNED_OUT_STATE),
      loadDetails,
    })

    await screen.findByLabelText('Problem details')
    expect(screen.getByRole('heading', { name: 'Heading' })).toBeInTheDocument()
    expect(container.querySelector('pre code')).toHaveTextContent('func F() {}')
    expect(container.textContent).toContain('<img src=x onerror=alert(1)>')
    expect(container.textContent).toContain('<b>pkg</b>')
    expect(container.textContent).toContain('<script>window.__sym=1</script>')
    expect(screen.queryByRole('link', { name: 'a' })).not.toBeInTheDocument()
    const safeLink = screen.getByRole('link', { name: 'b' })
    expect(safeLink).toHaveAttribute('href', 'https://go.dev')
    expect(safeLink).toHaveAttribute('rel', 'noopener noreferrer nofollow')
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('script')).toBeNull()
    expect(screen.getByText('d')).toBeInTheDocument()
  })

  it.each([404, 400])('shows Problem not found with a link to the catalogue on HTTP %i', async (status) => {
    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockRejectedValueOnce(new ProblemApiError('not_found', 'Problem not found.', status))

    renderPage({ route: '/problems/missing-id', loadDetails })

    expect(await screen.findByRole('heading', { name: 'Problem not found' })).toBeInTheDocument()
    const link = screen.getByRole('link', { name: 'Back to catalogue' })
    expect(link).toHaveAttribute('href', '/')

    await userEvent.click(link)
    expect(await screen.findByText('Catalogue Home')).toBeInTheDocument()
  })

  it('shows an error with Try again on 503, does not auto-retry, and recovers on manual retry', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockRejectedValueOnce(new ProblemApiError('service_unavailable', 'Problem details are temporarily unavailable.', 503))
      .mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)

    renderPage({ loadDetails })

    expect(await screen.findByRole('heading', { name: 'Could not load problem' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument()
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()

    await act(async () => {
      await vi.advanceTimersByTimeAsync(60_000)
    })
    expect(loadDetails).toHaveBeenCalledTimes(1)

    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).toHaveValue(
      BINARY_SEARCH_PROBLEM.starter_template,
    )
    expect(loadDetails).toHaveBeenCalledTimes(2)
  })

  it('shows an error with Try again after a 10-second timeout and recovers on retry', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockImplementationOnce(() => new Promise(() => {}))
      .mockResolvedValueOnce(SUM_HANDLER_PROBLEM)

    renderPage({ route: `/problems/${SUM_HANDLER_PROBLEM.id}`, loadDetails, timeoutMs: 10_000 })

    expect(screen.getByRole('status')).toHaveTextContent('Loading problem')

    await act(async () => {
      await vi.advanceTimersByTimeAsync(10_000)
    })

    expect(await screen.findByRole('heading', { name: 'Could not load problem' })).toBeInTheDocument()
    expect(screen.getByText(/timed out/i)).toBeInTheDocument()
    expect(loadDetails).toHaveBeenCalledTimes(1)

    await act(async () => {
      await vi.advanceTimersByTimeAsync(30_000)
    })
    expect(loadDetails).toHaveBeenCalledTimes(1)

    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByLabelText(`editor ${SUM_HANDLER_PROBLEM.id}`)).toHaveValue(
      SUM_HANDLER_PROBLEM.starter_template,
    )
    expect(loadDetails).toHaveBeenCalledTimes(2)
  })

  it('never displays hidden assets returned unexpectedly by the API', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          ...SUM_HANDLER_PROBLEM,
          hidden_tests: 'SECRET_HIDDEN_CASE_TOKEN',
          sample_tests: 'SECRET_SAMPLE_TEST_CODE',
          reference_solution: 'SECRET_REFERENCE_SOLUTION',
          limits: { timeMs: 2000, memoryMb: 256 },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    const { container } = renderPage({
      route: `/problems/${SUM_HANDLER_PROBLEM.id}`,
      loadDetails: fetchProblemDetails,
    })

    await screen.findByLabelText(`editor ${SUM_HANDLER_PROBLEM.id}`)
    expect(container.textContent).not.toContain('SECRET_HIDDEN_CASE_TOKEN')
    expect(container.textContent).not.toContain('SECRET_SAMPLE_TEST_CODE')
    expect(container.textContent).not.toContain('SECRET_REFERENCE_SOLUTION')
  })

  it('updates editor status bar on content changes and supports keyboard panel resizing', async () => {
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)
    renderPage({ loadDetails })

    const editor = await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)
    await userEvent.clear(editor)
    expect(screen.getByText('Blank: yes')).toBeInTheDocument()

    await userEvent.type(editor, 'package binarysearch')
    expect(screen.getByText('Blank: no')).toBeInTheDocument()
    expect(screen.getByText(/Size: 20 \//)).toBeInTheDocument()

    const workspace = screen.getByRole('main')
    Object.defineProperty(workspace, 'clientWidth', { configurable: true, value: 1200 })
    const splitter = screen.getByRole('separator', { name: 'Resize panels' })
    expect(Number(splitter.getAttribute('aria-valuemin'))).toBe(280)
    expect(Number(splitter.getAttribute('aria-valuemax'))).toBeGreaterThanOrEqual(
      Number(splitter.getAttribute('aria-valuenow')),
    )
    const initialWidth = Number(splitter.getAttribute('aria-valuenow'))
    splitter.focus()
    await userEvent.keyboard('{ArrowRight}')
    expect(Number(splitter.getAttribute('aria-valuenow'))).toBeGreaterThan(initialWidth)
    expect(Number(splitter.getAttribute('aria-valuemax'))).toBe(1200 - 8 - 360)
    await userEvent.keyboard('{ArrowLeft}')
    expect(Number(splitter.getAttribute('aria-valuenow'))).toBe(initialWidth)
  })

  it('does not reparse unchanged problem statements while editing code', async () => {
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)
    renderPage({ loadDetails })

    const editor = await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)
    const rendersAfterLoad = markdownRenderSpy.mock.calls.length
    expect(rendersAfterLoad).toBeGreaterThan(0)

    await userEvent.type(editor, '// edit 1')
    await userEvent.type(editor, '// edit 2')

    expect(markdownRenderSpy.mock.calls.length).toBe(rendersAfterLoad)
  })

  it('does not show stale details when returning to a pending problem (A -> B -> A)', async () => {
    let resolveSecondA: (problem: ProblemDetails) => void = () => {}
    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)
      .mockImplementationOnce(() => new Promise(() => {}))
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveSecondA = resolve
          }),
      )

    const auth = makeAuthValue(AUTHENTICATED_STATE)
    const { rerender } = render(
      <AuthContext.Provider value={auth}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={BINARY_SEARCH_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).toHaveValue(
      BINARY_SEARCH_PROBLEM.starter_template,
    )

    rerender(
      <AuthContext.Provider value={auth}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={SUM_HANDLER_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('status')).toHaveTextContent('Loading problem')
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()

    rerender(
      <AuthContext.Provider value={auth}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={BINARY_SEARCH_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('status')).toHaveTextContent('Loading problem')
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()
    expect(loadDetails).toHaveBeenCalledTimes(3)

    const refreshed = { ...BINARY_SEARCH_PROBLEM, title: 'Binary Search Updated' }
    await act(async () => {
      resolveSecondA(refreshed)
    })

    const details = await screen.findByLabelText('Problem details')
    expect(within(details).getByRole('heading', { level: 1, name: 'Binary Search Updated' })).toBeInTheDocument()
  })

  it('resets retry state when switching problems', async () => {
    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockRejectedValueOnce(new ProblemApiError('service_unavailable', 'Temporarily unavailable.', 503))
      .mockImplementationOnce(() => new Promise(() => {}))
      .mockImplementationOnce(() => new Promise(() => {}))

    const auth = makeAuthValue(AUTHENTICATED_STATE)
    const { rerender } = render(
      <AuthContext.Provider value={auth}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={BINARY_SEARCH_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    await screen.findByRole('heading', { name: 'Could not load problem' })
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(screen.getByRole('status')).toHaveTextContent('Retrying')

    rerender(
      <AuthContext.Provider value={auth}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={SUM_HANDLER_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )
    expect(screen.getByRole('status')).toHaveTextContent('Loading problem')
    expect(screen.getByRole('status')).not.toHaveTextContent('Retrying')
  })

  it('ignores a late response after switching problems', async () => {
    let resolveA: (problem: ProblemDetails) => void = () => {}
    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveA = resolve
          }),
      )
      .mockResolvedValueOnce(SUM_HANDLER_PROBLEM)

    const auth = makeAuthValue(AUTHENTICATED_STATE)
    const { rerender } = render(
      <AuthContext.Provider value={auth}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={BINARY_SEARCH_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    rerender(
      <AuthContext.Provider value={auth}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={SUM_HANDLER_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(await screen.findByLabelText(`editor ${SUM_HANDLER_PROBLEM.id}`)).toHaveValue(
      SUM_HANDLER_PROBLEM.starter_template,
    )

    await act(async () => {
      resolveA(BINARY_SEARCH_PROBLEM)
    })

    const details = screen.getByLabelText('Problem details')
    expect(within(details).getByRole('heading', { level: 1, name: 'Sum Handler' })).toBeInTheDocument()
    expect(screen.getByLabelText(`editor ${SUM_HANDLER_PROBLEM.id}`)).toBeInTheDocument()
  })

  it('ignores a late response after timeout and successful retry', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime })
    let resolveTimedOut: (problem: ProblemDetails) => void = () => {}
    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveTimedOut = resolve
          }),
      )
      .mockResolvedValueOnce(SUM_HANDLER_PROBLEM)

    renderPage({ route: `/problems/${SUM_HANDLER_PROBLEM.id}`, loadDetails, timeoutMs: 10_000 })

    await act(async () => {
      await vi.advanceTimersByTimeAsync(10_000)
    })
    await screen.findByRole('heading', { name: 'Could not load problem' })

    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByLabelText(`editor ${SUM_HANDLER_PROBLEM.id}`)).toHaveValue(
      SUM_HANDLER_PROBLEM.starter_template,
    )

    await act(async () => {
      resolveTimedOut(BINARY_SEARCH_PROBLEM)
    })

    const details = screen.getByLabelText('Problem details')
    expect(within(details).getByRole('heading', { level: 1, name: 'Sum Handler' })).toBeInTheDocument()
  })

  it('does not reload details when auth state changes and hides the editor after sign-out', async () => {
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValue(BINARY_SEARCH_PROBLEM)

    const { rerender } = render(
      <AuthContext.Provider value={makeAuthValue(SIGNED_OUT_STATE)}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={BINARY_SEARCH_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    await screen.findByLabelText('Problem details')
    expect(screen.getByText('Sign in to solve this problem')).toBeInTheDocument()
    expect(loadDetails).toHaveBeenCalledTimes(1)

    rerender(
      <AuthContext.Provider value={makeAuthValue(AUTHENTICATED_STATE)}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={BINARY_SEARCH_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).toHaveValue(
      BINARY_SEARCH_PROBLEM.starter_template,
    )
    expect(loadDetails).toHaveBeenCalledTimes(1)

    rerender(
      <AuthContext.Provider value={makeAuthValue(SIGNED_OUT_STATE)}>
        <MemoryRouter>
          <ProblemDetailsPage problemId={BINARY_SEARCH_PROBLEM.id} loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(screen.getByText('Sign in to solve this problem')).toBeInTheDocument()
    expect(screen.queryByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)).not.toBeInTheDocument()
    expect(loadDetails).toHaveBeenCalledTimes(1)
  })

  it('offers sign-in or profile retry actions when auth is in an error state', async () => {
    const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValue(BINARY_SEARCH_PROBLEM)

    const { auth: unauthContext, unmount } = renderPage({
      auth: makeAuthValue({
        status: 'error',
        reason: 'unauthorized',
        message: 'Session expired.',
        actionError: null,
      }),
      loadDetails,
    })

    await screen.findByLabelText('Problem details')
    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(unauthContext.signIn).toHaveBeenCalledTimes(1)
    unmount()

    const { auth: retryContext } = renderPage({
      auth: makeAuthValue({
        status: 'error',
        reason: 'service_unavailable',
        message: 'Profile unavailable.',
        actionError: null,
      }),
      loadDetails,
    })

    await screen.findByLabelText('Problem details')
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(retryContext.retryProfile).toHaveBeenCalledTimes(1)
  })

  it('shows Problem not found without calling the loader when problemId is blank', () => {
    const loadDetails = vi.fn<ProblemDetailsLoader>()

    render(
      <AuthContext.Provider value={makeAuthValue(AUTHENTICATED_STATE)}>
        <MemoryRouter>
          <ProblemDetailsPage problemId="   " loadDetails={loadDetails} />
        </MemoryRouter>
      </AuthContext.Provider>,
    )

    expect(screen.getByRole('heading', { name: 'Problem not found' })).toBeInTheDocument()
    expect(loadDetails).not.toHaveBeenCalled()
  })

  it('cancels the initial StrictMode request cleanly, renders from the single active response, and ignores stale output', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    const signals: Array<AbortSignal | undefined> = []
    let resolveAbortedFirst: (problem: ProblemDetails) => void = () => {}

    const loadDetails = vi
      .fn<ProblemDetailsLoader>()
      .mockImplementationOnce((_id, options) => {
        signals.push(options?.signal)
        return new Promise((resolve) => {
          resolveAbortedFirst = resolve
        })
      })
      .mockImplementationOnce(async (_id, options) => {
        signals.push(options?.signal)
        return BINARY_SEARCH_PROBLEM
      })

    render(
      <StrictMode>
        <AuthContext.Provider value={makeAuthValue(AUTHENTICATED_STATE)}>
          <MemoryRouter initialEntries={[`/problems/${BINARY_SEARCH_PROBLEM.id}`]}>
            <Routes>
              <Route path="/problems/:problemId" element={<ProblemDetailsPage loadDetails={loadDetails} />} />
            </Routes>
          </MemoryRouter>
        </AuthContext.Provider>
      </StrictMode>,
    )

    const editor = await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)
    expect(editor).toHaveValue(BINARY_SEARCH_PROBLEM.starter_template)
    expect(signals).toHaveLength(2)
    expect(signals[0]?.aborted).toBe(true)
    expect(signals[1]?.aborted).toBe(false)
    expect(fetchSpy).not.toHaveBeenCalled()

    await act(async () => {
      resolveAbortedFirst({ ...BINARY_SEARCH_PROBLEM, title: 'Stale StrictMode Title' })
    })

    const details = screen.getByLabelText('Problem details')
    expect(within(details).getByRole('heading', { level: 1, name: 'Binary Search' })).toBeInTheDocument()
    expect(screen.queryByText('Stale StrictMode Title')).not.toBeInTheDocument()
  })

  it('subtracts workspace padding and clamps panel width via ResizeObserver when the container shrinks', async () => {
    const observerCallbacks: ResizeObserverCallback[] = []
    const disconnectSpy = vi.fn()

    class MockResizeObserver implements ResizeObserver {
      constructor(cb: ResizeObserverCallback) {
        observerCallbacks.push(cb)
      }
      observe() {}
      unobserve() {}
      disconnect() {
        disconnectSpy()
      }
    }

    vi.stubGlobal('ResizeObserver', MockResizeObserver)

    try {
      const loadDetails = vi.fn<ProblemDetailsLoader>().mockResolvedValueOnce(BINARY_SEARCH_PROBLEM)
      const { unmount } = renderPage({ loadDetails })

      await screen.findByLabelText(`editor ${BINARY_SEARCH_PROBLEM.id}`)

      const workspace = screen.getByRole('main')
      workspace.style.paddingLeft = '8px'
      workspace.style.paddingRight = '8px'
      let currentWidth = 1400
      Object.defineProperty(workspace, 'clientWidth', {
        configurable: true,
        get: () => currentWidth,
      })

      const triggerResize = () => {
        act(() => {
          for (const cb of observerCallbacks) {
            cb([], {} as ResizeObserver)
          }
        })
      }

      triggerResize()

      const splitter = screen.getByRole('separator', { name: 'Resize panels' })
      // 1400 - 16px horizontal padding - 8px splitter - 360px editor min = 1016px
      expect(Number(splitter.getAttribute('aria-valuemax'))).toBe(1016)

      // Expand description panel well past what a 900px window can hold.
      splitter.focus()
      for (let i = 0; i < 20; i += 1) {
        await userEvent.keyboard('{ArrowRight}')
      }
      expect(Number(splitter.getAttribute('aria-valuenow'))).toBeGreaterThan(800)

      // Shrink viewport to 900px; editor must keep at least 360px -> max side width = 900 - 16 - 8 - 360 = 516.
      currentWidth = 900
      triggerResize()

      expect(Number(splitter.getAttribute('aria-valuemax'))).toBe(516)
      expect(Number(splitter.getAttribute('aria-valuenow'))).toBe(516)

      unmount()
      expect(disconnectSpy).toHaveBeenCalledTimes(1)
    } finally {
      vi.unstubAllGlobals()
    }
  })
})
