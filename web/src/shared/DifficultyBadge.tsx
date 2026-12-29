import { getDifficultyInfo } from './difficulty'

export interface DifficultyBadgeProps {
  difficulty: number
}

export function DifficultyBadge({ difficulty }: DifficultyBadgeProps) {
  const info = getDifficultyInfo(difficulty)
  return <span className={`tag difficulty-badge difficulty-${info.level}`}>{info.label}</span>
}
