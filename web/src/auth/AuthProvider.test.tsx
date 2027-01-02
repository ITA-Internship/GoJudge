import { StrictMode, type ReactNode } from 'react'
import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AuthControls } from './AuthControls'
import { AppAuthProvider } from './AuthProvider'

interface CapturedAuth0ProviderProps {
  domain: string
  clientId: string
  cacheLocation?: string
  authorizationParams?: { redirect_uri?: string; audience?: string }
  onRedirectCallback?: (appState?: { returnTo?: unknown }) => void
  children?: ReactNode
}

const providerPropsSpy = vi.fn<(props: CapturedAuth0ProviderProps) => void>()
const loginWithRedirectMock = vi.fn()
const logoutMock = vi.fn()
const getAccessTokenSilentlyMock = vi.fn()

let mockAuth0State: {
  isLoading: boolean
  isAuthenticated: boolean
  user?: { sub?: string }
  error?: Error
} = {
  isLoading: false,
  isAuthenticated: false,
}

vi.mock('@auth0/auth0-react', () => ({
  Auth0Provider: (props: CapturedAuth0ProviderProps) => {
    providerPropsSpy(props)
    return <>{props.children}</>
  },
  useAuth0: () => ({
    ...mockAuth0State,
    loginWithRedirect: loginWithRedirectMock,
    logout: logoutMock,
    getAccessTokenSilently: getAccessTokenSilentlyMock,
  }),
}))

