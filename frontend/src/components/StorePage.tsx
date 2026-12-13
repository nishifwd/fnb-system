import { useEffect, useMemo, useRef, useState, type CSSProperties, type TouchEvent } from 'react'
import { api, type StoreItem, type Storefront } from '../api'
import { useChat, type Chat } from '../useChat'
import { usePublicBrand } from '../publicPage'
import { ChatComposer, ChatLog } from './ChatParts'
import '../store.css'

const currentYear = new Date().getFullYear()

/** White or near-black text, whichever reads better on the brand colour. */
function textOn(hex: string): string {
  const value = Number.parseInt(hex.replace('#', ''), 16)
  const [red, green, blue] = [(value >> 16) & 255, (value >> 8) & 255, value & 255]
  return (red * 299 + green * 587 + blue * 114) / 1000 > 150 ? '#14201a' : '#ffffff'
}

/** The one photo for the top of the page: a best seller with a picture if there is one, else any dish with a picture. */
function heroPhoto(store: Storefront): string | null {
  const withPhoto = store.menu.flatMap((category) => category.items).filter((item) => item.image_url)
  return (withPhoto.find((item) => store.best_sellers.includes(item.name)) ?? withPhoto[0])?.image_url ?? null
}

function money(currency: string, price: string): string {
  return `${currency} ${Number(price).toFixed(2)}`
}

type Page = { title: string, items: StoreItem[] } | null // null is the contents page

const wideQuery = '(min-width: 861px)'

/** Phones show one page at a time; wide screens show a two-page spread. */
function useSpread(): number {
  const [wide, setWide] = useState(() => window.matchMedia(wideQuery).matches)
  useEffect(() => {
    const query = window.matchMedia(wideQuery)
    const update = () => setWide(query.matches)
    query.addEventListener('change', update)
    return () => query.removeEventListener('change', update)
  }, [])
  return wide ? 2 : 1
}

function MenuPage({ store, page, number, onJump, pages }: { store: Storefront, page: Page, number: number, onJump: (index: number) => void, pages: Page[] }) {
  const bestSellers = store.best_sellers.slice(0, 3)
  return <section className="store-page" aria-label={page ? page.title : 'Contents'}>
    <h3>{page ? page.title : 'Contents'}</h3>
    {page === null
      ? <ol className="store-contents">{pages.slice(1).map((entry, index) => <li key={entry?.title}>
        <button type="button" onClick={() => onJump(index + 1)}><span>{entry?.title}</span><i aria-hidden="true" /><span>{index + 2}</span></button>
      </li>)}</ol>
      : <ul className="store-dishes">{page.items.map((item) => <li key={item.id}>
        {item.image_url && <img src={item.image_url} alt="" loading="lazy" />}
        <div>
          <div className="store-dish-line">
            <strong>{bestSellers.includes(item.name) && <span className="store-star" title="Best seller">★ </span>}{item.name}</strong>
            <i aria-hidden="true" />
            <span>{money(store.currency, item.price)}</span>
          </div>
          {item.description && <p>{item.description}</p>}
        </div>
      </li>)}</ul>}
    <span className="store-folio">{number}</span>
  </section>
}

