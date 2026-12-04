// Monaco is bundled from npm, not loaded from a CDN (SPEC-F04 FR-03)
// Only the core editor, its editing features and the Go syntax definition are
// registered: no other languages and no language server (FR-01, FR-03)

import * as monaco from 'monaco-editor/editor'
import 'monaco-editor/features/register.all'
import 'monaco-editor/languages/definitions/go/register'
import EditorWorker from 'monaco-editor/editor/editor.worker?worker'
import { loader } from '@monaco-editor/react'

self.MonacoEnvironment = {
  getWorker: () => new EditorWorker(),
}

// @monaco-editor/react loads Monaco from a CDN unless it is given an instance
loader.config({ monaco })

// Dark theme that matches the page palette in index.css
export const EDITOR_THEME = 'gojudge-dark'

monaco.editor.defineTheme(EDITOR_THEME, {
  base: 'vs-dark',
  inherit: true,
  rules: [
    { token: 'comment', foreground: '6a7380', fontStyle: 'italic' },
    { token: 'keyword', foreground: 'c678dd' },
    { token: 'type', foreground: '4fc1e9' },
    { token: 'string', foreground: '98c379' },
    { token: 'number', foreground: 'd19a66' },
  ],
  colors: {
    'editor.background': '#16191f',
    'editor.foreground': '#e6e8eb',
    'editor.lineHighlightBackground': '#1c2027',
    'editor.lineHighlightBorder': '#00000000',
    'editor.selectionBackground': '#00add840',
    'editor.inactiveSelectionBackground': '#00add820',
    'editorCursor.foreground': '#00add8',
    'editorLineNumber.foreground': '#4a505b',
    'editorLineNumber.activeForeground': '#c9cdd3',
    'editorIndentGuide.background1': '#272c35',
    'editorWidget.background': '#1c2027',
    'scrollbarSlider.background': '#ffffff14',
    'scrollbarSlider.hoverBackground': '#ffffff24',
    'scrollbarSlider.activeBackground': '#ffffff30',
  },
})

export { monaco }
