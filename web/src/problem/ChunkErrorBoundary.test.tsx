import { useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ChunkErrorBoundary } from './ChunkErrorBoundary'

function ThrowingChild({ shouldThrow }: { shouldThrow: boolean }) {
  if (shouldThrow) {
    throw new Error('Chunk load failed')
  }
  return <p>Loaded content</p>
}

function RetryHarness({ onRetry }: { onRetry: () => void }) {
  const [broken, setBroken] = useState(true)
  return (
    <ChunkErrorBoundary
      variant="page"
      title="Could not load page"
      message="Page chunk failed."
      onRetry={() => {
        onRetry()
        setBroken(false)
      }}
    >
      <ThrowingChild shouldThrow={broken} />
    </ChunkErrorBoundary>
  )
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ChunkErrorBoundary', () => {
  it('renders children when no error occurs', () => {
    render(
      <ChunkErrorBoundary variant="panel" title="Error" message="Failed to load.">
        <ThrowingChild shouldThrow={false} />
      </ChunkErrorBoundary>,
    )

    expect(screen.getByText('Loaded content')).toBeInTheDocument()
  })

  it('shows a page alert and recovers when Try again is pressed', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const onRetry = vi.fn()

    render(<RetryHarness onRetry={onRetry} />)

    expect(screen.getByRole('alert')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Could not load page' })).toBeInTheDocument()
    expect(screen.getByText('Page chunk failed.')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(onRetry).toHaveBeenCalledTimes(1)
    expect(screen.getByText('Loaded content')).toBeInTheDocument()
  })

  it('shows a panel alert and resets automatically when resetKey changes', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})

    const { rerender } = render(
      <ChunkErrorBoundary variant="panel" resetKey="a" title="Could not load editor" message="Editor chunk failed.">
        <ThrowingChild shouldThrow={true} />
      </ChunkErrorBoundary>,
    )

    expect(screen.getByRole('alert')).toHaveTextContent('Editor chunk failed.')

    rerender(
      <ChunkErrorBoundary variant="panel" resetKey="b" title="Could not load editor" message="Editor chunk failed.">
        <ThrowingChild shouldThrow={false} />
      </ChunkErrorBoundary>,
    )

    expect(screen.getByText('Loaded content')).toBeInTheDocument()
  })
})
