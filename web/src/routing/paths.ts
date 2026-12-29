import { generatePath } from 'react-router'

// Addresses of the pages. Every route and every link takes its path from here,
// so an address is written in one place.

export const CATALOGUE_PATH = '/'
export const PROBLEM_PATH = '/problems/:problemId'
export const EDITOR_PREVIEW_PATH = '/editor-preview'

/** Link to the problem details (SPEC-F02 FR-04, FR-16). The page belongs to F03-02. */
export function problemPath(problemId: string): string {
  return generatePath(PROBLEM_PATH, { problemId })
}
