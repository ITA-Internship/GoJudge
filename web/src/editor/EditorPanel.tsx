import { useEffect, useState } from 'react'
import { GoEditor } from './GoEditor'
import { classifyTemplate } from './template'
import type { BlankPolicy } from './sourceRules'
import { loadProblemOnce, type LoadProblem } from '../problem/problemData'

// SPEC-F04 §7.4 states, without the preservation states of F04-02 (DEC-13):
// INITIALISING / RETRY_IN_PROGRESS -> TEMPLATE_LOADED | NO_TEMPLATE_WARNING | ERROR_STATE.

type LoadedState =
  | { kind: 'ready'; initialValue: string; noTemplate: boolean }
  | { kind: 'error' }

export interface EditorPanelProps {
  problemId: string
  /**
   * Must be a stable reference (a module-level function or useCallback). A new
   * function on every render restarts the load effect and reloads forever.
   */
  loadProblem: LoadProblem
  /** SPEC-F04 OQ-13 */
  timeoutMs: number
  /** SPEC-F04 OQ-09 */
  maxSourceBytes: number
  /** SPEC-F04 OQ-11 */
  blankPolicy: BlankPolicy
  onContentChange?: (text: string, blank: boolean) => void
}

export function EditorPanel(props: EditorPanelProps) {
  const { problemId, loadProblem, timeoutMs, maxSourceBytes, blankPolicy, onContentChange } = props
  const [attempt, setAttempt] = useState(0)
  // The result is stored with the request it belongs to. A result for another
  // problem or an earlier attempt is never shown, so switching problems cannot
  // show the previous problem's template (AC-18).
  const [loaded, setLoaded] = useState<{ key: string; state: LoadedState } | null>(null)
  const requestKey = `${problemId}#${attempt}`

  useEffect(() => {
    let active = true
    loadProblemOnce(loadProblem, problemId, timeoutMs).then((result) => {
      if (!active) {
        return
      }
      if (!result.ok) {
        // FR-13: error state with manual retry; no automatic retry.
        setLoaded({ key: requestKey, state: { kind: 'error' } })
        return
      }
      const template = classifyTemplate(result.problem.starterTemplate, maxSourceBytes)
      setLoaded({
        key: requestKey,
        state: template.usable
          ? { kind: 'ready', initialValue: template.text, noTemplate: false }
          : { kind: 'ready', initialValue: '', noTemplate: true },
      })
    })
      .catch(() => {
        // loadProblemOnce reports failures as a result and does not reject.
        // This only catches an unexpected error in the code above, and shows
        // the same error state with manual retry (FR-13).
        if (active) {
          setLoaded({ key: requestKey, state: { kind: 'error' } })
        }
      })
    return () => {
      active = false
    }
  }, [requestKey, problemId, loadProblem, timeoutMs, maxSourceBytes])

  const state = loaded?.key === requestKey ? loaded.state : null

  if (state === null) {
    return (
      <p role="status" className="panel-state panel-loading">
        {attempt > 0 ? 'Retrying…' : 'Loading the problem…'}
      </p>
    )
  }

  if (state.kind === 'error') {
    return (
      <div role="alert" className="panel-state panel-error">
        <p>The problem could not be loaded.</p>
        <button type="button" onClick={() => setAttempt((n) => n + 1)}>
          Retry
        </button>
      </div>
    )
  }

  return (
    <section aria-label="Code editor" className="editor-panel">
      {state.noTemplate && (
        <p role="status" className="editor-notice">
          No usable starter template is available for this problem. You can start writing your solution in the empty
          editor.
        </p>
      )}
      <GoEditor
        key={requestKey}
        problemId={problemId}
        initialValue={state.initialValue}
        maxSourceBytes={maxSourceBytes}
        blankPolicy={blankPolicy}
        onContentChange={onContentChange}
      />
    </section>
  )
}