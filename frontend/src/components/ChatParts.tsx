import { useEffect, useRef, useState, useSyncExternalStore, type FormEvent, type KeyboardEvent, type ReactNode, type RefObject } from 'react'
import { motion, useReducedMotion } from 'motion/react'
import { CircleCheck, SendHorizontal, TriangleAlert } from 'lucide-react'
import type { ChatBooking } from '../api'
import type { Chat } from '../useChat'
import { focusRing, scrollBehavior } from '../publicPage'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { Textarea } from './uistacks/textarea'

function subscribeOnline(notify: () => void) {
  window.addEventListener('online', notify)
  window.addEventListener('offline', notify)
  return () => {
    window.removeEventListener('online', notify)
    window.removeEventListener('offline', notify)
  }
}

function useOnline(): boolean {
  return useSyncExternalStore(subscribeOnline, () => navigator.onLine, () => true)
}

export function ChatAvatar({ name, size = 'md' }: { name: string, size?: 'sm' | 'md' }) {
  return <span aria-hidden="true" className={`grid shrink-0 place-items-center rounded-full bg-select font-semibold text-[var(--primary-fg)] ${size === 'sm' ? 'size-7 text-[13px]' : 'size-10 text-base'}`}>
    {Array.from(name.trim())[0]?.toUpperCase() ?? 'R'}
  </span>
}

function BookingCard({ booking }: { booking: ChatBooking }) {
  const details = [
    ['Name', booking.customer_name],
    ['Date', booking.day],
    ['Time', booking.time],
    ['People', String(booking.party_size)],
  ]
  return <div className="mt-3 rounded-[14px] bg-success-soft p-3 text-fg" aria-label="Booking confirmed" role="group">
    <p className="flex items-center gap-1.5 text-[13px] font-semibold leading-5 text-success-text"><CircleCheck size={16} aria-hidden="true" />Booking confirmed</p>
    <p className="mt-1 break-all font-mono text-lg font-semibold leading-7 tracking-wide">{booking.reference}</p>
    <dl className="mt-2 grid grid-cols-2 gap-x-3 gap-y-2 text-sm">
      {details.map(([term, value]) => <div key={term} className="min-w-0">
        <dt className="text-xs leading-4 text-fg-muted">{term}</dt>
        <dd className="break-words font-medium leading-5">{value}</dd>
      </div>)}
    </dl>
    <p className="mt-2 text-xs leading-4 text-fg-muted">Keep this reference. You need it with your phone number to check or cancel the booking.</p>
  </div>
}

function AssistantRow({ name, showAvatar, animate, children }: { name: string, showAvatar: boolean, animate: boolean, children: ReactNode }) {
  const reduce = useReducedMotion()
  return <motion.div className="flex items-end gap-2" initial={animate && !reduce ? { opacity: 0, y: 6 } : false} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.2 }}>
    {showAvatar ? <ChatAvatar name={name} size="sm" /> : <span className="size-7 shrink-0" aria-hidden="true" />}
    {children}
  </motion.div>
}

const assistantBubble = 'min-w-0 max-w-[min(calc(100%-2.25rem),34rem)] rounded-[18px] rounded-bl-[6px] bg-surface px-3.5 py-2.5 text-[15px] leading-6 text-fg shadow-[var(--shadow-control)]'

/**
 * The messages, typing indicator and starter questions. Pass `scroller` when the log sits in its own scroll box.
 */
