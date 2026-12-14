import { useEffect, useId, useRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { X } from 'lucide-react'
import { IconButton } from './uistacks/icon-button'

type SheetProps = {
  open: boolean
  title: string
  description?: string
  onClose: () => void
  children: ReactNode
  /** Sticky bar at the bottom, normally the save and cancel buttons. */
  footer?: ReactNode
  /** Focus the first field when opening. Turn off for panels that start with a summary, so a phone keyboard does not pop up. */
  focusField?: boolean
}

const focusable = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

/**
 * Slide-over panel in the UI Stacks style. The free UI Stacks set has no dialog, so this is
 * our own: it closes on Esc or a click outside, keeps focus inside, and gives focus back.
 */
export function Sheet({ open, title, description, onClose, children, footer, focusField = true }: SheetProps) {
  const titleId = useId()
  const panelRef = useRef<HTMLDivElement>(null)
  const reduce = useReducedMotion()
  const closeRef = useRef(onClose)
  useEffect(() => { closeRef.current = onClose }, [onClose])

  useEffect(() => {
    if (!open) return
    const previous = document.activeElement as HTMLElement | null
    const panel = panelRef.current
    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    // Focus the first field rather than the close button so people can start typing.
    const first = (focusField ? panel?.querySelector<HTMLElement>('input, textarea, select') : null) ?? panel?.querySelector<HTMLElement>(focusable)
    first?.focus({ preventScroll: true })

    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') { event.stopPropagation(); closeRef.current(); return }
      if (event.key !== 'Tab' || !panel) return
      const items = Array.from(panel.querySelectorAll<HTMLElement>(focusable)).filter((element) => element.offsetParent !== null)
      if (items.length === 0) return
      const start = items[0]
      const end = items[items.length - 1]
      if (event.shiftKey && document.activeElement === start) { event.preventDefault(); end.focus() }
      else if (!event.shiftKey && document.activeElement === end) { event.preventDefault(); start.focus() }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('keydown', onKeyDown)
      document.body.style.overflow = overflow
      previous?.focus?.({ preventScroll: true })
    }
  }, [open, focusField])

  return createPortal(
    <AnimatePresence>
      {open && (
        <div className="fixed inset-0 z-50 flex justify-end print:hidden">
          <motion.div
            className="absolute inset-0 bg-[var(--scrim)]"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: reduce ? 0 : 0.18 }}
            onClick={onClose}
            aria-hidden="true"
          />
          <motion.div
            ref={panelRef}
            role="dialog"
            aria-modal="true"
            aria-labelledby={titleId}
            className="relative flex h-full w-full flex-col bg-surface text-fg shadow-[var(--shadow-overlay)] sm:max-w-[500px] sm:rounded-l-[24px]"
            initial={{ x: reduce ? 0 : 48, opacity: 0 }}
            animate={{ x: 0, opacity: 1 }}
            exit={{ x: reduce ? 0 : 48, opacity: 0 }}
            transition={{ type: 'spring', stiffness: 420, damping: 38 }}
          >
            <header className="flex items-start justify-between gap-4 border-b border-border px-5 py-4 pt-[max(16px,env(safe-area-inset-top))] sm:px-6">
              <div className="min-w-0">
                <h2 id={titleId} className="text-lg font-semibold leading-6 tracking-[-0.01em]">{title}</h2>
                {description && <p className="mt-0.5 text-[13px] leading-5 text-fg-muted">{description}</p>}
              </div>
              <IconButton aria-label="Close panel" variant="ghost" onClick={onClose}><X /></IconButton>
            </header>
            <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-5 sm:px-6">{children}</div>
            {footer && <footer className="flex items-center justify-end gap-2 border-t border-border bg-surface px-5 py-3 pb-[max(12px,env(safe-area-inset-bottom))] sm:rounded-bl-[24px] sm:px-6">{footer}</footer>}
          </motion.div>
        </div>
      )}
    </AnimatePresence>,
    document.body,
  )
}
