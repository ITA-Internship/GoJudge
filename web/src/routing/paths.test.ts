import { describe, expect, it } from 'vitest'
import { problemPath } from './paths'

describe('problemPath', () => {
  it('builds the address of the problem page', () => {
    expect(problemPath('3f1c2a9e-8b4d-4c1e-9a2f-5d6e7f8a9b0c')).toBe('/problems/3f1c2a9e-8b4d-4c1e-9a2f-5d6e7f8a9b0c')
  })

  it('encodes characters that would break the address', () => {
    expect(problemPath('a/b?c#d %')).toBe('/problems/a%2Fb%3Fc%23d%20%25')
  })
})
