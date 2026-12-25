import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApiLoader, parseCataloguePage } from './catalogueApi'
import { CatalogueApiError } from './catalogueData'

const entry = {
  id: '3f1c2a9e-8b4d-4c1e-9a2f-5d6e7f8a9b0c',
  title: 'Two Sum',
  difficulty: 800,
  solved_state: 'unknown',
}

function mockFetch(body: unknown, status = 200) {
  const fetchMock = vi.fn<typeof fetch>(async () => Response.json(body, { status }))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('createApiLoader', () => {
  const signal = new AbortController().signal

  it('requests the first page without parameters and without a token', async () => {
    const fetchMock = mockFetch({ problems: [entry], next_page_token: 'next' })
    const page = await createApiLoader()({ q: '', pageToken: '' }, signal)
    expect(fetchMock).toHaveBeenCalledExactlyOnceWith('/api/v1/problems', {
      headers: { Accept: 'application/json' },
      signal,
    })
    expect(page).toEqual({
      problems: [{ id: entry.id, title: 'Two Sum', difficulty: 800, solvedState: 'unknown' }],
      nextPageToken: 'next',
    })
  })

  it('encodes the search and the page token', async () => {
    const fetchMock = mockFetch({ problems: [], next_page_token: '' })
    await createApiLoader()({ q: 'sum & more', pageToken: 'a+b/c=' }, signal)
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/problems?q=sum+%26+more&page_token=a%2Bb%2Fc%3D')
  })

  it.each([
    [400, 'unexpected_error'],
    [500, 'unexpected_error'],
    [503, 'service_unavailable'],
  ])('rejects on status %i with the code %s', async (status, code) => {
    mockFetch({ error: { code: 'any', message: 'any' } }, status)
    await expect(createApiLoader()({ q: '', pageToken: '' }, signal)).rejects.toMatchObject({
      name: 'CatalogueApiError',
      code,
      status,
    })
  })

  it('rejects with network_error when the request cannot be sent', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockRejectedValue(new TypeError('Failed to fetch')))
    await expect(createApiLoader()({ q: '', pageToken: '' }, signal)).rejects.toMatchObject({ code: 'network_error' })
  })

  it('passes an abort through unchanged', async () => {
    const aborted = new AbortController()
    aborted.abort()
    const abortError = new DOMException('Aborted', 'AbortError')
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockRejectedValue(abortError))
    await expect(createApiLoader()({ q: '', pageToken: '' }, aborted.signal)).rejects.toBe(abortError)
  })

  it('rejects with invalid_response when the body is not JSON', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>(async () => new Response('<html>', { status: 200 })))
    await expect(createApiLoader()({ q: '', pageToken: '' }, signal)).rejects.toMatchObject({
      code: 'invalid_response',
    })
  })
})

describe('parseCataloguePage', () => {
  it('keeps only the contract fields', () => {
    const page = parseCataloguePage({
      problems: [{ ...entry, statement: 'hidden', tests: ['hidden'] }],
      next_page_token: '',
    })
    expect(Object.keys(page.problems[0])).toEqual(['id', 'title', 'difficulty', 'solvedState'])
  })

  it.each([
    ['null', null],
    ['no problems', { next_page_token: '' }],
    ['no next_page_token', { problems: [] }],
    ['an entry that is not an object', { problems: ['x'], next_page_token: '' }],
    ['an empty id', { problems: [{ ...entry, id: '' }], next_page_token: '' }],
    ['a missing title', { problems: [{ ...entry, title: undefined }], next_page_token: '' }],
    ['a difficulty that is not an integer', { problems: [{ ...entry, difficulty: 'easy' }], next_page_token: '' }],
    ['an unknown solved state', { problems: [{ ...entry, solved_state: 'maybe' }], next_page_token: '' }],
  ])('rejects %s', (_name, body) => {
    expect(() => parseCataloguePage(body)).toThrow(CatalogueApiError)
    expect(() => parseCataloguePage(body)).toThrow('catalogue response')
  })
})
