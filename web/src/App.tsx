import { useState } from 'react'
import { EditorPanel } from './editor/EditorPanel'
import { utf8ByteLength } from './editor/sourceRules'
import {
  FAILING_PROBLEM_ID,
  FIXTURE_BLANK_POLICY,
  FIXTURE_MAX_SOURCE_BYTES,
  FIXTURE_PROBLEMS,
  FIXTURE_TIMEOUT_MS,
  fixtureLoadProblem,
} from './fixtures/problems'

// Stub host page for the editor (F03-02 is a soft dependency, issue #57).
// It shows fixture problems only. There is no Run or Submit (F05, F06).
const PROBLEM_IDS = [...Object.keys(FIXTURE_PROBLEMS), FAILING_PROBLEM_ID]

function App() {
  const [problemId, setProblemId] = useState(PROBLEM_IDS[0])
  const [info, setInfo] = useState({ bytes: 0, blank: true })

  return (
    <main className="page">
      <header className="page-header">
        <h1 className="page-title">
          GoJudge<small>editor fixture page</small>
        </h1>
        <label className="field">
          Problem
            <select value={problemId} onChange={(e) => setProblemId(e.target.value)}>
            {PROBLEM_IDS.map((id) => (
              <option key={id} value={id}>
                {id}
              </option>
            ))}
          </select>
        </label>
      </header>
      <EditorPanel
        key={problemId}
        problemId={problemId}
        loadProblem={fixtureLoadProblem}
        timeoutMs={FIXTURE_TIMEOUT_MS}
        maxSourceBytes={FIXTURE_MAX_SOURCE_BYTES}
        blankPolicy={FIXTURE_BLANK_POLICY}
        onContentChange={(text, blank) => setInfo({ bytes: utf8ByteLength(text), blank })}
      />
      <p className="status-bar" aria-live="polite">
        <span>
          Size: {info.bytes} / {FIXTURE_MAX_SOURCE_BYTES} bytes
        </span>
        <span>Blank: {info.blank ? 'yes' : 'no'}</span>
      </p>
    </main>
  )
}

export default App
