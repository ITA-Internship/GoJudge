import { containsNul, utf8ByteLength } from './sourceRules'

// SPEC-F04 FR-10 to FR-12, CON-04 T-01 to T-03.
// The template comes only from problem data and is used exactly as received:
// no trimming and no line-ending changes (line endings are SPEC-F04 OQ-14).

export type UnusableReason = 'missing' | 'empty' | 'whitespace' | 'nul' | 'too-large'

export type TemplateResult =
  | { usable: true; text: string }
  | { usable: false; reason: UnusableReason }

export function classifyTemplate(raw: unknown, maxSourceBytes: number): TemplateResult {
  if (typeof raw !== 'string') {
    return { usable: false, reason: 'missing' }
  }
  if (raw.length === 0) {
    return { usable: false, reason: 'empty' }
  }
  if (raw.trim().length === 0) {
    return { usable: false, reason: 'whitespace' }
  }
  if (containsNul(raw)) {
    return { usable: false, reason: 'nul' }
  }
  if (utf8ByteLength(raw) > maxSourceBytes) {
    return { usable: false, reason: 'too-large' }
  }
  return { usable: true, text: raw }
}
