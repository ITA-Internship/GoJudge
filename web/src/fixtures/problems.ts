import type { LoadProblem, ProblemForEditor } from '../problem/problemData'

// Fixtures for the stub host page and tests (issue #57 AC-09). They stand in for
// the F03 problem-details API until it exists. The values below are fixture
// values only: max source size (SPEC-F04 OQ-09), timeout (OQ-13) and the blank
// definition (OQ-11) are not decided. Replace them when the questions are closed.
export const FIXTURE_MAX_SOURCE_BYTES = 64 * 1024
export const FIXTURE_TIMEOUT_MS = 10_000
export const FIXTURE_BLANK_POLICY = 'whitespace-is-blank' as const

export const FIXTURE_PROBLEMS: Record<string, ProblemForEditor> = {
  'two-sum': {
    id: 'two-sum',
    starterTemplate: 'package solution\n\nfunc TwoSum(nums []int, target int) []int {\n\treturn nil\n}\n',
  },
  'reverse-string': {
    id: 'reverse-string',
    starterTemplate: 'package solution\n\nfunc Reverse(s string) string {\n\treturn ""\n}\n',
  },
  'no-template': { id: 'no-template', starterTemplate: null },
  'blank-template': { id: 'blank-template', starterTemplate: '   \n\t\n' },
  'nul-template': { id: 'nul-template', starterTemplate: 'package solution\u0000\n' },
  'oversized-template': { id: 'oversized-template', starterTemplate: 'x'.repeat(FIXTURE_MAX_SOURCE_BYTES + 1) },
  'html-template': {
    id: 'html-template',
    starterTemplate: 'package solution\n\n// <b>bold</b> <script>alert("x")</script>\n',
  },
}

/** Problem ID whose load always fails, to show the error state and manual retry. */
export const FAILING_PROBLEM_ID = 'load-error'

export const fixtureLoadProblem: LoadProblem = async (problemId) => {
  await new Promise((resolve) => setTimeout(resolve, 150))
  if (!Object.hasOwn(FIXTURE_PROBLEMS, problemId)) {
    throw new Error(`fixture: problem ${problemId} cannot be loaded`)
  }
  return FIXTURE_PROBLEMS[problemId]
}
