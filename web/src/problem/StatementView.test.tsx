import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BINARY_SEARCH_PROBLEM } from '../fixtures/problemDetails'
import { StatementView } from './StatementView'

describe('StatementView', () => {
  it('renders headings, lists, inline code, and code blocks from a problem statement', () => {
    const { container } = render(<StatementView statement={BINARY_SEARCH_PROBLEM.statement} />)

    expect(screen.getByRole('heading', { name: 'Binary Search' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Rules' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Constraints' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Example' })).toBeInTheDocument()
    expect(container.querySelector('pre code')).toHaveTextContent(
      'func BinarySearch(nums []int, target int) int',
    )
    expect(container.querySelectorAll('li').length).toBeGreaterThanOrEqual(5)
  })

  it('safely renders untrusted HTML, links, and images without executing scripts or loading media', () => {
    const payload = [
      '# Safe Rendering',
      '',
      '```go',
      'func Solve() int { return 42 }',
      '```',
      '',
      '<img src=x onerror=alert(1)>',
      '',
      '<script>window.__xss = 1</script>',
      '',
      '[a](javascript:alert(1)) [b](https://go.dev) [c](http://example.com/docs) [d](mailto:test@example.com) [e](/relative)',
      '',
      '![diagram description](https://example.com/d.png)',
    ].join('\n')

    const { container } = render(<StatementView statement={payload} />)

    expect(screen.getByRole('heading', { name: 'Safe Rendering' })).toBeInTheDocument()
    expect(container.querySelector('pre code')).toHaveTextContent('func Solve() int { return 42 }')

    // Raw HTML must appear as plain text and never create live DOM elements.
    expect(container.textContent).toContain('<img src=x onerror=alert(1)>')
    expect(container.textContent).toContain('<script>window.__xss = 1</script>')
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('script')).toBeNull()
    expect((window as unknown as Record<string, unknown>).__xss).toBeUndefined()

    // Only http and https links become anchors with hardened rel attributes.
    const links = screen.getAllByRole('link')
    expect(links).toHaveLength(2)

    const httpsLink = screen.getByRole('link', { name: 'b' })
    expect(httpsLink).toHaveAttribute('href', 'https://go.dev')
    expect(httpsLink).toHaveAttribute('rel', 'noopener noreferrer nofollow')

    const httpLink = screen.getByRole('link', { name: 'c' })
    expect(httpLink).toHaveAttribute('href', 'http://example.com/docs')
    expect(httpLink).toHaveAttribute('rel', 'noopener noreferrer nofollow')

    expect(screen.queryByRole('link', { name: 'a' })).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'd' })).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'e' })).not.toBeInTheDocument()
    expect(container.textContent).toContain('a')
    expect(container.textContent).toContain('d')
    expect(container.textContent).toContain('e')

    // Images are never loaded; alt text is displayed instead.
    expect(screen.getByText('diagram description')).toBeInTheDocument()
  })

  it('handles images with empty alt text without rendering an img tag', () => {
    const { container } = render(<StatementView statement="![](https://example.com/pixel.png)" />)
    expect(container.querySelector('img')).toBeNull()
  })

  it('demotes statement heading levels so the statement never renders an h1', () => {
    const headings = ['# H1', '## H2', '### H3', '#### H4', '##### H5', '###### H6'].join('\n\n')
    const { container } = render(<StatementView statement={headings} />)

    expect(container.querySelector('h1')).toBeNull()
    expect(screen.getByRole('heading', { level: 2, name: 'H1' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 3, name: 'H2' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 4, name: 'H3' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 5, name: 'H4' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 6, name: 'H5' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 6, name: 'H6' })).toBeInTheDocument()
  })
})
