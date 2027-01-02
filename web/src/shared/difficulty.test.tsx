import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DifficultyBadge } from './DifficultyBadge'
import { getDifficultyInfo } from './difficulty'

describe('getDifficultyInfo', () => {
  it.each([
    [0, 'easy', 'Easy'],
    [800, 'easy', 'Easy'],
    [1299, 'easy', 'Easy'],
    [1300, 'easy', 'Easy'],
    [1301, 'medium', 'Medium'],
    [1400, 'medium', 'Medium'],
    [1700, 'medium', 'Medium'],
    [1999, 'medium', 'Medium'],
    [2000, 'medium', 'Medium'],
    [2001, 'hard', 'Hard'],
    [2100, 'hard', 'Hard'],
    [3500, 'hard', 'Hard'],
  ] as const)('maps rating %i to %s (%s)', (rating, level, label) => {
    expect(getDifficultyInfo(rating)).toEqual({ level, label })
  })
})

describe('DifficultyBadge', () => {
  it.each([
    [800, 'Easy', 'difficulty-easy'],
    [1500, 'Medium', 'difficulty-medium'],
    [2200, 'Hard', 'difficulty-hard'],
  ] as const)('renders rating %i as %s with class %s and no numeric tooltip', (rating, label, levelClass) => {
    render(<DifficultyBadge difficulty={rating} />)
    const badge = screen.getByText(label)
    expect(badge).toHaveClass('tag', 'difficulty-badge', levelClass)
    expect(badge).not.toHaveAttribute('title')
  })
})
