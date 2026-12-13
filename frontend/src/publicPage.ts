import { useEffect } from 'react'
import { brandStyle } from './brand'

/** Applies the business brand colour to <html> so the UI Stacks accent follows it on the public pages. */
export function usePublicBrand(color: string | undefined) {
  useEffect(() => {
    if (!color || !/^#[0-9a-f]{6}$/i.test(color)) return
    const root = document.documentElement
    const vars = brandStyle(color) as Record<string, string>
    for (const [name, value] of Object.entries(vars)) root.style.setProperty(name, value)
    return () => { for (const name of Object.keys(vars)) root.style.removeProperty(name) }
  }, [color])
}

export function scrollBehavior(): ScrollBehavior {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'
}

export const focusRing = 'outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--bg)]'
