export type UserRole = 'learner' | 'administrator'

export interface UserProfile {
  id: string
  email: string | null
  display_name: string | null
  role: UserRole
}

export type ApiClientErrorCode =
  | 'unauthorized'
  | 'service_unavailable'
  | 'network_error'
  | 'timeout'
  | 'invalid_response'
  | 'unexpected_error'
