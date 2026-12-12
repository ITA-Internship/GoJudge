import { afterEach, describe, expect, it, vi } from 'vitest'
import { loadProblemOnce } from './problemData'

afterEach(() => {
  vi.useRealTimers()
})

describe('loadProblemOnce (SPEC-F04 FR-13)', () => {
  it('returns the problem on success', async () => {
    const load = vi.fn().mockResolvedValue({ id: 'p1', starterTemplate: 'package a\n' })
    await expect(loadProblemOnce(load, 'p1', 1000)).resolves.toEqual({
      ok: true,
      problem: { id: 'p1', starterTemplate: 'package a\n' },
    })
    expect(load).toHaveBeenCalledTimes(1)
  })

  it('reports a failure and does not retry', async () => {
    const load = vi.fn().mockRejectedValue(new Error('500'))
    await expect(loadProblemOnce(load, 'p1', 1000)).resolves.toEqual({ ok: false, error: 'failed' })
    expect(load).toHaveBeenCalledTimes(1)
  })

  it('reports a timeout and aborts the request', async () => {
    vi.useFakeTimers()
    let signal: AbortSignal | undefined
    const load = vi.fn((_id: string, s: AbortSignal) => {
      signal = s
      return new Promise<never>(() => {})
    })
    const result = loadProblemOnce(load, 'p1', 5000)
    await vi.advanceTimersByTimeAsync(5000)
    await expect(result).resolves.toEqual({ ok: false, error: 'timeout' })
    expect(signal?.aborted).toBe(true)
    expect(load).toHaveBeenCalledTimes(1)
  })
})
