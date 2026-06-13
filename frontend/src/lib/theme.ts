// lib/theme.ts — utilities for per-child colour theming.

/**
 * Returns an inline style object that sets --child-color for the given child.
 * Apply to the child's container element.
 *
 * Usage:
 *   <div style={childColorStyle(child.color)}>...</div>
 */
export function childColorStyle(color: string): React.CSSProperties {
  return { '--child-color': color } as React.CSSProperties
}

/**
 * Returns a hex colour with reduced opacity as an rgba string.
 * Useful for translucent backgrounds.
 */
export function childColorAlpha(color: string, alpha: number): string {
  const hex = color.replace('#', '')
  const r = parseInt(hex.slice(0, 2), 16)
  const g = parseInt(hex.slice(2, 4), 16)
  const b = parseInt(hex.slice(4, 6), 16)
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}
