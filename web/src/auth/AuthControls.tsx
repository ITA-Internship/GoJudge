import { useAuth } from './AuthContext'
import { formatProfileName } from './types'

export function AuthControls() {
  const { state, signIn, signUp, signOut, retryProfile } = useAuth()

  if (state.status === 'loading') {
    return (
      <div className="auth-controls" role="group" aria-label="Account">
        <span role="status" className="auth-status">
          Loading account…
        </span>
      </div>
    )
  }

  if (state.status === 'unconfigured') {
    return (
      <div className="auth-controls" role="group" aria-label="Account">
        <span role="status" className="auth-status auth-status-muted">
          Auth not configured
        </span>
      </div>
    )
  }

  if (state.status === 'signed-out') {
    return (
      <div className="auth-controls" role="group" aria-label="Account">
        {state.authError && (
          <span role="alert" className="auth-error-text">
            {state.authError}
          </span>
        )}
        <button type="button" className="auth-btn-secondary" onClick={() => void signUp()}>
          Sign up
        </button>
        <button type="button" className="auth-btn-primary" onClick={() => void signIn()}>
          Sign in
        </button>
      </div>
    )
  }

  if (state.status === 'error') {
    const needsSignIn = state.reason === 'unauthorized' || state.reason === 'token_error'
    return (
      <div className="auth-controls" role="group" aria-label="Account">
        <span role="alert" className="auth-error-text">
          {state.actionError ?? state.message}
        </span>
        {needsSignIn ? (
          <button type="button" className="auth-btn-primary" onClick={() => void signIn()}>
            Sign in
          </button>
        ) : (
          <button type="button" className="auth-btn-secondary" onClick={retryProfile}>
            Retry
          </button>
        )}
        <button type="button" className="auth-btn-secondary" onClick={() => void signOut()}>
          Sign out
        </button>
      </div>
    )
  }

  const label = formatProfileName(state.profile)
  const roleClass = state.profile.role === 'administrator' ? 'pill pill-admin' : 'pill pill-muted'

  return (
    <div className="auth-controls" role="group" aria-label="Account">
      {state.actionError && (
        <span role="alert" className="auth-error-text">
          {state.actionError}
        </span>
      )}
      <div className="auth-identity">
        <span className="auth-user">{label}</span>
        <span className={roleClass}>{state.profile.role}</span>
      </div>
      <button type="button" className="auth-btn-secondary" onClick={() => void signOut()}>
        Sign out
      </button>
    </div>
  )
}
