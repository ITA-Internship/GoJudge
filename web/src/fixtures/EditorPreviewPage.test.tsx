import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AuthContext } from '../auth/AuthContext'
import type { AuthContextValue } from '../auth/types'
import type { GoEditorProps } from '../editor/GoEditor'
import { EDITOR_MIN_WIDTH, SPLITTER_WIDTH } from '../shared/workspaceLayout'
import EditorPreviewPage from './EditorPreviewPage'

vi.mock('../editor/GoEditor', () => ({
  GoEditor: ({ problemId, initialValue }: GoEditorProps) => (
    <textarea aria-label={`editor ${problemId}`} defaultValue={initialValue} />
  ),
}))

const SIGNED_OUT_AUTH: AuthContextValue = {
  state: { status: 'signed-out', authError: null },
  signIn: async () => {},
  signUp: async () => {},
  signOut: async () => {},
  retryProfile: () => {},
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('EditorPreviewPage resize', () => {
  it('clamps max side width to 516px at 900px workspace with 8px padding and steps down immediately on ArrowLeft', async () => {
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

    const { unmount } = render(
      <AuthContext.Provider value={SIGNED_OUT_AUTH}>
        <EditorPreviewPage />
      </AuthContext.Provider>,
    )

    await screen.findByLabelText('editor two-sum')

    const workspace = screen.getByRole('main')
    workspace.style.paddingLeft = '8px'
    workspace.style.paddingRight = '8px'
    let currentWidth = 900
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
    expect(Number(splitter.getAttribute('aria-valuemin'))).toBe(260)
    // 900 - 16px horizontal padding - 8px splitter - 360px editor min = 516px
    expect(Number(splitter.getAttribute('aria-valuemax'))).toBe(516)

    splitter.focus()
    for (let i = 0; i < 10; i += 1) {
      await userEvent.keyboard('{ArrowRight}')
    }

    const maxSideWidth = Number(splitter.getAttribute('aria-valuenow'))
    expect(maxSideWidth).toBe(516)
    expect(currentWidth - 16 - SPLITTER_WIDTH - maxSideWidth).toBeGreaterThanOrEqual(EDITOR_MIN_WIDTH)

    await userEvent.keyboard('{ArrowLeft}')
    expect(Number(splitter.getAttribute('aria-valuenow'))).toBe(492)

    // Expand on a wider viewport and verify shrinking back to 900px clamps sideWidth to 516px.
    currentWidth = 1200
    triggerResize()
    expect(Number(splitter.getAttribute('aria-valuemax'))).toBe(816)

    for (let i = 0; i < 10; i += 1) {
      await userEvent.keyboard('{ArrowRight}')
    }
    expect(Number(splitter.getAttribute('aria-valuenow'))).toBeGreaterThan(600)

    currentWidth = 900
    triggerResize()
    expect(Number(splitter.getAttribute('aria-valuemax'))).toBe(516)
    expect(Number(splitter.getAttribute('aria-valuenow'))).toBe(516)

    // Pointer drag subtracts workspace left offset and left padding.
    workspace.getBoundingClientRect = () =>
      ({ left: 10, right: 910, top: 0, bottom: 800, width: 900, height: 800, x: 10, y: 0, toJSON: () => ({}) }) as DOMRect
    let captured = false
    splitter.setPointerCapture = () => {
      captured = true
    }
    splitter.hasPointerCapture = () => captured

    fireEvent.pointerDown(splitter, { pointerId: 1 })
    fireEvent.pointerMove(splitter, { pointerId: 1, clientX: 418 })
    expect(Number(splitter.getAttribute('aria-valuenow'))).toBe(400)
    fireEvent.pointerUp(splitter, { pointerId: 1 })

    unmount()
    expect(disconnectSpy).toHaveBeenCalledTimes(1)
  })
})
