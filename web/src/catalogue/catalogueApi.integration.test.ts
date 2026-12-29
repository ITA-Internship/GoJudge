// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { createApiLoader } from './catalogueApi'
import type { CatalogueEntry } from './catalogueData'

// Issue S4-03 AC-05: the client against the real F02-02 endpoint. It runs only
// when VITE_TEST_API_URL is set, for example http://localhost:8080, and needs at
// least one published problem in the database.
// Set VITE_TEST_PROBLEM_COUNT to the number of published problems in the database
// as well: only a known total shows that no page was missed.
const apiUrl: string | undefined = import.meta.env.VITE_TEST_API_URL
const expectedCount: string | undefined = import.meta.env.VITE_TEST_PROBLEM_COUNT

describe.skipIf(!apiUrl)('catalogue API integration', () => {
  const load = createApiLoader(apiUrl)
  const signal = new AbortController().signal

  it('returns every published problem once, with an unknown solved state', async () => {
    const all: CatalogueEntry[] = []
    let pageToken = ''
    do {
      const page = await load({ q: '', pageToken }, signal)
      all.push(...page.problems)
      pageToken = page.nextPageToken
    } while (pageToken !== '')

    const uniqueIds = new Set(all.map((p) => p.id))
    expect(all.length).toBeGreaterThan(0)
    expect(uniqueIds.size).toBe(all.length)
    expect(all.every((p) => p.solvedState === 'unknown')).toBe(true)
    if (expectedCount) {
      expect(expectedCount, 'VITE_TEST_PROBLEM_COUNT must be a whole number').toMatch(/^\d+$/)
      expect(uniqueIds.size).toBe(Number(expectedCount))
    }
  })

  it('finds a problem by its title, and nothing for an unknown word', async () => {
    const [first] = (await load({ q: '', pageToken: '' }, signal)).problems
    const found = await load({ q: first.title.slice(0, 100), pageToken: '' }, signal)
    expect(found.problems.map((p) => p.title)).toContain(first.title)
    expect(await load({ q: 'zzqqxxnomatch', pageToken: '' }, signal)).toEqual({ problems: [], nextPageToken: '' })
  })

  it('rejects a page token that the server did not issue', async () => {
    await expect(load({ q: '', pageToken: 'not-a-token' }, signal)).rejects.toMatchObject({ status: 400 })
  })
})
