import { Auth0Provider, useAuth0, type AppState } from '@auth0/auth0-react'
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { ApiError, fetchCurrentUser } from '../api/client'
import type { UserProfile } from '../api/types'
import { loadAppEnvConfig } from '../config/env'
import { AuthContext } from './AuthContext'
import type { AuthContextValue, AuthErrorReason, AuthSessionState } from './types'

export interface AppAuthProviderProps {
  env?: Partial<ImportMetaEnv>
  children: ReactNode
}

type ProfileResult =
  | { kind: 'loaded'; profile: UserProfile }
  | { kind: 'error'; reason: AuthErrorReason; message: string }

const OAUTH_PARAM_RE = /[?&](code|state|error|error_description)=/

const INTERACTIVE_TOKEN_ERRORS = new Set([
  'login_required',
  'consent_required',
  'interaction_required',
  'mfa_required',
  'missing_refresh_token',
  'invalid_grant',
])

function isInteractiveTokenError(err: unknown): boolean {
  if (typeof err !== 'object' || err === null || !('error' in err)) {
    return false
  }
  const code = (err as { error?: unknown }).error
  return typeof code === 'string' && INTERACTIVE_TOKEN_ERRORS.has(code)
}

function resolveSafeReturnTo(candidate: unknown, origin: string): string {
  if (typeof candidate !== 'string') {
    return '/'
  }
  const trimmed = candidate.trim()
  if (!trimmed.startsWith('/') || trimmed.startsWith('//')) {
    return '/'
  }
  try {
    const parsed = new URL(trimmed, origin)
    if (parsed.origin !== origin) {
      return '/'
    }
    return `${parsed.pathname}${parsed.search}${parsed.hash}`
  } catch {
    return '/'
  }
}

function buildReturnTo(pathname: string, search: string, hash: string, origin: string): string {
  const cleanSearch = OAUTH_PARAM_RE.test(search) ? '' : search
  return resolveSafeReturnTo(`${pathname}${cleanSearch}${hash}`, origin)
}

