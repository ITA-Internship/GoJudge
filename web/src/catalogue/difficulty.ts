/**
 * Difficulty label (SPEC-F02 FR-16). CON-05 D-7 stores a numeric rating from 800
 * to 3500, and the rating itself is the label. If the mentor chooses named levels
 * (SPEC-F02 OQ-02), only this function changes.
 */
export function difficultyLabel(difficulty: number): string {
  return String(difficulty)
}