/** The menu as a small book: a page for each category, a contents page first. Swipe, tap the arrows, or use the arrow keys. */
function MenuSection({ store }: { store: Storefront }) {
  const pages = useMemo<Page[]>(() => {
    const categories = store.menu.filter((category) => category.items.length > 0)
    return categories.length > 1 ? [null, ...categories.map(({ name, items }) => ({ title: name, items }))] : categories.map(({ name, items }) => ({ title: name, items }))
  }, [store.menu])
  const spread = useSpread()
  const [index, setIndex] = useState(0)
  const [direction, setDirection] = useState<'next' | 'back'>('next')
  const touch = useRef<{ x: number, y: number } | null>(null)
  const tabsRef = useRef<HTMLDivElement>(null)
  const start = Math.min(index - (index % spread), Math.max(0, pages.length - 1))
  const visible = pages.slice(start, start + spread)

  function go(target: number) {
    const next = Math.max(0, Math.min(pages.length - 1, target))
    if (next === start) return
    setDirection(next > start ? 'next' : 'back')
    setIndex(next)
    tabsRef.current?.querySelector('[aria-pressed="true"]')?.scrollIntoView({ inline: 'nearest', block: 'nearest' })
  }
  const turn = (by: number) => go(start + by * spread)

  function onTouchEnd(event: TouchEvent<HTMLDivElement>) {
    const from = touch.current
    touch.current = null
    if (!from) return
    const dx = event.changedTouches[0].clientX - from.x
    const dy = event.changedTouches[0].clientY - from.y
    if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy) * 1.5) turn(dx < 0 ? 1 : -1)
  }

  const label = visible.length === 2 ? `Pages ${start + 1}–${start + 2}` : `Page ${start + 1}`

  return <section id="menu" className="store-section store-menu">
    <h2>Menu</h2>
    {pages.length === 0
      ? <p className="store-empty">Our menu is being updated. Ask our assistant what is available today.</p>
      : <>
        <div className="store-tabs" ref={tabsRef} role="group" aria-label="Menu pages">
          {pages.map((page, i) => <button type="button" key={page?.title ?? 'contents'} aria-pressed={i >= start && i < start + spread} onClick={() => go(i)}>{page?.title ?? 'Contents'}</button>)}
        </div>
        <div className="store-book" tabIndex={0} aria-label="Menu book. Use the left and right arrow keys to turn pages."
          onKeyDown={(event) => { if (event.key === 'ArrowRight') turn(1); if (event.key === 'ArrowLeft') turn(-1) }}
          onTouchStart={(event) => { touch.current = { x: event.touches[0].clientX, y: event.touches[0].clientY } }}
          onTouchEnd={onTouchEnd}>
          <div className={`store-spread is-${direction}`} key={start}>
            {visible.map((page, i) => <MenuPage key={page?.title ?? 'contents'} store={store} page={page} number={start + i + 1} pages={pages} onJump={go} />)}
          </div>
        </div>
        <div className="store-turn">
          <button type="button" aria-label="Previous page" onClick={() => turn(-1)} disabled={start === 0}>← <span>Previous</span></button>
          <span aria-live="polite">{label} of {pages.length}</span>
          <button type="button" aria-label="Next page" onClick={() => turn(1)} disabled={start + spread >= pages.length}><span>Next</span> →</button>
        </div>
      </>}
  </section>
}

function ChatWidget({ chat, storeName, open, onOpen, onClose }: {
  chat: Chat, storeName: string, open: boolean, onOpen: () => void, onClose: () => void,
}) {
  const scrollerRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const onKey = (event: KeyboardEvent) => { if (event.key === 'Escape') onClose() }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open, onClose])

  return <>
    <div className={`store-dock${open ? ' is-hidden' : ''}`}>
      <button type="button" className="store-dock-button" onClick={onOpen}><span className="store-live-dot" />Chat with us</button>
    </div>
    {open && <div className="store-chat" role="dialog" aria-label={`Chat with ${storeName}`}>
      <header>
        <span className="store-chat-avatar" aria-hidden="true">{storeName.charAt(0)}</span>
        <div><strong>{storeName}</strong><small><span className="store-live-dot" />Assistant · replies in seconds</small></div>
        {chat.lines.length > 0 && <button type="button" className="store-chat-text" onClick={chat.newChat} disabled={chat.busy}>New chat</button>}
        <button type="button" className="store-chat-close" onClick={onClose} aria-label="Close chat">✕</button>
      </header>
      <div className="store-chat-body" ref={scrollerRef}>
        <ChatLog chat={chat} scroller={scrollerRef} assistantName={storeName} greeting={<div className="chat-bubble assistant">
          Hi! Ask me about our hours, menu, or halal status{chat.info?.bookings_enabled ? ', or let me book a table for you' : ''}. Boleh tanya dalam Bahasa Melayu juga.
        </div>} />
      </div>
      <ChatComposer chat={chat} className="inline" autoFocus />
    </div>}
  </>
}