function AuthSession({ children }: { children: ReactNode }) {
  const { isLoading, isAuthenticated, user, error, loginWithRedirect, logout, getAccessTokenSilently } = useAuth0()
  const location = useLocation()
  const [loaded, setLoaded] = useState<{ key: string; result: ProfileResult } | null>(null)
  const [actionError, setActionError] = useState<{ forAuth: boolean; message: string } | null>(null)
  const [attempt, setAttempt] = useState(0)

  const userSub = typeof user?.sub === 'string' ? user.sub : ''
  const requestKey = !isLoading && isAuthenticated ? `${userSub}#${attempt}` : null
  const returnTo = buildReturnTo(location.pathname, location.search, location.hash, window.location.origin)

  useEffect(() => {
    if (error && OAUTH_PARAM_RE.test(window.location.search)) {
      window.history.replaceState({}, document.title, window.location.pathname + window.location.hash)
    }
  }, [error])

  useEffect(() => {
    if (requestKey === null) {
      return
    }

    const controller = new AbortController()
    const setError = (reason: AuthErrorReason, message: string) => {
      if (!controller.signal.aborted) {
        setLoaded({ key: requestKey, result: { kind: 'error', reason, message } })
      }
    }

    const run = async () => {
      let token: string | undefined
      try {
        token = await getAccessTokenSilently()
      } catch (err) {
        if (isInteractiveTokenError(err)) {
          setError('token_error', 'Your session needs sign-in again.')
        } else {
          setError('network_error', 'Could not verify your session. Try again.')
        }
        return
      }

      if (controller.signal.aborted) {
        return
      }

      if (typeof token !== 'string' || token.trim() === '') {
        setError('token_error', 'Your session needs sign-in again.')
        return
      }

      try {
        const profile = await fetchCurrentUser(token, { signal: controller.signal })
        if (!controller.signal.aborted) {
          setLoaded({ key: requestKey, result: { kind: 'loaded', profile } })
        }
      } catch (err) {
        if (err instanceof ApiError) {
          setError(err.code, err.message)
        } else {
          setError('unexpected_error', 'Could not load your profile.')
        }
      }
    }

    void run()

    return () => {
      controller.abort()
    }
  }, [requestKey, getAccessTokenSilently])

  const signIn = useCallback(async () => {
    setActionError(null)
    try {
      await loginWithRedirect({ appState: { returnTo } })
    } catch {
      setActionError({ forAuth: isAuthenticated, message: 'Sign-in could not be started. Please try again.' })
    }
  }, [loginWithRedirect, isAuthenticated, returnTo])

  const signUp = useCallback(async () => {
    setActionError(null)
    try {
      await loginWithRedirect({
        appState: { returnTo },
        authorizationParams: { screen_hint: 'signup' },
      })
    } catch {
      setActionError({ forAuth: isAuthenticated, message: 'Registration could not be started. Please try again.' })
    }
  }, [loginWithRedirect, isAuthenticated, returnTo])

  const signOut = useCallback(async () => {
    setActionError(null)
    try {
      await logout({ logoutParams: { returnTo: window.location.origin } })
      setLoaded(null)
    } catch {
      setActionError({ forAuth: isAuthenticated, message: 'Sign-out could not be completed. Please try again.' })
    }
  }, [logout, isAuthenticated])

  const retryProfile = useCallback(() => {
    setActionError(null)
    setAttempt((n) => n + 1)
  }, [])

  const currentResult = requestKey !== null && loaded?.key === requestKey ? loaded.result : null
  const activeActionError = actionError?.forAuth === isAuthenticated ? actionError.message : null

  const state: AuthSessionState = useMemo(() => {
    if (isLoading) {
      return { status: 'loading' }
    }
    if (!isAuthenticated) {
      const authError = activeActionError ?? (error ? 'Sign-in could not be completed. Please try again.' : null)
      return { status: 'signed-out', authError }
    }
    if (currentResult?.kind === 'loaded') {
      return { status: 'authenticated', profile: currentResult.profile, actionError: activeActionError }
    }
    if (currentResult?.kind === 'error') {
      return {
        status: 'error',
        reason: currentResult.reason,
        message: currentResult.message,
        actionError: activeActionError,
      }
    }
    return { status: 'loading' }
  }, [isLoading, isAuthenticated, error, activeActionError, currentResult])

  const value = useMemo<AuthContextValue>(
    () => ({ state, signIn, signUp, signOut, retryProfile }),
    [state, signIn, signUp, signOut, retryProfile],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

function UnconfiguredAuthProvider({ invalidVars, children }: { invalidVars: string[]; children: ReactNode }) {
  const missingList = invalidVars.join(', ')

  useEffect(() => {
    if (import.meta.env.DEV && missingList !== '') {
      console.warn(`Auth0 is not configured. Check web/.env.local for: ${missingList}`)
    }
  }, [missingList])

  const value = useMemo<AuthContextValue>(
    () => ({
      state: { status: 'unconfigured' },
      signIn: async () => {},
      signUp: async () => {},
      signOut: async () => {},
      retryProfile: () => {},
    }),
    [],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

/**
 * Provides Auth0 SPA PKCE authentication with in-memory token storage and
 * fetches the caller's profile from GET /api/v1/me.
 */
export function AppAuthProvider({ env, children }: AppAuthProviderProps) {
  const config = loadAppEnvConfig(env)
  const navigate = useNavigate()

  const handleRedirectCallback = useCallback(
    (appState?: AppState) => {
      const target = resolveSafeReturnTo(appState?.returnTo, window.location.origin)
      void navigate(target, { replace: true })
    },
    [navigate],
  )

  if (!config.configured) {
    return <UnconfiguredAuthProvider invalidVars={config.invalidVars}>{children}</UnconfiguredAuthProvider>
  }

  return (
    <Auth0Provider
      domain={config.auth0.domain}
      clientId={config.auth0.clientId}
      cacheLocation="memory"
      authorizationParams={{
        redirect_uri: window.location.origin,
        audience: config.auth0.audience,
      }}
      onRedirectCallback={handleRedirectCallback}
    >
      <AuthSession>{children}</AuthSession>
    </Auth0Provider>
  )
}
