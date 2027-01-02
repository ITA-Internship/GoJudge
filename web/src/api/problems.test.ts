import { afterEach, describe, expect, it, vi } from 'vitest'
import { BINARY_SEARCH_PROBLEM, SUM_HANDLER_PROBLEM } from '../fixtures/problemDetails'
import { fetchProblemDetails, parseProblemDetails, ProblemApiError } from './problems'

afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('parseProblemDetails', () => {
  it('accepts a valid payload with a starter template', () => {
    expect(parseProblemDetails(BINARY_SEARCH_PROBLEM)).toEqual(BINARY_SEARCH_PROBLEM)
  })

  it('accepts a null starter template and preserves raw whitespace and line endings', () => {
    expect(parseProblemDetails({ ...BINARY_SEARCH_PROBLEM, starter_template: null })).toEqual({
      ...BINARY_SEARCH_PROBLEM,
      starter_template: null,
    })

    const rawTemplate = '  package binarysearch\r\n\r\nfunc F() {}\r\n'
    expect(parseProblemDetails({ ...BINARY_SEARCH_PROBLEM, starter_template: rawTemplate })?.starter_template).toBe(
      rawTemplate,
    )
  })

  it('strips unexpected or hidden fields from the parsed result', () => {
    const parsed = parseProblemDetails({
      ...BINARY_SEARCH_PROBLEM,
      status: 'published',
      limits: { timeMs: 2000, memoryMb: 256 },
      hidden_tests: 'func TestHidden(t *testing.T) {}',
      sample_tests: 'func TestSample(t *testing.T) {}',
      reference_solution: 'package binarysearch',
    })

    expect(parsed).toEqual(BINARY_SEARCH_PROBLEM)
    expect(Object.keys(parsed ?? {})).toEqual([
      'id',
      'title',
      'difficulty',
      'statement',
      'package',
      'symbol',
      'starter_template',
    ])
  })

  it.each([
    null,
    'text',
    [],
    { ...BINARY_SEARCH_PROBLEM, id: '' },
    { ...BINARY_SEARCH_PROBLEM, title: '   ' },
    { ...BINARY_SEARCH_PROBLEM, difficulty: '800' },
    { ...BINARY_SEARCH_PROBLEM, difficulty: 800.5 },
    { ...BINARY_SEARCH_PROBLEM, difficulty: Number.NaN },
    { ...BINARY_SEARCH_PROBLEM, statement: 123 },
    { ...BINARY_SEARCH_PROBLEM, package: '' },
    { ...BINARY_SEARCH_PROBLEM, symbol: '' },
    { ...BINARY_SEARCH_PROBLEM, starter_template: 42 },
    { ...BINARY_SEARCH_PROBLEM, starter_template: undefined },
  ])('rejects invalid payload %j', (payload) => {
    expect(parseProblemDetails(payload)).toBeNull()
  })
})