export function StorePage() {
  const [store, setStore] = useState<Storefront | null>(null)
  const [failed, setFailed] = useState(false)
  const [chatOpen, setChatOpen] = useState(false)
  const chat = useChat(null)
  usePublicBrand(store?.brand_color)

  useEffect(() => {
    api.storefront().then((data) => {
      setStore(data)
      document.title = data.name
    }).catch(() => setFailed(true))
  }, [])

  function startBooking() {
    setChatOpen(true)
    if (!chat.busy) void chat.send('I want to book a table')
  }

  if (failed) {
    return <div className="store store-message"><h1>We could not load this page.</h1><p>Please refresh in a moment.</p></div>
  }
  if (!store) {
    return <div className="store store-loading" aria-busy="true"><span className="store-skeleton wide" /><span className="store-skeleton" /><span className="store-skeleton short" /></div>
  }

  const brandStyle = { '--brand': store.brand_color, '--on-brand': textOn(store.brand_color) } as CSSProperties
  const photo = heroPhoto(store)
  const phone = store.phone?.replace(/[^\d+]/g, '')

  return <div className="store" style={brandStyle}>
    <header className="store-nav">
      <a className="store-logo" href="#top">
        <img src={store.logo_url || '/cafe-logo.png'} alt="" />
        <strong>{store.name}</strong>
      </a>
      <nav aria-label="Store sections">
        <a href="#menu">Menu</a>
        <a href="#visit">Hours</a>
      </nav>
    </header>

    <main id="top">
      <section className={`store-hero${photo ? ' has-photo' : ''}`}>
        <div className="store-hero-copy">
          <h1 className="store-title">{store.name}</h1>
          <div className="store-status-row">
            {store.status_text && <p className={`store-status ${store.open_now ? 'is-open' : 'is-closed'}`}><span className="store-dot" />{store.status_text}</p>}
            {store.halal.label && <span className="store-chip">✓ {store.halal.label}</span>}
          </div>
          {store.about && <p className="store-about">{store.about}</p>}
          <div className="store-actions">
            <a className="store-button" href="#menu">View menu</a>
            {store.bookings_enabled && <button type="button" className="store-button ghost" onClick={startBooking}>Book a table</button>}
          </div>
        </div>
        {photo && <img className="store-hero-photo" src={photo} alt="" />}
      </section>

      <MenuSection store={store} />

      <section id="visit" className="store-section store-visit">
        <h2>Visit us</h2>
        <div className="store-visit-grid">
          <ul className="store-hours" aria-label="Opening hours">
            {store.hours.map((day) => <li key={day.day} className={day.day === store.today ? 'is-today' : ''}>
              <span>{day.label}{day.day === store.today && <em>Today</em>}</span>
              <span>{day.open && day.close ? `${day.open} – ${day.close}` : 'Closed'}</span>
            </li>)}
          </ul>
          <div className="store-contact">
            {store.address && <p className="store-address">{store.address}</p>}
            <div className="store-visit-links">
              {store.address && <a href={`https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(store.address)}`} target="_blank" rel="noreferrer">Directions ↗</a>}
              {phone && <a href={`tel:${phone}`}>Call {store.phone}</a>}
            </div>
            {store.halal.note && <p className="store-halal">{store.halal.note}</p>}
          </div>
        </div>
      </section>
    </main>

    <footer className="store-footer">
      <span>© {currentYear} {store.name}</span>
      <a href="/">Staff login</a>
    </footer>

    <ChatWidget chat={chat} storeName={store.name} open={chatOpen} onOpen={() => setChatOpen(true)} onClose={() => setChatOpen(false)} />
  </div>
}
