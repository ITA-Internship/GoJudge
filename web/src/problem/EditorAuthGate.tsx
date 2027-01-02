import type { AuthSessionState } from '../auth/types'

export interface EditorAuthGateProps {
  authState: Exclude<AuthSessionState, { status: 'authenticated' }>
  onSignIn: () => Promise<void>
  onRetryProfile: () => void
}

export function EditorAuthGate({ authState, onSignIn, onRetryProfile }: EditorAuthGateProps) {
  if (authState.status === 'loading') {
    return (
      <p role="status" className="panel-state panel-loading">
        Checking sign-in status…
      </p>
    )
  }

  if (authState.status === 'signed-out') {
    return (
      <div className="panel-state editor-gate">
        <p className="editor-gate-title">Sign in to solve this problem</p>
        <p className="editor-gate-hint">Sign in to open the Go editor and write your solution.</p>
        <button type="button" className="auth-btn-primary" onClick={() => void onSignIn()}>
          Sign in
        </button>
      </div>
    )
  }

  if (authState.status === 'error') {
    const needsSignIn = authState.reason === 'unauthorized' || authState.reason === 'token_error'
    return (
      <div role="alert" className="panel-state editor-gate">
        <p className="editor-gate-title">Sign in to solve this problem</p>
        <p className="editor-gate-hint">{authState.message}</p>
        {needsSignIn ? (
          <button type="button" className="auth-btn-primary" onClick={() => void onSignIn()}>
            Sign in
          </button>
        ) : (
          <button type="button" className="auth-btn-secondary" onClick={onRetryProfile}>
            Try again
          </button>
        )}
      </div>
    )
  }

  return (
    <div className="panel-state editor-gate">
      <p className="editor-gate-title">Sign in to solve this problem</p>
      <p className="editor-gate-hint">Authentication is not configured in this environment.</p>
    </div>
  )
}
