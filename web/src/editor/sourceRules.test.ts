import { describe, expect, it } from 'vitest'
import { checkContent, checkInsertion, containsNul, isBlank, rejectMessage, utf8ByteLength } from './sourceRules'

describe('utf8ByteLength', () => {
  it('counts bytes, not characters', () => {
    expect(utf8ByteLength('abc')).toBe(3)
    expect(utf8ByteLength('ї')).toBe(2)
    expect(utf8ByteLength('😀')).toBe(4)
  })
})

describe('isBlank (SPEC-F04 FR-04, OQ-11 passed in)', () => {
  it('empty-only treats only zero characters as blank', () => {
    expect(isBlank('', 'empty-only')).toBe(true)
    expect(isBlank('  \n', 'empty-only')).toBe(false)
  })
  it('whitespace-is-blank also treats whitespace-only content as blank', () => {
    expect(isBlank(' \t\n', 'whitespace-is-blank')).toBe(true)
    expect(isBlank('package main', 'whitespace-is-blank')).toBe(false)
  })
})

describe('checkInsertion (FR-07, FR-08)', () => {
  it('rejects any inserted text that contains NUL', () => {
    expect(containsNul('a\u0000b')).toBe(true)
    expect(checkInsertion('', '', 'a\u0000b', 100)).toEqual({ ok: false, reason: 'nul' })
  })
  it('accepts content exactly at the limit and rejects one byte more', () => {
    expect(checkInsertion('aaaa', '', 'b', 5)).toEqual({ ok: true })
    expect(checkInsertion('aaaa', '', 'bb', 5)).toEqual({ ok: false, reason: 'too-large' })
  })
  it('counts the replaced selection as removed', () => {
    expect(checkInsertion('aaaaa', 'aa', 'bb', 5)).toEqual({ ok: true })
  })
  it('counts multi-byte characters as bytes', () => {
    expect(checkInsertion('aaa', '', 'ї', 5)).toEqual({ ok: true })
    expect(checkInsertion('aaaa', '', 'ї', 5)).toEqual({ ok: false, reason: 'too-large' })
  })
})

describe('checkContent', () => {
  it('flags NUL and oversize in complete content', () => {
    expect(checkContent('ok', 2)).toEqual({ ok: true })
    expect(checkContent('o\u0000', 10)).toEqual({ ok: false, reason: 'nul' })
    expect(checkContent('abc', 2)).toEqual({ ok: false, reason: 'too-large' })
  })
})

describe('rejectMessage', () => {
  it('states the limit for oversized input', () => {
    expect(rejectMessage('too-large', 65536)).toContain('65536 bytes')
  })
})
