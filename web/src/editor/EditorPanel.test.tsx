import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { EditorPanel } from './EditorPanel'
import type { GoEditorProps } from './GoEditor'
import type { LoadProblem } from '../problem/problemData'

// Monaco does not run in jsdom. The panel logic is tested with a plain textarea
// in place of GoEditor; GoEditor itself is covered by GoEditor.test.tsx.
vi.mock('./GoEditor', () => ({
  GoEditor: ({ problemId, initialValue, onContentChange }: GoEditorProps) => (
    <textarea
      aria-label={`editor ${problemId}`}
      defaultValue={initialValue}
      onChange={(e) => onContentChange?.(e.target.value, e.target.value.trim() === '')}
    />
  ),
}))

const MAX = 1000

function renderPanel(loadProblem: LoadProblem, problemId = 'p1') {
  return render(
    <EditorPanel
      problemId={problemId}
      loadProblem={loadProblem}
      timeoutMs={5000}
      maxSourceBytes={MAX}
      blankPolicy="whitespace-is-blank"
    />,
  )
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('EditorPanel', () => {
  it('AC-02: shows the starter template exactly and lets the learner edit it', async () => {
    const template = 'package solution\n\nfunc F() int {\n\treturn 0\n}\n'
    renderPanel(async () => ({ id: 'p1', starterTemplate: template }))
    const editor = await screen.findByLabelText('editor p1')
    expect(editor).toHaveValue(template)
    expect(screen.queryByText(/No usable starter template/)).not.toBeInTheDocument()
    await userEvent.type(editor, '// x')
    expect(editor).toHaveValue(template + '// x')
  })

  it.each([
    ['missing', undefined],
    ['null', null],
    ['empty', ''],
    ['whitespace-only', '  \n\t'],
    ['NUL', 'package a\u0000'],
    ['oversized', 'x'.repeat(MAX + 1)],
  ])('AC-03: a %s template opens an empty editor with a notice', async (_name, starterTemplate) => {
    renderPanel(async () => ({ id: 'p1', starterTemplate }))
    const editor = await screen.findByLabelText('editor p1')
    expect(editor).toHaveValue('')
    expect(screen.getByText(/No usable starter template is available/)).toBeInTheDocument()
    expect(screen.queryByText(/could not be loaded/)).not.toBeInTheDocument()
  })

  it('AC-18: each problem shows only its own template, and no default text', async () => {
    const templates: Record<string, string | null> = { a: 'package a\n', b: 'package b\n', c: null }
    const load: LoadProblem = async (id) => ({ id, starterTemplate: templates[id] })
    for (const [id, expected] of [
      ['a', 'package a\n'],
      ['b', 'package b\n'],
      ['c', ''],
    ] as const) {
      const { unmount } = renderPanel(load, id)
      expect(await screen.findByLabelText(`editor ${id}`)).toHaveValue(expected)
      unmount()
    }
  })

  it('AC-18: switching problems never shows the previous template while the next one loads', async () => {
    let finishB: (value: { id: string; starterTemplate: string }) => void = () => {}
    const load: LoadProblem = (id) =>
      id === 'a'
        ? Promise.resolve({ id: 'a', starterTemplate: 'package a\n' })
        : new Promise((resolve) => {
            finishB = resolve
          })
    const { rerender } = renderPanel(load, 'a')
    expect(await screen.findByLabelText('editor a')).toHaveValue('package a\n')

    rerender(
      <EditorPanel
        problemId="b"
        loadProblem={load}
        timeoutMs={5000}
        maxSourceBytes={MAX}
        blankPolicy="whitespace-is-blank"
      />,
    )
    expect(screen.queryByLabelText(/^editor /)).not.toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Loading the problem')

    await act(async () => finishB({ id: 'b', starterTemplate: 'package b\n' }))
    expect(await screen.findByLabelText('editor b')).toHaveValue('package b\n')
  })

  it('AC-19: a template with HTML and script is shown as text and nothing is rendered', async () => {
    const template = 'package a\n// <b>bold</b><img src=x onerror="window.__x=1"><script>window.__y=1</script>\n'
    const { container } = renderPanel(async () => ({ id: 'p1', starterTemplate: template }))
    expect(await screen.findByLabelText('editor p1')).toHaveValue(template)
    expect(container.querySelector('b, img, script')).toBeNull()
    expect((window as unknown as Record<string, unknown>).__x).toBeUndefined()
    expect((window as unknown as Record<string, unknown>).__y).toBeUndefined()
  })

  it('AC-04: a failed load shows an error with Retry, does not retry by itself, and recovers on manual retry', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const load = vi
      .fn<LoadProblem>()
      .mockRejectedValueOnce(new Error('503'))
      .mockResolvedValueOnce({ id: 'p1', starterTemplate: 'package a\n' })
    renderPanel(load)

    expect(await screen.findByText('The problem could not be loaded.')).toBeInTheDocument()
    expect(screen.queryByLabelText('editor p1')).not.toBeInTheDocument()

    await act(async () => {
      await vi.advanceTimersByTimeAsync(60_000)
    })
    expect(load).toHaveBeenCalledTimes(1)

    await userEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(await screen.findByLabelText('editor p1')).toHaveValue('package a\n')
    expect(load).toHaveBeenCalledTimes(2)
    vi.useRealTimers()
  })

  it('AC-04: a timeout also shows the error state, not an empty editor', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    renderPanel(() => new Promise(() => {}))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(5000)
    })
    expect(await screen.findByText('The problem could not be loaded.')).toBeInTheDocument()
    expect(screen.queryByText(/No usable starter template/)).not.toBeInTheDocument()
    vi.useRealTimers()
  })

  it('AC-16 (issue AC-08): editing sends no request', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    const load = vi.fn<LoadProblem>().mockResolvedValue({ id: 'p1', starterTemplate: 'package a\n' })
    renderPanel(load)
    const editor = await screen.findByLabelText('editor p1')
    await userEvent.type(editor, 'func main() {{}}')
    await userEvent.clear(editor)
    await waitFor(() => expect(editor).toHaveValue(''))
    expect(fetchSpy).not.toHaveBeenCalled()
    expect(load).toHaveBeenCalledTimes(1)
  })
})
