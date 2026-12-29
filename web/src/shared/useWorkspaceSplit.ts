import { useCallback, useEffect, useRef, useState, type CSSProperties, type HTMLAttributes, type RefObject } from 'react'
import { getWorkspaceMetrics } from './workspaceLayout'

const RESIZE_STEP = 24

export interface UseWorkspaceSplitOptions {
  defaultSideWidth: number
  sideMinWidth: number
}

export interface UseWorkspaceSplitResult {
  workspaceRef: RefObject<HTMLElement | null>
  workspaceStyle: CSSProperties
  resizing: boolean
  splitterProps: HTMLAttributes<HTMLDivElement>
}

export function useWorkspaceSplit({ defaultSideWidth, sideMinWidth }: UseWorkspaceSplitOptions): UseWorkspaceSplitResult {
  const workspaceRef = useRef<HTMLElement>(null)
  const [sideWidth, setSideWidth] = useState(defaultSideWidth)
  const [maxSideWidth, setMaxSideWidth] = useState(defaultSideWidth)
  const [resizing, setResizing] = useState(false)

  const resizeTo = useCallback(
    (width: number) => {
      const metrics = getWorkspaceMetrics(workspaceRef.current, sideMinWidth)
      if (!metrics) {
        return
      }
      setMaxSideWidth(metrics.maxWidth)
      setSideWidth(Math.round(Math.max(sideMinWidth, Math.min(width, metrics.maxWidth))))
    },
    [sideMinWidth],
  )

  useEffect(() => {
    const el = workspaceRef.current
    if (!el) {
      return
    }

    const syncWidth = () => {
      const metrics = getWorkspaceMetrics(el, sideMinWidth)
      if (!metrics) {
        return
      }
      setMaxSideWidth(metrics.maxWidth)
      setSideWidth((prev) => Math.max(sideMinWidth, Math.min(prev, metrics.maxWidth)))
    }

    syncWidth()

    if (typeof ResizeObserver === 'undefined') {
      return
    }
    const observer = new ResizeObserver(syncWidth)
    observer.observe(el)
    return () => observer.disconnect()
  }, [sideMinWidth])

  const splitterProps: HTMLAttributes<HTMLDivElement> = {
    className: 'splitter',
    role: 'separator',
    'aria-orientation': 'vertical',
    'aria-label': 'Resize panels',
    'aria-valuemin': sideMinWidth,
    'aria-valuemax': Math.max(maxSideWidth, sideWidth),
    'aria-valuenow': sideWidth,
    tabIndex: 0,
    onPointerDown: (e) => {
      e.currentTarget.setPointerCapture(e.pointerId)
      setResizing(true)
    },
    onPointerMove: (e) => {
      if (e.currentTarget.hasPointerCapture(e.pointerId)) {
        const el = workspaceRef.current
        const metrics = getWorkspaceMetrics(el, sideMinWidth)
        if (el && metrics) {
          resizeTo(e.clientX - el.getBoundingClientRect().left - metrics.padLeft)
        }
      }
    },
    onPointerUp: () => setResizing(false),
    onPointerCancel: () => setResizing(false),
    onKeyDown: (e) => {
      if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
        e.preventDefault()
        resizeTo(sideWidth + (e.key === 'ArrowLeft' ? -RESIZE_STEP : RESIZE_STEP))
      }
    },
  }

  return {
    workspaceRef,
    workspaceStyle: { '--side-width': `${sideWidth}px` } as CSSProperties,
    resizing,
    splitterProps,
  }
}
