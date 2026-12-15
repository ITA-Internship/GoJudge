import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import App from './App'
import { AuthContext } from './auth/AuthContext'
import type { AuthContextValue } from './auth/types'
import type { GoEditorProps } from './editor/GoEditor'

vi.mock('./editor/GoEditor', () => ({
  GoEditor: ({ problemId, initialValue }: GoEditorProps) => (
    <textarea aria-label={`editor ${problemId}`} defaultValue={initialValue} />
  ),
}))

describe('App', () => {
  it('renders auth controls in the top bar alongside the editor workspace', async () => {
    const value: AuthContextValue = {
      state: { status: 'signed-out', authError: null },
      signIn: async () => {},
      signUp: async () => {},
      signOut: async () => {},
      retryProfile: () => {},
    }

    render(
      <AuthContext.Provider value={value}>
        <App />
      </AuthContext.Provider>,
    )

    expect(screen.getByRole('group', { name: 'Account' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument()
    expect(await screen.findByLabelText('editor two-sum')).toBeInTheDocument()
  })
})
