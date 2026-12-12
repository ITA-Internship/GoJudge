// Pure rules for editor content (SPEC-F04 FR-04, FR-07, FR-08).
// They do not depend on Monaco, so they are unit-tested directly.

export const NUL = '\u0000'

const encoder = new TextEncoder()

/** Size of the text in UTF-8 bytes. SPEC-F04 FR-08 counts the limit in bytes. */
export function utf8ByteLength(text: string): number {
  return encoder.encode(text).length
}

export function containsNul(text: string): boolean {
  return text.includes(NUL)
}

/**
 * SPEC-F04 OQ-11 is open: blank may mean "zero characters" or also
 * "whitespace only". The caller passes the policy; this module does not pick one.
 */
export type BlankPolicy = 'empty-only' | 'whitespace-is-blank'

export function isBlank(text: string, policy: BlankPolicy): boolean {
  return policy === 'empty-only' ? text.length === 0 : text.trim().length === 0
}

export type RejectReason = 'nul' | 'too-large'

export type CheckResult = { ok: true } | { ok: false; reason: RejectReason }

/**
 * Checks one edit before it is applied: `replaced` is the text that the edit
 * removes (the selection), `inserted` is the new text. The edit is accepted or
 * rejected as a whole; nothing is truncated (FR-07, FR-08).
 */
export function checkInsertion(
  current: string,
  replaced: string,
  inserted: string,
  maxSourceBytes: number,
): CheckResult {
  if (containsNul(inserted)) {
    return { ok: false, reason: 'nul' }
  }
  const nextBytes = utf8ByteLength(current) - utf8ByteLength(replaced) + utf8ByteLength(inserted)
  if (nextBytes > maxSourceBytes) {
    return { ok: false, reason: 'too-large' }
  }
  return { ok: true }
}

/** Checks complete content, used after an edit that could not be checked in advance. */
export function checkContent(text: string, maxSourceBytes: number): CheckResult {
  if (containsNul(text)) {
    return { ok: false, reason: 'nul' }
  }
  if (utf8ByteLength(text) > maxSourceBytes) {
    return { ok: false, reason: 'too-large' }
  }
  return { ok: true }
}

export function rejectMessage(reason: RejectReason, maxSourceBytes: number): string {
  if (reason === 'nul') {
    return 'Text that contains a NUL character (U+0000) cannot be inserted. Nothing was changed.'
  }
  return `The source code cannot be larger than ${maxSourceBytes} bytes. Nothing was changed.`
}
