import { useCallback, useEffect, useRef, useState, type CSSProperties } from 'react'
import { AuthControls } from '../auth/AuthControls'
import { EditorPanel } from '../editor/EditorPanel'
import { utf8ByteLength } from '../editor/sourceRules'
import { getWorkspaceMetrics } from '../shared/workspaceLayout'
import {
  FAILING_PROBLEM_ID,
  FIXTURE_BLANK_POLICY,
  FIXTURE_MAX_SOURCE_BYTES,
  FIXTURE_PROBLEMS,
  FIXTURE_TIMEOUT_MS,
  fixtureLoadProblem,
} from './problems'

// Stub host page for the editor at /editor-preview, until F03-02 replaces it (issue #57).
// It shows fixture problems only. There is no Run or Submit (F05, F06).
const PROBLEM_IDS = [...Object.keys(FIXTURE_PROBLEMS), FAILING_PROBLEM_ID]

// What each fixture checks, shown in the side panel (SPEC-F04 acceptance criteria).
const FIXTURE_NOTES: Record<string, { check: string; expected: string }> = {
  'two-sum': { check: 'AC-02', expected: 'A normal starter template. It opens in the editor exactly as received.' },
  'reverse-string': {
    check: 'AC-18',
    expected: 'A second normal template. Switching problems never shows the previous template.',
  },
  'no-template': { check: 'AC-03', expected: 'The problem has no template. The editor opens empty with a notice.' },
  'blank-template': {
    check: 'AC-03',
    expected: 'The template holds only spaces and tabs, so it is unusable. The editor opens empty with a notice.',
  },
  'nul-template': {
    check: 'AC-03',
    expected: 'The template contains a NUL character (U+0000), so it is unusable. The editor opens empty with a notice.',
  },
  'oversized-template': {
    check: 'AC-03',
    expected: 'The template is larger than the size limit, so it is unusable. The editor opens empty with a notice.',
  },
  'html-template': {
    check: 'AC-19',
    expected: 'The template contains HTML and a script. They are shown as plain text and nothing runs.',
  },
  [FAILING_PROBLEM_ID]: {
    check: 'AC-04',
    expected: 'Loading always fails. The panel shows an error and a manual Retry; there is no automatic retry.',
  },
}

const formatBytes = (n: number) => n.toLocaleString('en-US')

// Minimum width of the side panel; the editor keeps EDITOR_MIN_WIDTH.
const SIDE_MIN_WIDTH = 260
const DEFAULT_SIDE_WIDTH = 380
const RESIZE_STEP = 24

