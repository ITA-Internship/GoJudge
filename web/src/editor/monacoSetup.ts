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
    { token: 'comment', foreground: '5c6b85', fontStyle: 'italic' },
    { token: 'keyword', foreground: 'c792ea' },
    { token: 'type', foreground: '00e5ff' },
    { token: 'string', foreground: 'a5e075' },
    { token: 'number', foreground: 'ffb86c' },
  ],
  colors: {
    'editor.background': '#0d1424',
    'editor.foreground': '#e6edf7',
    'editor.lineHighlightBackground': '#132038',
    'editor.selectionBackground': '#00e5ff33',
    'editor.inactiveSelectionBackground': '#00e5ff1a',
    'editorCursor.foreground': '#00e5ff',
    'editorLineNumber.foreground': '#3b4a63',
    'editorLineNumber.activeForeground': '#00e5ff',
    'editorIndentGuide.background1': '#1a2740',
    'editorWidget.background': '#0d1424',
    'scrollbarSlider.background': '#00e5ff22',
    'scrollbarSlider.hoverBackground': '#00e5ff44',
  },
})

export { monaco }
