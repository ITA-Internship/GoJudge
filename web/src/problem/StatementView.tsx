import { memo } from 'react'
import Markdown, { type Components } from 'react-markdown'

export interface StatementViewProps {
  statement: string
}

function toSafeHttpUrl(url: string): string {
  const trimmed = url.trim()
  if (trimmed === '') {
    return ''
  }

  try {
    const parsed = new URL(trimmed)
    if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
      return trimmed
    }
  } catch {
    return ''
  }

  return ''
}

function transformStatementUrl(url: string, key: string): string {
  if (key === 'href') {
    return toSafeHttpUrl(url)
  }
  return ''
}

const STATEMENT_COMPONENTS: Components = {
  // Demote statement headings by one level so the problem title stays the sole h1 on the page.
  h1: ({ children }) => <h2>{children}</h2>,
  h2: ({ children }) => <h3>{children}</h3>,
  h3: ({ children }) => <h4>{children}</h4>,
  h4: ({ children }) => <h5>{children}</h5>,
  h5: ({ children }) => <h6>{children}</h6>,
  h6: ({ children }) => <h6>{children}</h6>,
  a: ({ href, children }) => {
    const safeHref = typeof href === 'string' ? toSafeHttpUrl(href) : ''
    if (safeHref === '') {
      return <span>{children}</span>
    }
    return (
      <a href={safeHref} rel="noopener noreferrer nofollow">
        {children}
      </a>
    )
  },
  img: ({ alt }) => <span className="statement-image-alt">{alt ?? ''}</span>,
}

/**
 * Renders untrusted problem statement Markdown as CommonMark without raw HTML
 * execution, image loading, or non-HTTP links.
 */
export const StatementView = memo(function StatementView({ statement }: StatementViewProps) {
  return (
    <div className="statement">
      <Markdown components={STATEMENT_COMPONENTS} urlTransform={transformStatementUrl}>
        {statement}
      </Markdown>
    </div>
  )
})
