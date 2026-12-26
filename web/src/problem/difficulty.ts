export const EASY_MAX_DIFFICULTY = 1300
export const MEDIUM_MAX_DIFFICULTY = 2000

export type DifficultyLevel = 'easy' | 'medium' | 'hard'

export interface DifficultyInfo {
  level: DifficultyLevel
  label: 'Easy' | 'Medium' | 'Hard'
}

export function getDifficultyInfo(difficulty: number): DifficultyInfo {
  if (difficulty <= EASY_MAX_DIFFICULTY) {
    return { level: 'easy', label: 'Easy' }
  }
  if (difficulty <= MEDIUM_MAX_DIFFICULTY) {
    return { level: 'medium', label: 'Medium' }
  }
  return { level: 'hard', label: 'Hard' }
}