export function ChatLog({ chat, greeting, scroller, assistantName }: { chat: Chat, greeting: ReactNode, scroller?: RefObject<HTMLElement | null>, assistantName: string }) {
  const endRef = useRef<HTMLDivElement>(null)
  const restored = useRef(chat.lines.length)
  const reduce = useReducedMotion()

  useEffect(() => {
    const box = scroller?.current
    if (box) box.scrollTo({ top: box.scrollHeight, behavior: scrollBehavior() })
    else endRef.current?.scrollIntoView({ behavior: scrollBehavior(), block: 'end' })
  }, [chat.lines, chat.busy, scroller])

  return <>
    <div className="flex flex-col gap-2" role="log" aria-live="polite" aria-relevant="additions text" aria-label="Conversation">
      <AssistantRow name={assistantName} showAvatar animate={false}>
        <div className={assistantBubble}>{greeting}</div>
      </AssistantRow>
      {chat.lines.map((line, index) => {
        const animate = index >= restored.current
        if (line.role === 'user') {
          return <motion.div key={index} className="ml-auto min-w-0 max-w-[85%] whitespace-pre-wrap break-words rounded-[18px] rounded-br-[6px] bg-select px-3.5 py-2.5 text-[15px] leading-6 text-[var(--primary-fg)]"
            initial={animate && !reduce ? { opacity: 0, y: 6 } : false} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.2 }}>
            {line.text}
          </motion.div>
        }
        const showAvatar = chat.lines[index - 1]?.role !== 'assistant'
        return <AssistantRow key={index} name={assistantName} showAvatar={showAvatar} animate={animate}>
          <div className={line.failed ? `${assistantBubble} bg-danger-soft text-danger-text shadow-none` : assistantBubble}>
            {line.failed && <TriangleAlert size={16} className="mr-1.5 inline-block -translate-y-px align-middle" aria-hidden="true" />}
            {line.failed && <span className="sr-only">Problem: </span>}
            <span className="whitespace-pre-wrap break-words">{line.text}</span>
            {line.booking && <BookingCard booking={line.booking} />}
          </div>
        </AssistantRow>
      })}
      {chat.busy && <AssistantRow name={assistantName} showAvatar={chat.lines[chat.lines.length - 1]?.role !== 'assistant'} animate>
        <div className={`${assistantBubble} flex items-center gap-1.5`} role="status">
          <span className="flex shrink-0 items-center gap-1" aria-hidden="true">
            {[0, 150, 300].map((delay) => <span key={delay} className="size-2 rounded-full bg-fg-subtle motion-safe:animate-pulse" style={{ animationDelay: `${delay}ms` }} />)}
          </span>
          <span className="text-xs leading-4 text-fg-muted">Thinking… this can take a few seconds.</span>
        </div>
      </AssistantRow>}
      <div ref={endRef} />
    </div>
    {chat.lines.length === 0 && <div className="mt-4" role="group" aria-label="Quick questions">
      <p className="mb-2 text-[13px] font-medium leading-5 text-fg-muted">Try asking</p>
      <div className="flex flex-wrap gap-2">
        {chat.suggestions.map((suggestion) => <button type="button" key={suggestion} onClick={() => void chat.send(suggestion)} disabled={chat.busy}
          className={`min-h-11 max-w-full rounded-full bg-surface px-4 py-2 text-left text-sm font-medium leading-5 text-fg shadow-[var(--shadow-control)] transition-shadow hover:shadow-[var(--shadow-card)] disabled:opacity-50 ${focusRing}`}>
          {suggestion}
        </button>)}
      </div>
    </div>}
  </>
}

export function ChatComposer({ chat, className = '', autoFocus = false }: { chat: Chat, className?: string, autoFocus?: boolean }) {
  const [draft, setDraft] = useState('')
  const online = useOnline()

  function sendDraft() {
    if (chat.busy || !draft.trim()) return
    void chat.send(draft)
    setDraft('')
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    sendDraft()
  }

  function handleKey(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
      event.preventDefault()
      sendDraft()
    }
  }

  return <form className={`shrink-0 border-t border-border bg-surface pb-[max(12px,env(safe-area-inset-bottom))] pl-[max(12px,env(safe-area-inset-left))] pr-[max(12px,env(safe-area-inset-right))] pt-3 ${className}`} onSubmit={submit}>
    <div className="mx-auto w-full max-w-2xl">
      {!online && <AlertBanner variant="warning" title="You are offline" className="mb-3">Reconnect to send your message.</AlertBanner>}
      {chat.chatFull && <AlertBanner variant="warning" title="Message limit reached" className="mb-3">This chat is full. Start a new chat to keep asking questions.</AlertBanner>}
      <div className="flex items-end gap-2">
        <Textarea className="min-w-0 flex-1" variant="filled" minRows={1} maxRows={4} counter={false}
          value={draft} onChange={(event) => setDraft(event.target.value)} onKeyDown={handleKey} maxLength={500} autoFocus={autoFocus}
          style={{ fontSize: 16, lineHeight: '22px' }}
          placeholder={chat.chatFull ? 'Start a new chat to continue' : 'Type your question…'} aria-label="Your message" disabled={chat.chatFull} />
        {chat.chatFull
          ? <Button size="xl" onClick={chat.newChat}>New chat</Button>
          : <Button type="submit" size="xl" className="w-12 px-0!" aria-label="Send message" disabled={chat.busy || !draft.trim()} leadingIcon={<SendHorizontal />} />}
      </div>
    </div>
  </form>
}
