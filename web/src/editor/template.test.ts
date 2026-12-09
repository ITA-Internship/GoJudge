import { describe, expect, it } from 'vitest'
import { classifyTemplate } from './template'

const MAX = 10

describe('classifyTemplate (SPEC-F04 FR-10 to FR-12, AC-03)', () => {
  it.each([
    ['undefined', undefined, 'missing'],
    ['null', null, 'missing'],
    ['a non-string value', 42, 'missing'],
    ['an empty string', '', 'empty'],
    ['whitespace only', ' \n\t', 'whitespace'],
    ['a NUL character', 'pack\u0000', 'nul'],
    ['more than the max size', 'x'.repeat(MAX + 1), 'too-large'],
    ['more bytes than the max size', 'ї'.repeat(6), 'too-large'],
  ])('treats %s as unusable', (_name, raw, reason) => {
    expect(classifyTemplate(raw, MAX)).toEqual({ usable: false, reason })
  })

  it('accepts a template exactly at the max size', () => {
    expect(classifyTemplate('x'.repeat(MAX), MAX)).toEqual({ usable: true, text: 'x'.repeat(MAX) })
  })

  it('returns the template exactly, without trimming or changing line endings (AC-02)', () => {
    const raw = '\npackage a\r\n\t// <b>x</b>\n  '
    expect(classifyTemplate(raw, 100)).toEqual({ usable: true, text: raw })
  })
})
