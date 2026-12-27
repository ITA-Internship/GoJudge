import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { AuthContext } from './AuthContext'
import { AuthControls } from './AuthControls'
import type { AuthContextValue, AuthSessionState } from './types'

function createValue(state: AuthSessionState): AuthContextValue {
  return {
    state,
    signIn: vi.fn<AuthContextValue['signIn']>().mockResolvedValue(undefined),
    signUp: vi.fn<AuthContextValue['signUp']>().mockResolvedValue(undefined),
    signOut: vi.fn<AuthContextValue['signOut']>().mockResolvedValue(undefined),
    retryProfile: vi.fn<AuthContextValue['retryProfile']>(),
  }
}

function renderControls(state: AuthSessionState) {
  const value = createValue(state)
  const view = render(
    <AuthContext.Provider value={value}>
      <AuthControls />
    </AuthContext.Provider>,
  )
  return {
    ...value,
    rerenderState(next: AuthSessionState) {
      view.rerender(
        <AuthContext.Provider value={createValue(next)}>
          <AuthControls />
        </AuthContext.Provider>,
      )
    },
  }
}

describe('AuthControls', () => {
  it('exposes an accessible Account group across loading and unconfigured states', () => {
    const { rerenderState } = renderControls({ status: 'loading' })
    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Loading account…')

    rerenderState({ status: 'unconfigured' })
    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Auth not configured')
  })

  it('falls back from display_name to email and then to Account placeholder', () => {
    const { rerenderState } = renderControls({
      status: 'authenticated',
      profile: { id: 'u-1', email: 'only-email@example.com', display_name: null, role: 'administrator' },
      actionError: null,
    })

    expect(screen.getByText('only-email@example.com')).toBeInTheDocument()
    expect(screen.getByText('administrator')).toBeInTheDocument()

    rerenderState({
      status: 'authenticated',
      profile: { id: 'u-2', email: null, display_name: null, role: 'learner' },
      actionError: null,
    })

    expect(screen.getByText('Account')).toBeInTheDocument()
    expect(screen.getByText('learner')).toBeInTheDocument()
  })

  it('triggers Retry and Sign out actions from transient error state', async () => {
    const ctx = renderControls({
      status: 'error',
      reason: 'network_error',
      message: 'Could not reach the GoJudge API.',
      actionError: null,
    })

    expect(screen.getByRole('alert')).toHaveTextContent('Could not reach the GoJudge API.')

    await userEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(ctx.retryProfile).toHaveBeenCalledTimes(1)

    await userEvent.click(screen.getByRole('button', { name: 'Sign out' }))
    expect(ctx.signOut).toHaveBeenCalledTimes(1)
  })
})
