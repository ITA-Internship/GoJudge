const formatBytes = (n: number) => n.toLocaleString('en-US')

export interface EditorStatusBarProps {
  bytes: number
  maxBytes: number
  blank: boolean
}

export function EditorStatusBar({ bytes, maxBytes, blank }: EditorStatusBarProps) {
  const usedPercent = Math.min(100, (bytes / maxBytes) * 100)

  return (
    <p className="status-bar" aria-live="polite">
      <span className="size">
        Size: {formatBytes(bytes)} / {formatBytes(maxBytes)} bytes
        <span className="meter" aria-hidden="true">
          <span style={{ width: `${usedPercent}%` }} />
        </span>
      </span>
      <span className={blank ? 'pill pill-muted' : 'pill pill-ok'}>Blank: {blank ? 'yes' : 'no'}</span>
    </p>
  )
}
