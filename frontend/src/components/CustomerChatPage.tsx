import { useRef } from 'react'
import { ArrowLeft, Phone, SquarePen, Store } from 'lucide-react'
import { useChat } from '../useChat'
import { focusRing, usePublicBrand } from '../publicPage'
import { ChatAvatar, ChatComposer, ChatLog } from './ChatParts'
import { IconButton } from './uistacks/icon-button'

const headerLink = `inline-flex h-11 min-w-11 shrink-0 items-center justify-center gap-1.5 rounded-full px-3 text-sm font-medium text-fg hover:bg-subtle ${focusRing}`

export function CustomerChatPage({ tableToken }: { tableToken: string | null }) {
  const chat = useChat(tableToken)
  const { info } = chat
  const scrollerRef = useRef<HTMLElement>(null)
  usePublicBrand(info?.brand_color)

  const name = info?.business_name ?? 'Customer help'
  const restaurant = info?.business_name ?? 'restaurant'
  const phone = info?.phone?.replace(/[^\d+]/g, '')

  return <div className="flex h-dvh min-h-0 flex-col overflow-x-clip bg-canvas font-sans text-fg">
    <header className="shrink-0 border-b border-border bg-surface pb-2 pl-[max(12px,env(safe-area-inset-left))] pr-[max(12px,env(safe-area-inset-right))] pt-[max(8px,env(safe-area-inset-top))]">
      <div className="mx-auto flex w-full max-w-2xl items-center gap-2.5">
        <ChatAvatar name={info?.business_name ?? 'R'} />
        <div className="min-w-0 flex-1">
          <h1 className="truncate text-base font-semibold leading-5">{name}</h1>
          <p className="truncate text-[13px] leading-5 text-fg-muted">Ask about hours, menu, halal status{info?.bookings_enabled ? ', or book a table' : ''}</p>
        </div>
        {tableToken
          ? <a className={headerLink} href={`/order/${encodeURIComponent(tableToken)}`} aria-label="Back to menu"><ArrowLeft size={18} aria-hidden="true" /><span className="hidden min-[400px]:inline">Back to menu</span></a>
          : <a className={headerLink} href="/store" aria-label="Store page"><Store size={18} aria-hidden="true" /><span className="hidden min-[400px]:inline">Store page</span></a>}
        {chat.lines.length > 0 && <IconButton aria-label="New chat" size="lg" className="size-11!" onClick={chat.newChat} disabled={chat.busy}><SquarePen /></IconButton>}
      </div>
    </header>
    <main ref={scrollerRef} tabIndex={0} aria-label="Chat messages" className="min-h-0 flex-1 overflow-y-auto overscroll-contain pb-4 pl-[max(12px,env(safe-area-inset-left))] pr-[max(12px,env(safe-area-inset-right))] pt-4 outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-[var(--select)]">
      <div className="mx-auto w-full max-w-2xl">
        <ChatLog chat={chat} scroller={scrollerRef} assistantName={name} greeting={<>
          Hi! I am the {restaurant} assistant. Ask me anything about our opening hours, menu, or halal status{info?.bookings_enabled ? ', or let me book a table for you' : ''}. Boleh tanya dalam Bahasa Melayu juga.
        </>} />
        {info?.phone && <p className="mt-6 flex flex-wrap items-center justify-center gap-x-1.5 text-center text-[13px] leading-5 text-fg-muted">
          <Phone size={14} aria-hidden="true" />Prefer to talk to someone?
          <a className={`inline-flex min-h-11 items-center rounded-md font-medium text-select-text underline underline-offset-2 ${focusRing}`} href={`tel:${phone}`}>Call {info.phone}</a>
        </p>}
      </div>
    </main>
    <ChatComposer chat={chat} />
  </div>
}
