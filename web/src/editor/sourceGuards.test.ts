import { beforeEach, describe, expect, it } from 'vitest'
import { attachSourceGuards, pastedParts, type GuardedEditor, type GuardedRange } from './sourceGuards'
import type { RejectReason } from './sourceRules'

const MAX = 10

// A minimal editor: one line of text, empty cursors or one selection, plain DOM events.
// It does not need Monaco or a browser DOM.
class FakeEditor implements GuardedEditor {
  node = new EventTarget()
  text = ''
  selected = ''
  cursors = 1
  undone = 0
  stackElements = 0
  private listener: ((e: { isFlush: boolean; isUndoing: boolean }) => void) | null = null
  private history: string[] = []

  getDomNode() {
    return this.node
  }
  getModel() {
    return {
      getValue: () => this.text,
      getValueInRange: () => this.selected,
      getEOL: () => '\n',
      undo: () => {
        this.undone++
        this.text = this.history.pop() ?? ''
        this.listener?.({ isFlush: false, isUndoing: true })
      },
      pushStackElement: () => {
        this.stackElements++
      },
    }
  }
  getSelections(): GuardedRange[] {
    const selection = { startLineNumber: 1, startColumn: 1, endLineNumber: 1, endColumn: 1 + this.selected.length }
    return Array(this.cursors).fill(selection)
  }
  onDidChangeModelContent(listener: (e: { isFlush: boolean; isUndoing: boolean }) => void) {
    this.listener = listener
    return { dispose: () => (this.listener = null) }
  }

  /** Applies an edit without any check, as Monaco does when no event stops it. */
  apply(next: string) {
    this.history.push(this.text)
    this.text = next
    this.listener?.({ isFlush: false, isUndoing: false })
  }
}

function event(type: string, props: Record<string, unknown>): Event {
  const e = new Event(type, { cancelable: true })
  for (const [key, value] of Object.entries(props)) {
    Object.defineProperty(e, key, { value })
  }
  return e
}

function clipboard(text: string, metadata?: object) {
  const data: Record<string, string> = { 'text/plain': text }
  if (metadata) {
    data['vscode-editor-data'] = JSON.stringify({ version: 1, ...metadata })
  }
  return { getData: (type: string) => data[type] ?? '' }
}

function dataTransfer(types: string[], text = '') {
  return { types, getData: () => text, dropEffect: 'copy' }
}

