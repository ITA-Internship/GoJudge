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
}
