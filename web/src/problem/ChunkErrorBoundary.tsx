import { Component, type ReactNode } from 'react'

export interface ChunkErrorBoundaryProps {
  title: string
  message: string
  variant: 'page' | 'panel'
  resetKey?: string
  onRetry?: () => void
  children: ReactNode
}

interface ChunkErrorBoundaryState {
  hasError: boolean
  prevResetKey: string | undefined
}

/**
 * Catches failures while loading lazy-split UI chunks and offers a manual retry.
 */
export class ChunkErrorBoundary extends Component<ChunkErrorBoundaryProps, ChunkErrorBoundaryState> {
  state: ChunkErrorBoundaryState = { hasError: false, prevResetKey: this.props.resetKey }

  static getDerivedStateFromError(): Partial<ChunkErrorBoundaryState> {
    return { hasError: true }
  }

  static getDerivedStateFromProps(
    props: ChunkErrorBoundaryProps,
    state: ChunkErrorBoundaryState,
  ): ChunkErrorBoundaryState | null {
    if (props.resetKey !== state.prevResetKey) {
      return { hasError: false, prevResetKey: props.resetKey }
    }
    return null
  }

  private readonly handleRetry = () => {
    if (this.props.onRetry) {
      this.props.onRetry()
      this.setState({ hasError: false })
      return
    }
    window.location.reload()
  }

  render() {
    if (!this.state.hasError) {
      return this.props.children
    }

    if (this.props.variant === 'page') {
      return (
        <main className="page-state" aria-label={this.props.title}>
          <section className="card page-state-card" role="alert">
            <h1 className="page-state-title">{this.props.title}</h1>
            <p className="page-state-text">{this.props.message}</p>
            <div className="page-state-actions">
              <button type="button" className="auth-btn-primary" onClick={this.handleRetry}>
                Try again
              </button>
            </div>
          </section>
        </main>
      )
    }

    return (
      <div role="alert" className="panel-state panel-error">
        <p>{this.props.message}</p>
        <button type="button" onClick={this.handleRetry}>
          Try again
        </button>
      </div>
    )
  }
}
