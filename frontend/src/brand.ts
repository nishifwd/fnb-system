import type { CSSProperties } from 'react'

export function brandStyle(color: string): CSSProperties {
  const channel = (start: number) => {
    const value = parseInt(color.slice(start, start + 2), 16) / 255
    return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4
  }
  const luminance = 0.2126 * channel(1) + 0.7152 * channel(3) + 0.0722 * channel(5)

  return {
    '--brand-color': color,
    '--brand-foreground': luminance > 0.179 ? '#000000' : '#ffffff',
  } as CSSProperties
}
