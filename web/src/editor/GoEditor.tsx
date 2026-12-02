import { useEffect, useRef, useState } from 'react'
import Editor from '@monaco-editor/react'
import { EDITOR_THEME } from './monacoSetup'
import { editorOptions } from './editorOptions'
import { attachSourceGuards } from './sourceGuards'
import { isBlank, rejectMessage, type BlankPolicy } from './sourceRules'

// Interface between EditorPanel and the Monaco editor component.
// Keep the props unchanged.

export interface GoEditorProps {
  /** Used to give each problem its own editor model. */
  problemId: string
  /** Initial content: the usable starter template, or '' (SPEC-F04 FR-10, FR-12). */
  initialValue: string
  /** SPEC-F04 OQ-09: passed in, not decided here. */
  maxSourceBytes: number
  /** SPEC-F04 OQ-11: passed in, not decided here. */
  blankPolicy: BlankPolicy
  /** Current content and blank flag for F05 and F06 (SPEC-F04 FR-04). */
  onContentChange?: (text: string, blank: boolean) => void
}

// Monaco editor for Go (SPEC-F04 FR-01). Input that breaks FR-05, FR-07 or FR-08
// is rejected by the guards and the reason is shown in an alert.
export function GoEditor({ problemId, initialValue, maxSourceBytes, blankPolicy, onContentChange }: GoEditorProps) {
  const [message, setMessage] = useState('')
  const detachGuards = useRef<(() => void) | null>(null)

  useEffect(() => () => detachGuards.current?.(), [])

  return (
    <div className="go-editor">
      <div className="editor-frame">
        <Editor
          height="400px"
          language="go"
          theme={EDITOR_THEME}
          path={problemId}
          defaultValue={initialValue}
          options={{ ...editorOptions, ariaLabel: `Go source for ${problemId}` }}
          onMount={(editor) => {
            detachGuards.current = attachSourceGuards(editor, maxSourceBytes, (reason) =>
              setMessage(rejectMessage(reason, maxSourceBytes)),
            )
            // Report the opening content too, not only later edits (FR-04).
            const text = editor.getValue()
            onContentChange?.(text, isBlank(text, blankPolicy))
          }}
          onChange={(value = '') => onContentChange?.(value, isBlank(value, blankPolicy))}
        />
      </div>
      {message && (
        <p role="alert" className="editor-alert">
          {message}
        </p>
      )}
    </div>
  )
}