const VALID_ENV = {
  VITE_AUTH0_DOMAIN: 'example.us.auth0.com',
  VITE_AUTH0_CLIENT_ID: 'spa-client-id',
  VITE_AUTH0_AUDIENCE: 'https://gojudge-api',
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function LocationProbe() {
  const location = useLocation()
  return <output data-testid="location">{`${location.pathname}${location.search}${location.hash}`}</output>
}

function renderWithRouter(
  ui: ReactNode,
  { initialEntries = ['/'], strict = false }: { initialEntries?: string[]; strict?: boolean } = {},
) {
  const tree = <MemoryRouter initialEntries={initialEntries}>{ui}</MemoryRouter>
  return render(strict ? <StrictMode>{tree}</StrictMode> : tree)
}

afterEach(() => {
  vi.restoreAllMocks()
  providerPropsSpy.mockReset()
  loginWithRedirectMock.mockReset()
  logoutMock.mockReset()
  getAccessTokenSilentlyMock.mockReset()
  mockAuth0State = { isLoading: false, isAuthenticated: false }
  window.history.replaceState({}, document.title, '/')
})

describe('AppAuthProvider', () => {
  it('renders unconfigured state and logs only variable names when VITE_AUTH0_* are missing', () => {
    const warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})

    renderWithRouter(
      <AppAuthProvider env={{}}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(screen.getByRole('status')).toHaveTextContent('Auth not configured')
    expect(providerPropsSpy).not.toHaveBeenCalled()
    expect(warnSpy).toHaveBeenCalledWith(expect.stringContaining('VITE_AUTH0_DOMAIN'))
  })

  it('configures Auth0Provider with memory cache and PKCE audience and delegates Sign in / Sign up', async () => {
    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    const props = providerPropsSpy.mock.calls[0][0]
    expect(props.domain).toBe('example.us.auth0.com')
    expect(props.clientId).toBe('spa-client-id')
    expect(props.cacheLocation).toBe('memory')
    expect(props.authorizationParams).toEqual({
      redirect_uri: window.location.origin,
      audience: 'https://gojudge-api',
    })
    expect(props.onRedirectCallback).toEqual(expect.any(Function))

    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(loginWithRedirectMock).toHaveBeenCalledWith({ appState: { returnTo: '/' } })

    await userEvent.click(screen.getByRole('button', { name: 'Sign up' }))
    expect(loginWithRedirectMock).toHaveBeenCalledWith({
      appState: { returnTo: '/' },
      authorizationParams: { screen_hint: 'signup' },
    })
  })

  it('passes the current problem route as returnTo and restores it after Auth0 callback', async () => {
    const problemRoute = '/problems/d916c178-d2d9-4f44-96c3-44b5d33a9cfb?view=full#example'
    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
        <LocationProbe />
      </AppAuthProvider>,
      { initialEntries: [problemRoute] },
    )

    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(loginWithRedirectMock).toHaveBeenCalledWith({ appState: { returnTo: problemRoute } })

    await userEvent.click(screen.getByRole('button', { name: 'Sign up' }))
    expect(loginWithRedirectMock).toHaveBeenCalledWith({
      appState: { returnTo: problemRoute },
      authorizationParams: { screen_hint: 'signup' },
    })

    const callback = providerPropsSpy.mock.calls[0][0].onRedirectCallback
    expect(callback).toBeDefined()

    act(() => {
      callback?.({ returnTo: '/problems/941a0d6a-0f1b-4265-8d5c-40120718d37b' })
    })
    expect(screen.getByTestId('location')).toHaveTextContent('/problems/941a0d6a-0f1b-4265-8d5c-40120718d37b')
  })

  it.each([
    'https://evil.example/steal',
    '//evil.example/steal',
    '/\\evil.example/steal',
    'javascript:alert(1)',
    'relative/path',
    '',
    undefined,
  ])('falls back to / when onRedirectCallback receives unsafe returnTo %j', (unsafeReturnTo) => {
    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <LocationProbe />
      </AppAuthProvider>,
      { initialEntries: ['/problems/initial'] },
    )

    const callback = providerPropsSpy.mock.calls[0][0].onRedirectCallback
    act(() => {
      callback?.({ returnTo: unsafeReturnTo })
    })

    expect(screen.getByTestId('location')).toHaveTextContent(/^\/$/)
  })

  it('strips OAuth query parameters from returnTo before starting a new sign-in', async () => {
    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
      { initialEntries: ['/problems/123?error=access_denied&state=abc#section'] },
    )

    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(loginWithRedirectMock).toHaveBeenCalledWith({
      appState: { returnTo: '/problems/123#section' },
    })
  })

  it('stays in loading state while Auth0 initializes', () => {
    mockAuth0State = { isLoading: true, isAuthenticated: false }
    const fetchSpy = vi.spyOn(globalThis, 'fetch')

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(screen.getByRole('status')).toHaveTextContent('Loading account…')
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('cleans OAuth error callback parameters from URL while preserving hash and keeping user signed out', async () => {
    window.history.replaceState(
      {},
      document.title,
      '/?error=access_denied&error_description=User+cancelled&state=abc#section',
    )
    mockAuth0State = {
      isLoading: false,
      isAuthenticated: false,
      error: new Error('access_denied'),
    }

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(screen.getByRole('alert')).toHaveTextContent('Sign-in could not be completed. Please try again.')
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
    await waitFor(() => {
      expect(window.location.search).toBe('')
      expect(window.location.hash).toBe('#section')
    })
  })

  it('loads profile from GET /api/v1/me cleanly once inside React StrictMode', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock.mockResolvedValue('strict-mode-token')
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({
        id: '6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c',
        email: 'learner@example.com',
        display_name: 'Learner',
        role: 'learner',
      }),
    )

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
      { strict: true },
    )

    expect(await screen.findByText('Learner')).toBeInTheDocument()
    expect(screen.getByText('learner')).toBeInTheDocument()
    expect(fetchSpy).toHaveBeenCalledTimes(1)
    expect(fetchSpy).toHaveBeenCalledWith(
      '/api/v1/me',
      expect.objectContaining({
        method: 'GET',
        headers: {
          Accept: 'application/json',
          Authorization: 'Bearer strict-mode-token',
        },
      }),
    )
  })

  it('keeps profile visible on signOut failure and clears the stale alert once signed out', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock.mockResolvedValue('tok')
    logoutMock.mockRejectedValueOnce(new Error('logout redirect failed'))
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({ id: 'u-1', email: 'learner@example.com', display_name: 'Learner', role: 'learner' }),
    )

    const { rerender } = renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(await screen.findByText('Learner')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Sign out' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Sign-out could not be completed. Please try again.')
    expect(screen.getByText('Learner')).toBeInTheDocument()
    expect(screen.queryByText('Loading account…')).not.toBeInTheDocument()

    // Once the user becomes signed out, the earlier sign-out action error must not leak
    mockAuth0State = { isLoading: false, isAuthenticated: false }
    rerender(
      <MemoryRouter>
        <AppAuthProvider env={VALID_ENV}>
          <AuthControls />
        </AppAuthProvider>
      </MemoryRouter>,
    )
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('offers interactive Sign in on login_required token error without calling /api/v1/me', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock.mockRejectedValue(Object.assign(new Error('Login required'), { error: 'login_required' }))
    const fetchSpy = vi.spyOn(globalThis, 'fetch')

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(await screen.findByRole('alert')).toHaveTextContent('Your session needs sign-in again.')
    expect(fetchSpy).not.toHaveBeenCalled()
    expect(screen.queryByRole('button', { name: 'Retry' })).not.toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(loginWithRedirectMock).toHaveBeenCalledWith({ appState: { returnTo: '/' } })
  })

  it('offers manual Retry on transient token network error and recovers', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock
      .mockRejectedValueOnce(Object.assign(new Error('Network error'), { error: 'network_error' }))
      .mockResolvedValueOnce('recovered-token')
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({ id: 'u-1', email: 'learner@example.com', display_name: 'Learner', role: 'learner' }),
    )

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(await screen.findByRole('alert')).toHaveTextContent('Could not verify your session. Try again.')
    expect(screen.queryByRole('button', { name: 'Sign in' })).not.toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(await screen.findByText('Learner')).toBeInTheDocument()
  })

  it('shows Sign in on 401 unauthorized without auto-retrying', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock.mockResolvedValue('stale-token')
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValue(jsonResponse({ error: { code: 'unauthorized', message: 'Authentication required.' } }, 401))

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(await screen.findByRole('alert')).toHaveTextContent('Sign-in is no longer valid. Please sign in again.')
    expect(fetchSpy).toHaveBeenCalledTimes(1)

    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(loginWithRedirectMock).toHaveBeenCalledWith({ appState: { returnTo: '/' } })
  })

  it('shows Retry on 503 without auto-retrying and recovers on manual Retry', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock.mockResolvedValue('tok')
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(
        jsonResponse({ error: { code: 'service_unavailable', message: 'Authentication service unavailable.' } }, 503),
      )
      .mockResolvedValueOnce(
        jsonResponse({ id: 'u-2', email: 'admin@example.com', display_name: 'Admin', role: 'administrator' }),
      )

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(await screen.findByRole('alert')).toHaveTextContent('Authentication service unavailable.')
    expect(fetchSpy).toHaveBeenCalledTimes(1)

    await userEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(await screen.findByText('Admin')).toBeInTheDocument()
    expect(screen.getByText('administrator')).toBeInTheDocument()
    expect(fetchSpy).toHaveBeenCalledTimes(2)
  })

  it('ignores a late /api/v1/me response if the session signs out mid-flight', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock.mockResolvedValue('tok')

    let resolveFetch!: (res: Response) => void
    let capturedSignal: AbortSignal | undefined
    vi.spyOn(globalThis, 'fetch').mockImplementation(
      (_url, init) =>
        new Promise<Response>((resolve) => {
          capturedSignal = init?.signal ?? undefined
          resolveFetch = resolve
        }),
    )

    const { rerender } = renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    await waitFor(() => expect(capturedSignal).toBeDefined())
    expect(screen.getByRole('status')).toHaveTextContent('Loading account…')

    mockAuth0State = { isLoading: false, isAuthenticated: false }
    rerender(
      <MemoryRouter>
        <AppAuthProvider env={VALID_ENV}>
          <AuthControls />
        </AppAuthProvider>
      </MemoryRouter>,
    )

    expect(capturedSignal?.aborted).toBe(true)
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()

    await act(async () => {
      resolveFetch(jsonResponse({ id: 'u-1', email: null, display_name: 'Late User', role: 'learner' }))
    })
    expect(screen.queryByText('Late User')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
  })

  it('handles signIn and signUp provider rejections safely while keeping user signed out', async () => {
    loginWithRedirectMock.mockRejectedValue(new Error('network down'))

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    await userEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Sign-in could not be started. Please try again.')

    await userEvent.click(screen.getByRole('button', { name: 'Sign up' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Registration could not be started. Please try again.')
  })

  it('calls Auth0 logout with returnTo on Sign out', async () => {
    mockAuth0State = { isLoading: false, isAuthenticated: true, user: { sub: 'auth0|learner-1' } }
    getAccessTokenSilentlyMock.mockResolvedValue('tok')
    logoutMock.mockResolvedValue(undefined)
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({ id: 'u-1', email: 'learner@example.com', display_name: 'Learner', role: 'learner' }),
    )

    renderWithRouter(
      <AppAuthProvider env={VALID_ENV}>
        <AuthControls />
      </AppAuthProvider>,
    )

    expect(await screen.findByText('Learner')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Sign out' }))
    expect(logoutMock).toHaveBeenCalledWith({ logoutParams: { returnTo: window.location.origin } })
  })
})

describe('useAuth', () => {
  it('throws when called outside AppAuthProvider', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {})
    expect(() => render(<AuthControls />)).toThrow('useAuth must be used within AppAuthProvider')
    spy.mockRestore()
  })
})
