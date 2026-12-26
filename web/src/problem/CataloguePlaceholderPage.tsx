import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'

/**
 * Minimal landing slot for the problem catalogue until the catalogue UI replaces it.
 */
export function CataloguePlaceholderPage() {
  const navigate = useNavigate()
  const [problemId, setProblemId] = useState('')

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const trimmed = problemId.trim()
    if (trimmed === '') {
      return
    }
    void navigate(`/problems/${encodeURIComponent(trimmed)}`)
  }

  return (
    <main className="page-state" aria-label="Problem catalogue">
      <section className="card page-state-card">
        <h1 className="page-state-title">Problems</h1>
        <p className="page-state-text">
          The problem catalogue list is not connected yet. Enter a published problem ID to open its details directly.
        </p>
        <form className="catalogue-open-form" onSubmit={handleSubmit}>
          <label className="sr-only" htmlFor="problem-id-input">
            Problem ID
          </label>
          <input
            id="problem-id-input"
            className="text-input"
            type="text"
            value={problemId}
            onChange={(e) => setProblemId(e.target.value)}
            placeholder="Enter problem UUID"
            autoComplete="off"
          />
          <button type="submit" className="auth-btn-primary" disabled={problemId.trim() === ''}>
            Open
          </button>
        </form>
      </section>
    </main>
  )
}