describe('fetchProblemDetails', () => {
  it('sends a single public GET request without an Authorization header', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(JSON.stringify(BINARY_SEARCH_PROBLEM), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    const result = await fetchProblemDetails(BINARY_SEARCH_PROBLEM.id)

    expect(result).toEqual(BINARY_SEARCH_PROBLEM)
    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe(`/api/v1/problems/${BINARY_SEARCH_PROBLEM.id}`)
    expect(init?.method).toBe('GET')
    expect(init?.headers).toEqual({ Accept: 'application/json' })
  })

  it('URL-encodes the problem ID path segment', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(JSON.stringify({ error: { code: 'validation_error', message: 'Invalid ID.' } }), { status: 400 }),
    )

    await expect(fetchProblemDetails('../secret')).rejects.toMatchObject({
      code: 'not_found',
      status: 400,
    })

    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/problems/..%2Fsecret')
  })

  it('rejects empty problem IDs without sending a network request', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch')

    await expect(fetchProblemDetails('   ')).rejects.toMatchObject({
      code: 'not_found',
      status: 400,
    })

    expect(fetchMock).not.toHaveBeenCalled()
  })

  it.each([
    [400, 'not_found'],
    [404, 'not_found'],
    [503, 'service_unavailable'],
    [500, 'unexpected_error'],
  ] as const)('maps HTTP %i to %s', async (status, code) => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(JSON.stringify({ error: { code: 'err', message: 'fail' } }), { status }),
    )

    await expect(fetchProblemDetails(BINARY_SEARCH_PROBLEM.id)).rejects.toMatchObject({
      name: 'ProblemApiError',
      code,
      status,
    })
  })

  it('rejects malformed JSON with invalid_response', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(new Response('not-json', { status: 200 }))

    await expect(fetchProblemDetails(BINARY_SEARCH_PROBLEM.id)).rejects.toMatchObject({
      code: 'invalid_response',
      status: 200,
    })
  })

  it('rejects unexpected JSON schema with invalid_response', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(JSON.stringify({ id: BINARY_SEARCH_PROBLEM.id }), { status: 200 }),
    )

    await expect(fetchProblemDetails(BINARY_SEARCH_PROBLEM.id)).rejects.toMatchObject({
      code: 'invalid_response',
      status: 200,
    })
  })

  it('maps network errors to network_error', async () => {
    vi.spyOn(globalThis, 'fetch').mockRejectedValueOnce(new TypeError('Failed to fetch'))

    await expect(fetchProblemDetails(BINARY_SEARCH_PROBLEM.id)).rejects.toMatchObject({
      code: 'network_error',
      status: null,
    })
  })

  it('aborts and maps to timeout after the configured deadline', async () => {
    vi.useFakeTimers()
    vi.spyOn(globalThis, 'fetch').mockImplementationOnce(
      (_input, init) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), {
            once: true,
          })
        }),
    )

    const pending = fetchProblemDetails(BINARY_SEARCH_PROBLEM.id, { timeoutMs: 10_000 })
    const assertion = expect(pending).rejects.toMatchObject({
      code: 'timeout',
      status: null,
    })

    await vi.advanceTimersByTimeAsync(10_000)
    await assertion
  })

  it('propagates caller abort without turning it into a ProblemApiError', async () => {
    const controller = new AbortController()
    vi.spyOn(globalThis, 'fetch').mockImplementationOnce(
      (_input, init) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), {
            once: true,
          })
        }),
    )

    const pending = fetchProblemDetails(BINARY_SEARCH_PROBLEM.id, { signal: controller.signal })
    controller.abort()

    await expect(pending).rejects.not.toBeInstanceOf(ProblemApiError)
  })

  it('accepts matching problem IDs with different letter casing', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(JSON.stringify(BINARY_SEARCH_PROBLEM), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    const result = await fetchProblemDetails(BINARY_SEARCH_PROBLEM.id.toUpperCase())
    expect(result).toEqual(BINARY_SEARCH_PROBLEM)
  })

  it('rejects a response containing a different problem ID', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(JSON.stringify(SUM_HANDLER_PROBLEM), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    await expect(fetchProblemDetails(BINARY_SEARCH_PROBLEM.id)).rejects.toMatchObject({
      code: 'invalid_response',
      status: 200,
    })
  })

  it('aborts cleanly while reading the response body', async () => {
    const controller = new AbortController()
    vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: () => {
        controller.abort()
        return Promise.reject(new DOMException('Aborted', 'AbortError'))
      },
    } as Response)

    await expect(fetchProblemDetails(BINARY_SEARCH_PROBLEM.id, { signal: controller.signal })).rejects.not.toBeInstanceOf(
      ProblemApiError,
    )
  })

  it('rejects immediately when caller signal is already aborted', async () => {
    const controller = new AbortController()
    controller.abort()
    const fetchMock = vi.spyOn(globalThis, 'fetch')

    await expect(fetchProblemDetails(BINARY_SEARCH_PROBLEM.id, { signal: controller.signal })).rejects.not.toBeInstanceOf(
      ProblemApiError,
    )
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