describe('attachSourceGuards (SPEC-F04 FR-05, FR-07, FR-08)', () => {
  let editor: FakeEditor
  let rejected: RejectReason[]

  beforeEach(() => {
    editor = new FakeEditor()
    rejected = []
    attachSourceGuards(editor, MAX, (reason) => rejected.push(reason))
  })

  describe('paste', () => {
    it('lets a paste within the limit through', () => {
      const e = event('paste', { clipboardData: clipboard('hello') })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(false)
      expect(rejected).toEqual([])
    })

    it('rejects a whole paste that contains NUL', () => {
      const e = event('paste', { clipboardData: clipboard('a\u0000b') })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(true)
      expect(rejected).toEqual(['nul'])
    })

    it('rejects a whole paste that goes over the limit', () => {
      editor.text = 'abcdefgh'
      const e = event('paste', { clipboardData: clipboard('xyz') })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(true)
      expect(rejected).toEqual(['too-large'])
    })

    it('counts the selected text as replaced', () => {
      editor.text = 'abcdefgh'
      editor.selected = 'abc'
      const e = event('paste', { clipboardData: clipboard('xyz') })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(false)
    })
  })

  describe('paste with several cursors', () => {
    it('counts one line per cursor when Monaco spreads the lines', () => {
      editor.text = 'abcdef'
      editor.cursors = 3
      const e = event('paste', { clipboardData: clipboard('x\ny\nz') })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(false)
    })

    it('counts the whole text at every cursor when the lines do not match the cursors', () => {
      editor.text = 'abcdef'
      editor.cursors = 3
      const e = event('paste', { clipboardData: clipboard('xy') })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(true)
      expect(rejected).toEqual(['too-large'])
    })

    it('counts the parts copied from several cursors in Monaco', () => {
      editor.text = 'abcdef'
      editor.cursors = 2
      const e = event('paste', { clipboardData: clipboard('xy\nzw', { multicursorText: ['x', 'z'] }) })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(false)
    })
  })

  describe('typing', () => {
    it('rejects a keystroke that goes over the limit', () => {
      editor.text = 'a'.repeat(MAX)
      const e = event('beforeinput', { inputType: 'insertText', data: 'b' })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(true)
      expect(rejected).toEqual(['too-large'])
    })

    it('counts a line break as the model end of line', () => {
      editor.text = 'a'.repeat(MAX - 1)
      const ok = event('beforeinput', { inputType: 'insertLineBreak', data: null })
      editor.node.dispatchEvent(ok)
      expect(ok.defaultPrevented).toBe(false)
    })

    it('ignores deletions', () => {
      editor.text = 'a'.repeat(MAX + 5)
      const e = event('beforeinput', { inputType: 'deleteContentBackward', data: null })
      editor.node.dispatchEvent(e)
      expect(e.defaultPrevented).toBe(false)
    })
  })

  describe('drop', () => {
    it('never inserts dropped files and stops the browser opening them', () => {
      const transfer = dataTransfer(['Files'])
      const over = event('dragover', { dataTransfer: transfer })
      const drop = event('drop', { dataTransfer: transfer })
      editor.node.dispatchEvent(over)
      editor.node.dispatchEvent(drop)
      expect(over.defaultPrevented).toBe(true)
      expect(transfer.dropEffect).toBe('none')
      expect(drop.defaultPrevented).toBe(true)
      expect(rejected).toEqual([])
    })

    it('checks dropped text like a paste', () => {
      const ok = event('drop', { dataTransfer: dataTransfer(['text/plain'], 'go') })
      const bad = event('drop', { dataTransfer: dataTransfer(['text/plain'], 'x\u0000') })
      editor.node.dispatchEvent(ok)
      editor.node.dispatchEvent(bad)
      expect(ok.defaultPrevented).toBe(false)
      expect(bad.defaultPrevented).toBe(true)
      expect(rejected).toEqual(['nul'])
    })
  })

  describe('safety net after an edit', () => {
    it('keeps an accepted edit as its own undo step', () => {
      editor.apply('ok')
      expect(editor.text).toBe('ok')
      expect(editor.stackElements).toBe(1)
      expect(editor.undone).toBe(0)
    })

    it('undoes an edit that slipped past the checks and leaves the content as it was', () => {
      editor.apply('before')
      editor.apply('before plus too much')
      expect(editor.text).toBe('before')
      expect(editor.undone).toBe(1)
      expect(rejected).toEqual(['too-large'])
    })
  })

  it('removes every guard when detached', () => {
    const other = new FakeEditor()
    const detach = attachSourceGuards(other, MAX, (reason) => rejected.push(reason))
    detach()
    const e = event('paste', { clipboardData: clipboard('a\u0000') })
    other.node.dispatchEvent(e)
    other.apply('x'.repeat(MAX + 1))
    expect(e.defaultPrevented).toBe(false)
    expect(other.undone).toBe(0)
  })
})

describe('pastedParts (Monaco multi-cursor paste)', () => {
  it.each([
    { name: 'one cursor gets the whole text', text: 'a\nb', cursors: 1, metadata: null, want: ['a\nb'] },
    { name: 'one line per cursor', text: 'a\nb\nc', cursors: 3, metadata: null, want: ['a', 'b', 'c'] },
    { name: 'a final line break is ignored', text: 'a\r\nb\r\n', cursors: 2, metadata: null, want: ['a', 'b'] },
    { name: 'other line counts go whole to every cursor', text: 'a\nb', cursors: 3, metadata: null, want: ['a\nb', 'a\nb', 'a\nb'] },
    {
      name: 'parts copied from as many cursors',
      text: 'a\nb',
      cursors: 2,
      metadata: { multicursorText: ['x', 'y'] },
      want: ['x', 'y'],
    },
    {
      name: 'a whole copied line goes to every cursor',
      text: 'a\nb\n',
      cursors: 2,
      metadata: { isFromEmptySelection: true },
      want: ['a\nb\n', 'a\nb\n'],
    },
  ])('$name', ({ text, cursors, metadata, want }) => {
    expect(pastedParts(text, cursors, metadata)).toEqual(want)
  })
})
