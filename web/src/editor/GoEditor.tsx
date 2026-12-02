import { isBlank, type BlankPolicy } from './sourceRules'

// Interface between EditorPanel and the Monaco editor component.
// The component below is a temporary plain-text placeholder: it keeps the panel
// usable until the Monaco-based implementation (Go highlighting and the input
// guards of SPEC-F04 FR-05, FR-07, FR-08) replaces it in this file.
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

export function GoEditor({ problemId, initialValue, blankPolicy, onContentChange }: GoEditorProps) {
  return (
    <textarea
      aria-label={`Go source for ${problemId}`}
      defaultValue={initialValue}
      spellCheck={false}
      rows={20}
      cols={80}
      onChange={(e) => onContentChange?.(e.target.value, isBlank(e.target.value, blankPolicy))}
    />
  )
}
