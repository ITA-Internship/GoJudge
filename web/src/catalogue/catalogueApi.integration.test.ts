// @vitest-environment node
import { describe, expect, it } from 'vitest'
import { createApiLoader } from './catalogueApi'
import type { CatalogueEntry } from './catalogueData'

// Issue S4-03 AC-05: the client against the real F02-02 endpoint. It runs only
// when VITE_TEST_API_URL is set, for example http://localhost:8080, and needs at
// least one published problem in the database.
const apiUrl: string | undefined = import.meta.env.VITE_TEST_API_URL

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

    expect(all.length).toBeGreaterThan(0)
    expect(new Set(all.map((p) => p.id)).size).toBe(all.length)
    expect(all.every((p) => p.solvedState === 'unknown')).toBe(true)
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