function EditorPreviewPage() {
  const [problemId, setProblemId] = useState(PROBLEM_IDS[0])
  const [info, setInfo] = useState({ bytes: 0, blank: true })
  const note = FIXTURE_NOTES[problemId]
  const usedPercent = Math.min(100, (info.bytes / FIXTURE_MAX_SOURCE_BYTES) * 100)
  const workspace = useRef<HTMLElement>(null)
  const [sideWidth, setSideWidth] = useState(DEFAULT_SIDE_WIDTH)
  const [maxSideWidth, setMaxSideWidth] = useState(DEFAULT_SIDE_WIDTH)
  const [resizing, setResizing] = useState(false)

  const resizeTo = useCallback((width: number) => {
    const metrics = getWorkspaceMetrics(workspace.current, SIDE_MIN_WIDTH)
    if (!metrics) {
      return
    }
    setMaxSideWidth(metrics.maxWidth)
    setSideWidth(Math.round(Math.max(SIDE_MIN_WIDTH, Math.min(width, metrics.maxWidth))))
  }, [])

  useEffect(() => {
    const el = workspace.current
    if (!el) {
      return
    }

    const syncWidth = () => {
      const metrics = getWorkspaceMetrics(el, SIDE_MIN_WIDTH)
      if (!metrics) {
        return
      }
      setMaxSideWidth(metrics.maxWidth)
      setSideWidth((prev) => Math.max(SIDE_MIN_WIDTH, Math.min(prev, metrics.maxWidth)))
    }

    syncWidth()

    if (typeof ResizeObserver === 'undefined') {
      return
    }
    const observer = new ResizeObserver(syncWidth)
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  return (
    <div className={resizing ? 'app app-resizing' : 'app'}>
      <header className="topbar">
        <div className="brand">
          <span className="brand-mark" aria-hidden="true">
            {'</>'}
          </span>
          <span className="brand-name">GoJudge</span>
          <span className="brand-tag">Editor preview</span>
        </div>
        <div className="topbar-actions">
          <label className="field">
            <span>Problem</span>
            <select
              value={problemId}
              onChange={(e) => {
                setProblemId(e.target.value)
                // the new problem reports its own content once its editor opens
                setInfo({ bytes: 0, blank: true })
              }}
            >
              {PROBLEM_IDS.map((id) => (
                <option key={id} value={id}>
                  {id}
                </option>
              ))}
            </select>
          </label>
          <AuthControls />
        </div>
      </header>

      <main ref={workspace} className="workspace" style={{ '--side-width': `${sideWidth}px` } as CSSProperties}>
        <aside className="card problem-card" aria-label="Fixture details">
          <div className="card-tabs">
            <span className="tab tab-active">Description</span>
          </div>
          <div className="problem-body">
            <h1 className="problem-title">{problemId}</h1>
            <div className="tags">
              <span className="tag">Fixture</span>
              {note && <span className="tag tag-accent">{note.check}</span>}
            </div>
            {note && <p className="problem-text">{note.expected}</p>}
            <dl className="facts">
              <div>
                <dt>Max source size</dt>
                <dd>{formatBytes(FIXTURE_MAX_SOURCE_BYTES)} bytes</dd>
              </div>
              <div>
                <dt>Load timeout</dt>
                <dd>{FIXTURE_TIMEOUT_MS / 1000} s</dd>
              </div>
              <div>
                <dt>Blank means</dt>
                <dd>empty or whitespace only</dd>
              </div>
            </dl>
          </div>
        </aside>

        <div
          className="splitter"
          role="separator"
          aria-orientation="vertical"
          aria-label="Resize panels"
          aria-valuemin={SIDE_MIN_WIDTH}
          aria-valuemax={Math.max(maxSideWidth, sideWidth)}
          aria-valuenow={sideWidth}
          tabIndex={0}
          onPointerDown={(e) => {
            e.currentTarget.setPointerCapture(e.pointerId)
            setResizing(true)
          }}
          onPointerMove={(e) => {
            if (e.currentTarget.hasPointerCapture(e.pointerId)) {
              const el = workspace.current
              const metrics = getWorkspaceMetrics(el, SIDE_MIN_WIDTH)
              if (el && metrics) {
                resizeTo(e.clientX - el.getBoundingClientRect().left - metrics.padLeft)
              }
            }
          }}
          onPointerUp={() => setResizing(false)}
          onPointerCancel={() => setResizing(false)}
          onKeyDown={(e) => {
            if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
              e.preventDefault()
              resizeTo(sideWidth + (e.key === 'ArrowLeft' ? -RESIZE_STEP : RESIZE_STEP))
            }
          }}
        />

        <section className="card editor-card">
          <div className="card-tabs">
            <span className="tab tab-active">solution.go</span>
            <span className="lang-badge">Go</span>
          </div>
          <div className="editor-body">
            <EditorPanel
              key={problemId}
              problemId={problemId}
              loadProblem={fixtureLoadProblem}
              timeoutMs={FIXTURE_TIMEOUT_MS}
              maxSourceBytes={FIXTURE_MAX_SOURCE_BYTES}
              blankPolicy={FIXTURE_BLANK_POLICY}
              onContentChange={(text, blank) => setInfo({ bytes: utf8ByteLength(text), blank })}
            />
          </div>
          <p className="status-bar" aria-live="polite">
            <span className="size">
              Size: {formatBytes(info.bytes)} / {formatBytes(FIXTURE_MAX_SOURCE_BYTES)} bytes
              <span className="meter" aria-hidden="true">
                <span style={{ width: `${usedPercent}%` }} />
              </span>
            </span>
            <span className={info.blank ? 'pill pill-muted' : 'pill pill-ok'}>Blank: {info.blank ? 'yes' : 'no'}</span>
          </p>
        </section>
      </main>
    </div>
  )
}

export default EditorPreviewPage
