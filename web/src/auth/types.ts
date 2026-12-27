import type { ApiClientErrorCode, UserProfile } from '../api/types'

export type AuthErrorReason = ApiClientErrorCode | 'token_error'

export type AuthSessionState =
  | { status: 'unconfigured' }
  | { status: 'loading' }
  | { status: 'signed-out'; authError: string | null }
  | { status: 'authenticated'; profile: UserProfile; actionError: string | null }
  | { status: 'error'; reason: AuthErrorReason; message: string; actionError: string | null }

export interface AuthContextValue {
  state: AuthSessionState
  signIn: () => Promise<void>
  signUp: () => Promise<void>
  signOut: () => Promise<void>
  retryProfile: () => void
}

export function formatProfileName(profile: UserProfile): string {
  const displayName = profile.display_name?.trim()
  if (displayName) {
    return displayName
  }
  const email = profile.email?.trim()
  if (email) {
    return email
  }
  return 'Account'
}
