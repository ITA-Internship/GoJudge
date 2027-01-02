import { afterEach, describe, expect, it, vi } from 'vitest'
import { SEARCH_FIXTURES } from './catalogue'
import { createDevProblemDetailsLoader } from './devProblemDetails'
import { BINARY_SEARCH_PROBLEM, SUM_HANDLER_PROBLEM } from './problemDetails'

afterEach(() => {
  vi.restoreAllMocks()
})

describe('createDevProblemDetailsLoader', () => {
  it('returns Binary Search details aligned with the catalogue fixture ID and difficulty', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    const catalogueBinarySearch = SEARCH_FIXTURES.find((entry) => entry.title === 'Binary Search')
    expect(catalogueBinarySearch).toBeDefined()

    const loader = createDevProblemDetailsLoader(null, 0)
    const details = await loader(catalogueBinarySearch!.id)

    expect(details.id).toBe(catalogueBinarySearch!.id)
    expect(details.title).toBe(catalogueBinarySearch!.title)
    expect(details.difficulty).toBe(catalogueBinarySearch!.difficulty)
    expect(details.starter_template).toBe(BINARY_SEARCH_PROBLEM.starter_template)
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('also resolves reference TST-01 fixture IDs directly', async () => {
    const loader = createDevProblemDetailsLoader(null, 0)

    expect(await loader(BINARY_SEARCH_PROBLEM.id)).toEqual(BINARY_SEARCH_PROBLEM)
    expect(await loader(SUM_HANDLER_PROBLEM.id)).toEqual(SUM_HANDLER_PROBLEM)
  })

  it('fails predictably with not_found for catalogue entries without demo details without calling fetch', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    const loader = createDevProblemDetailsLoader(null, 0)

    await expect(loader(SEARCH_FIXTURES[0].id)).rejects.toMatchObject({
      code: 'not_found',
      status: 404,
    })
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('simulates 503 service_unavailable for the error scenario', async () => {
    const loader = createDevProblemDetailsLoader('error', 0)

    await expect(loader(BINARY_SEARCH_PROBLEM.id)).rejects.toMatchObject({
      code: 'service_unavailable',
      status: 503,
    })
  })

  it('waits for the simulated delay and aborts cleanly mid-delay or in slow scenario', async () => {
    vi.useFakeTimers()
    try {
      const delayedLoader = createDevProblemDetailsLoader(null, 50)
      const okPromise = delayedLoader(BINARY_SEARCH_PROBLEM.id)
      await vi.advanceTimersByTimeAsync(50)
      await expect(okPromise).resolves.toEqual(BINARY_SEARCH_PROBLEM)

      const midDelayController = new AbortController()
      const abortedPromise = delayedLoader(BINARY_SEARCH_PROBLEM.id, { signal: midDelayController.signal })
      midDelayController.abort()
      await expect(abortedPromise).rejects.toThrow()
    } finally {
      vi.useRealTimers()
    }

    const slowController = new AbortController()
    const slowLoader = createDevProblemDetailsLoader('slow', 0)
    const pending = slowLoader(BINARY_SEARCH_PROBLEM.id, { signal: slowController.signal })
    slowController.abort()
    await expect(pending).rejects.toThrow()

    const preAborted = new AbortController()
    preAborted.abort()
    const preAbortedLoader = createDevProblemDetailsLoader(null, 50)
    await expect(preAbortedLoader(BINARY_SEARCH_PROBLEM.id, { signal: preAborted.signal })).rejects.toThrow()
  })
})
