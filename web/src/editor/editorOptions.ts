import type { editor } from 'monaco-editor/editor'

// The editor holds plain text only (SPEC-F04 FR-03, FR-05, FR-06): no completion,
// no formatting, no paste or drop providers. Go is the only language, so there
// is no language selector (FR-01).
export const editorOptions: editor.IStandaloneEditorConstructionOptions = {
  // completion and hints
  quickSuggestions: false,
  suggestOnTriggerCharacters: false,
  wordBasedSuggestions: 'off',
  snippetSuggestions: 'none',
  tabCompletion: 'off',
  acceptSuggestionOnEnter: 'off',
  parameterHints: { enabled: false },
  inlineSuggest: { enabled: false },

  // paste and drop insert plain text only; files are not dropped in (FR-05)
  dropIntoEditor: { enabled: false },
  pasteAs: { enabled: false },
  formatOnPaste: false,
  formatOnType: false,

  // solutions are short, the code overview on the right only takes space
  minimap: { enabled: false },

  // layout: the editor fills its panel and resizes with it
  automaticLayout: true,
  scrollBeyondLastLine: false,
  fontFamily: "'JetBrains Mono', 'SF Mono', 'Cascadia Code', ui-monospace, Menlo, Consolas, monospace",
  fontSize: 14,
  lineHeight: 22,
  padding: { top: 12, bottom: 12 },
}
