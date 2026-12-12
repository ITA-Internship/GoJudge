import { act, render, screen } from '@testing-library/react'
import { useEffect, useRef } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { EditorProps } from '@monaco-editor/react'
import { GoEditor, type GoEditorProps } from './GoEditor'
import { editorOptions } from './editorOptions'

// Monaco does not run in jsdom. The stub records its props and, once mounted,
// hands onMount a minimal editor with a real DOM node, which is enough for the
// guards to listen for paste events.
const editorRendered = vi.fn<(props: EditorProps) => void>()
const lastProps = () => editorRendered.mock.lastCall![0]

function StubEditor(props: EditorProps) {
  editorRendered(props)
  const node = useRef<HTMLDivElement>(null)
  const { onMount, defaultValue } = props
  useEffect(() => {
    const model = {
      getValue: () => '',
      getValueInRange: () => '',
      getEOL: () => '\n',
      undo: () => {},
      pushStackElement: () => {},
    }
    const editor = {
      getValue: () => defaultValue ?? '',
      getDomNode: () => node.current,
      getModel: () => model,
      getSelections: () => [],
      onDidChangeModelContent: () => ({ dispose: () => {} }),
    }
    onMount?.(editor as never, {} as never)
  }, [onMount, defaultValue])
  return <div data-testid="monaco" ref={node} />
}

vi.mock('@monaco-editor/react', () => ({ default: StubEditor }))
vi.mock('./monacoSetup', () => ({ EDITOR_THEME: 'gojudge-dark' }))

const MAX = 100

function renderEditor(props: Partial<GoEditorProps> = {}) {
  return render(
    <GoEditor
      problemId="p1"
      initialValue={'package main\n'}
      maxSourceBytes={MAX}
      blankPolicy="whitespace-is-blank"
      {...props}
    />,
  )
}

describe('GoEditor (SPEC-F04 FR-01, FR-04, FR-07, FR-08)', () => {
  beforeEach(() => {
    editorRendered.mockClear()
  })

  it('opens a Go editor with the plain-text options and its own model per problem', () => {
    renderEditor()
    expect(lastProps().language).toBe('go')
    expect(lastProps().path).toBe('p1')
    expect(lastProps().options).toMatchObject(editorOptions)
    expect(lastProps().options?.ariaLabel).toBe('Go source for p1')
  })

  it('passes the initial value exactly as received, line endings included', () => {
    const initialValue = 'package main\r\n\r\nfunc main() {\n\t\n}\n'
    renderEditor({ initialValue })
    expect(lastProps().defaultValue).toBe(initialValue)
  })

  it('reports the opening content and the blank flag before any edit (FR-04)', () => {
    const onContentChange = vi.fn()
    renderEditor({ onContentChange, initialValue: 'package main\n' })
    expect(onContentChange).toHaveBeenCalledWith('package main\n', false)
  })

  it('reports an empty opening content as blank (FR-04)', () => {
    const onContentChange = vi.fn()
    renderEditor({ onContentChange, initialValue: '' })
    expect(onContentChange).toHaveBeenCalledWith('', true)
  })

  it('reports the content and the blank flag on every change (FR-04)', () => {
    const onContentChange = vi.fn()
    renderEditor({ onContentChange })
    onContentChange.mockClear()
    lastProps().onChange?.('package main\n', {} as never)
    lastProps().onChange?.(' \n', {} as never)
    expect(onContentChange.mock.calls).toEqual([
      ['package main\n', false],
      [' \n', true],
    ])
  })

  it('shows no alert before any input is rejected', () => {
    renderEditor()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows an alert when input is rejected', async () => {
    renderEditor()
    const paste = new Event('paste', { cancelable: true })
    Object.defineProperty(paste, 'clipboardData', { value: { getData: () => 'a\u0000b' } })
    await act(async () => screen.getByTestId('monaco').dispatchEvent(paste))

    expect(paste.defaultPrevented).toBe(true)
    expect(screen.getByRole('alert')).toHaveTextContent('NUL')
  })
})
