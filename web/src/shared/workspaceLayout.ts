export const EDITOR_MIN_WIDTH = 360
export const SPLITTER_WIDTH = 8

export interface WorkspaceMetrics {
  padLeft: number
  maxWidth: number
}

/**
 * Computes inner horizontal padding and maximum side-panel width so the editor
 * keeps at least EDITOR_MIN_WIDTH inside the workspace content box.
 */
export function getWorkspaceMetrics(el: HTMLElement | null, sideMinWidth: number): WorkspaceMetrics | null {
  if (!el) {
    return null
  }
  const style = window.getComputedStyle(el)
  const padLeft = Number.parseFloat(style.paddingLeft) || 0
  const padRight = Number.parseFloat(style.paddingRight) || 0
  const contentWidth = el.clientWidth - padLeft - padRight
  if (contentWidth <= 0) {
    return null
  }
  const maxWidth = Math.max(sideMinWidth, Math.floor(contentWidth - SPLITTER_WIDTH - EDITOR_MIN_WIDTH))
  return { padLeft, maxWidth }
}
