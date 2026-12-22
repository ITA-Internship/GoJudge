import { describe, expect, it } from 'vitest'
import { EASY_MAX_DIFFICULTY, MEDIUM_MAX_DIFFICULTY, getDifficultyInfo } from './difficulty'

describe('getDifficultyInfo', () => {
  it.each([
    [800, 'easy', 'Easy'],
    [900, 'easy', 'Easy'],
    [EASY_MAX_DIFFICULTY, 'easy', 'Easy'],
    [EASY_MAX_DIFFICULTY + 100, 'medium', 'Medium'],
    [1700, 'medium', 'Medium'],
    [MEDIUM_MAX_DIFFICULTY, 'medium', 'Medium'],
    [MEDIUM_MAX_DIFFICULTY + 100, 'hard', 'Hard'],
    [3500, 'hard', 'Hard'],
  ] as const)('maps rating %i to %s (%s)', (rating, level, label) => {
    expect(getDifficultyInfo(rating)).toEqual({ level, label })
  })
})
