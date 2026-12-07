import { checkContent, checkInsertion, type CheckResult, type RejectReason } from './sourceRules'

// Guards for editor input (SPEC-F04 FR-05, FR-07, FR-08).
// Paste, typing and drop are checked before Monaco applies them, through DOM
// events in the capture phase, so a rejected edit never reaches the content.
// Edits that cannot be checked in advance (auto-closing brackets, IME, Enter
// with indentation, browsers where beforeinput does not fire) are checked after
// they are applied and undone if they break a rule.

/** The parts of a Monaco model the guards use. */
export interface GuardedModel {
  getValue(): string
  getValueInRange(range: GuardedRange): string
  getEOL(): string
  undo(): void | Promise<void>
  pushStackElement(): void
}

export type GuardedRange = {
  startLineNumber: number
  startColumn: number
  endLineNumber: number
  endColumn: number
}

/** The parts of a Monaco editor the guards use. */
export interface GuardedEditor {
  getDomNode(): EventTarget | null
  getModel(): GuardedModel | null
  getSelections(): GuardedRange[] | null
  onDidChangeModelContent(listener: (e: { isFlush: boolean; isUndoing: boolean }) => void): {
    dispose(): void
  }
}

export type RejectListener = (reason: RejectReason) => void

/**
 * Checks an edit at every current selection. A string is inserted at every
 * cursor, as typing does; an array gives the text for each cursor, as a
 * distributed paste does (see pastedParts).
 */
export function checkAtSelections(
  editor: GuardedEditor,
  inserted: string | readonly string[],
  maxSourceBytes: number,
): CheckResult {
  const model = editor.getModel()
  if (!model) {
    return { ok: true }
  }
  const selections = editor.getSelections() ?? []
  const replaced = selections.map((s) => model.getValueInRange(s)).join('')
  const parts = typeof inserted === 'string' ? Array(Math.max(selections.length, 1)).fill(inserted) : inserted
  return checkInsertion(model.getValue(), replaced, parts.join(''), maxSourceBytes)
}

/** The part of Monaco's clipboard metadata ('vscode-editor-data') that changes a paste. */
export interface PasteMetadata {
  multicursorText?: string[] | null
  isFromEmptySelection?: boolean
}

/** Reads Monaco's clipboard metadata. Anything unexpected is ignored. */
export function readPasteMetadata(data: DataTransfer | null): PasteMetadata | null {
  try {
    const raw: unknown = JSON.parse(data?.getData('vscode-editor-data') || 'null')
    if (typeof raw !== 'object' || raw === null || (raw as { version?: unknown }).version !== 1) {
      return null
    }
    const { multicursorText, isFromEmptySelection } = raw as Record<string, unknown>
    return {
      multicursorText:
        Array.isArray(multicursorText) && multicursorText.every((t) => typeof t === 'string') ? multicursorText : null,
      isFromEmptySelection: isFromEmptySelection === true,
    }
  } catch {
    return null
  }
}

/**
 * Splits pasted text between cursors the way Monaco does with its default
 * options (multiCursorPaste 'spread', emptySelectionClipboard on): each cursor
 * gets one part when the clipboard holds one part per cursor or when the line
 * count matches the cursor count; otherwise each cursor gets the whole text.
 * Follows _distributePasteToCursors in Monaco's cursorTypeEditOperations.js.
 */
export function pastedParts(text: string, cursors: number, metadata: PasteMetadata | null): string[] {
  const whole = Array<string>(Math.max(cursors, 1)).fill(text)
  if (cursors <= 1) {
    return whole
  }
  if (metadata?.multicursorText?.length === cursors) {
    return metadata.multicursorText
  }
  if (metadata?.isFromEmptySelection) {
    return whole
  }
  let trimmed = text.endsWith('\n') ? text.slice(0, -1) : text
  trimmed = trimmed.endsWith('\r') ? trimmed.slice(0, -1) : trimmed
  const lines = trimmed.split(/\r\n|\r|\n/)
  return lines.length === cursors ? lines : whole
}

function hasFiles(data: DataTransfer | null): boolean {
  return data !== null && Array.from(data.types).includes('Files')
}

function insertedText(e: InputEvent, eol: string): string | null {
  switch (e.inputType) {
    case 'insertText':
    case 'insertReplacementText':
      return e.data ?? ''
    case 'insertLineBreak':
    case 'insertParagraph':
      return eol
    default:
      // paste and drop have their own handlers; deletions cannot break a rule;
      // IME composition is checked after it is applied
      return null
  }
}

/**
 * Attaches the guards to an editor. Returns a function that removes them.
 */
export function attachSourceGuards(editor: GuardedEditor, maxSourceBytes: number, onReject: RejectListener): () => void {
  const node = editor.getDomNode()
  if (!node) {
    return () => {}
  }

  const reject = (e: Event, reason: RejectReason) => {
    e.preventDefault()
    e.stopPropagation()
    onReject(reason)
  }

  const onPaste = (e: Event) => {
    const data = (e as ClipboardEvent).clipboardData
    const text = data?.getData('text/plain') ?? ''
    const cursors = editor.getSelections()?.length ?? 1
    const result = checkAtSelections(editor, pastedParts(text, cursors, readPasteMetadata(data)), maxSourceBytes)
    if (!result.ok) {
      reject(e, result.reason)
    }
  }

  const onBeforeInput = (e: Event) => {
    const model = editor.getModel()
    const text = model ? insertedText(e as InputEvent, model.getEOL()) : null
    if (text === null) {
      return
    }
    const result = checkAtSelections(editor, text, maxSourceBytes)
    if (!result.ok) {
      reject(e, result.reason)
    }
  }

  // Dropped files are never inserted, and the browser must not open them in
  // place of the page (FR-05). Dropped text is checked like a paste.
  const onDragOver = (e: Event) => {
    const data = (e as DragEvent).dataTransfer
    if (hasFiles(data)) {
      e.preventDefault()
      e.stopPropagation()
      data!.dropEffect = 'none'
    }
  }

  const onDrop = (e: Event) => {
    const data = (e as DragEvent).dataTransfer
    if (hasFiles(data)) {
      e.preventDefault()
      e.stopPropagation()
      return
    }
    const text = data?.getData('text/plain') ?? ''
    const result = checkAtSelections(editor, text, maxSourceBytes)
    if (!result.ok) {
      reject(e, result.reason)
    }
  }

  const capture = { capture: true }
  node.addEventListener('paste', onPaste, capture)
  node.addEventListener('beforeinput', onBeforeInput, capture)
  node.addEventListener('dragover', onDragOver, capture)
  node.addEventListener('drop', onDrop, capture)

  // Safety net: an edit that slipped past the checks above is undone. Every
  // accepted edit closes its own undo step, so undo removes only the bad edit.
  let reverting = false
  const subscription = editor.onDidChangeModelContent((e) => {
    const model = editor.getModel()
    if (!model || reverting || e.isFlush || e.isUndoing) {
      return
    }
    const result = checkContent(model.getValue(), maxSourceBytes)
    if (result.ok) {
      model.pushStackElement()
      return
    }
    reverting = true
    try {
      void model.undo()
    } finally {
      reverting = false
    }
    onReject(result.reason)
  })

  return () => {
    node.removeEventListener('paste', onPaste, capture)
    node.removeEventListener('beforeinput', onBeforeInput, capture)
    node.removeEventListener('dragover', onDragOver, capture)
    node.removeEventListener('drop', onDrop, capture)
    subscription.dispose()
  }
}
