import { beforeEach, describe, expect, it } from 'vitest'
import { attachSourceGuards, type GuardedEditor, type GuardedRange } from './sourceGuards'
import type { RejectReason } from './sourceRules'

const MAX = 10

// A minimal editor: one line of text, one selection, plain DOM events.
// It does not need Monaco or a browser DOM.
class FakeEditor implements GuardedEditor {
  node = new EventTarget()
  text = ''
  selected = ''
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
    return [{ startLineNumber: 1, startColumn: 1, endLineNumber: 1, endColumn: 1 + this.selected.length }]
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

function clipboard(text: string) {
  return { getData: (type: string) => (type === 'text/plain' ? text : '') }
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
