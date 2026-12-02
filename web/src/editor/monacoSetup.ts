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

export { monaco }
