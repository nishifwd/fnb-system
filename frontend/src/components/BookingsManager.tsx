import { useEffect, useState, type FormEvent } from 'react'
import { Armchair, CalendarPlus, ChevronLeft, ChevronRight, Phone, RefreshCw, UserX, Users } from 'lucide-react'
import { api, type Reservation, type ReservationInput, type ReservationStatus, tableName } from '../api'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge, type BadgeTone } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { Skeleton } from './uistacks/skeleton'
import { card, pageLead, pageTitle } from './ui'

function formatDay(date: Date): string {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

function localDate(offsetDays = 0): string {
  const date = new Date()
  date.setDate(date.getDate() + offsetDays)
  return formatDay(date)
}

function shiftDay(day: string, offsetDays: number): string {
  const [year, month, dayOfMonth] = day.split('-').map(Number)
  return formatDay(new Date(year, month - 1, dayOfMonth + offsetDays))
}

function dayHeading(day: string): string {
  const [year, month, dayOfMonth] = day.split('-').map(Number)
  const label = new Date(year, month - 1, dayOfMonth).toLocaleDateString(undefined, { weekday: 'long', day: 'numeric', month: 'long' })
  return day === localDate() ? `Today, ${label}` : label
}

const statuses: Record<ReservationStatus, { label: string, tone: BadgeTone }> = {
  confirmed: { label: 'Confirmed', tone: 'accent' },
  seated: { label: 'Seated', tone: 'success' },
  cancelled: { label: 'Cancelled', tone: 'neutral' },
  no_show: { label: 'No-show', tone: 'danger' },
}

const pad = (value: number) => String(value).padStart(2, '0')
const clockTime = (moment: Date) => `${pad(moment.getHours())}:${pad(moment.getMinutes())}`

/** The next half hour, so a booking made now never starts in the past. Late at night it keeps the evening default. */
function nextSlot(): string {
  const now = new Date()
  const slot = new Date(now.getTime() + 30 * 60000)
  slot.setMinutes(slot.getMinutes() < 30 ? 30 : 60, 0, 0)
  return slot.getDate() === now.getDate() ? clockTime(slot) : '19:00'
}

const newForm = (date = localDate()): ReservationInput => ({ customer_name: '', phone: '', party_size: 2, date, time: '19:00', note: null })

export function BookingsManager() {
  const [date, setDate] = useState(localDate())
  const [reservations, setReservations] = useState<Reservation[]>([])
  const [form, setForm] = useState<ReservationInput>(newForm)
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [formError, setFormError] = useState('')
  const [message, setMessage] = useState('')

  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    let active = true
    void api.reservations(date).then((result) => {
      if (!active) return
      setReservations(result.reservations)
      setError('')
    }).catch((caught) => {
      if (active) setError(caught instanceof Error ? caught.message : 'Could not load bookings.')
    }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [date, reloadKey])

  function showDate(day: string) {
    if (day === date) return
    setLoading(true)
    setDate(day)
  }

  function reload() {
    setLoading(true)
    setReloadKey((key) => key + 1)
  }

  function openForm() {
    const today = localDate()
    const chosen = date >= today ? date : today
    setForm((current) => ({ ...current, date: chosen, time: chosen === today && current.time <= clockTime(new Date()) ? nextSlot() : current.time }))
    setFormError('')
    setMessage('')
    setOpen(true)
  }

  function closeForm() {
    if (busy) return
    setOpen(false)
    setFormError('')
  }

  async function create(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setFormError('')
    setMessage('')
    try {
      const created = await api.createReservation({ ...form, customer_name: form.customer_name.trim(), phone: form.phone.trim(), note: form.note?.trim() || null })
      setMessage(`Booked ${created.customer_name} at ${created.time} on ${created.table_label ? tableName(created.table_label) : 'a table'}. Reference ${created.reference}.`)
      setForm({ ...form, customer_name: '', phone: '', note: null })
      setOpen(false)
      if (created.date === date) reload()
      else showDate(created.date)
    } catch (caught) {
      setFormError(caught instanceof Error ? caught.message : 'Could not create the booking.')
    } finally { setBusy(false) }
  }

  async function setStatus(reservation: Reservation, status: Exclude<ReservationStatus, 'confirmed'>) {
    if (status === 'cancelled' && !window.confirm(`Cancel ${reservation.customer_name}'s booking at ${reservation.time}? The table will be released.`)) return
    setBusy(true)
    setError('')
    try {
      const updated = await api.updateReservationStatus(reservation.id, status)
      setReservations((current) => current.map((entry) => entry.id === updated.id ? updated : entry))
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not update the booking.')
    } finally { setBusy(false) }
  }

  const activeGuests = reservations.filter((entry) => entry.status === 'confirmed' || entry.status === 'seated').reduce((sum, entry) => sum + entry.party_size, 0)

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="min-w-0">
          <p className="text-[13px] text-fg-muted">Service</p>
          <h1 className={pageTitle}>Bookings</h1>
          <p className={pageLead}>Table bookings from staff and the customer chat assistant. Each booking holds a table for 90 minutes.</p>
        </div>
        <Button leadingIcon={<CalendarPlus />} onClick={openForm}>Add booking</Button>
      </header>

      {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}
      {error && <AlertBanner variant="danger" title="Something went wrong" action={{ label: 'Try again', onClick: reload }}>{error}</AlertBanner>}

      <section className={`${card} overflow-hidden`} aria-label="Bookings for the day">
        <div className="flex flex-wrap items-center gap-3 border-b border-border px-4 py-3 sm:px-5">
          <div className="min-w-0 flex-1 basis-48">
            <h2 className="truncate text-sm font-semibold">{dayHeading(date)}</h2>
            <p className="text-[13px] text-fg-muted" aria-live="polite">{loading ? 'Loading…' : `${reservations.length} ${reservations.length === 1 ? 'booking' : 'bookings'} · ${activeGuests} ${activeGuests === 1 ? 'guest' : 'guests'}`}</p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Button size="sm" variant="outline" onClick={() => showDate(localDate())}>Today</Button>
            <IconButton aria-label="Previous day" variant="ghost" size="sm" onClick={() => showDate(shiftDay(date, -1))}><ChevronLeft /></IconButton>
            <div className="w-40"><Input size="sm" type="date" aria-label="Booking date" value={date} onValueChange={(day) => day && showDate(day)} /></div>
            <IconButton aria-label="Next day" variant="ghost" size="sm" onClick={() => showDate(shiftDay(date, 1))}><ChevronRight /></IconButton>
            <IconButton aria-label="Refresh bookings" variant="ghost" size="sm" disabled={loading} onClick={reload}><RefreshCw /></IconButton>
          </div>
        </div>

        {loading
          ? <div className="grid gap-3 p-5" role="status" aria-label="Loading bookings">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={72} radius={14} />)}</div>
          : reservations.length === 0
            ? !error && <EmptyState className="mx-auto px-4 py-10" size="sm" variant="first-use" title="No bookings on this day" description="Bookings you add here, and ones made through the chat assistant, will show up in time order." primaryAction={{ label: 'Add booking', icon: <CalendarPlus />, onClick: openForm }} />
            : <ul className="divide-y divide-border">
              {reservations.map((entry) => {
                const status = statuses[entry.status]
                const inactive = entry.status === 'cancelled' || entry.status === 'no_show'
                return (
                  <li key={entry.id} className="flex items-start gap-3 px-4 py-3 sm:gap-4 sm:px-5">
                    <p className={`w-14 flex-none pt-0.5 text-lg font-semibold leading-6 tabular-nums ${inactive ? 'text-fg-muted' : ''}`}>{entry.time}</p>
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <p className={`min-w-0 break-words text-sm font-medium ${entry.status === 'cancelled' ? 'text-fg-muted line-through' : ''}`}>{entry.customer_name}</p>
                        <Badge tone={status.tone}>{status.label}</Badge>
                      </div>
                      <p className="mt-0.5 flex flex-wrap items-center gap-x-3 gap-y-0.5 text-[13px] leading-5 text-fg-muted">
                        <span className="inline-flex items-center gap-1"><Users className="size-3.5" aria-hidden="true" />{entry.party_size} {entry.party_size === 1 ? 'person' : 'people'}</span>
                        <span>{tableName(entry.table_label ?? '—')}</span>
                        <span className="inline-flex min-w-0 items-center gap-1"><Phone className="size-3.5 flex-none" aria-hidden="true" /><span className="break-all">{entry.phone}</span></span>
                      </p>
                      <p className="mt-0.5 break-words text-[13px] leading-5 text-fg-muted">Ref {entry.reference} · {entry.source === 'chatbot' ? 'Chat assistant' : 'Staff'}{entry.note && ` · ${entry.note}`}</p>
                      {entry.status === 'confirmed' && (
                        <div className="mt-2 flex flex-wrap gap-2">
                          <Button size="sm" variant="outline" leadingIcon={<Armchair />} disabled={busy} onClick={() => void setStatus(entry, 'seated')}>Seated</Button>
                          <Button size="sm" variant="outline" leadingIcon={<UserX />} disabled={busy} onClick={() => void setStatus(entry, 'no_show')}>No-show</Button>
                          <Button size="sm" variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void setStatus(entry, 'cancelled')}>Cancel booking</Button>
                        </div>
                      )}
                    </div>
                  </li>
                )
              })}
            </ul>}
      </section>

      <Sheet
        open={open}
        title="Add booking"
        description="A table is held for 90 minutes from the booking time."
        onClose={closeForm}
        footer={<>
          <Button type="button" variant="ghost" disabled={busy} onClick={closeForm}>Cancel</Button>
          <Button type="submit" form="booking-form" loading={busy}>Book table</Button>
        </>}
      >
        {formError && <AlertBanner variant="danger" title="Could not create the booking" className="mb-4">{formError}</AlertBanner>}
        <form id="booking-form" className="grid gap-5" onSubmit={(event) => void create(event)}>
          <Input label="Name" value={form.customer_name} onValueChange={(customer_name) => setForm({ ...form, customer_name })} required maxLength={100} placeholder="e.g. Aina Rahman" autoComplete="off" />
          <Input label="Phone" type="tel" value={form.phone} onValueChange={(phone) => setForm({ ...form, phone })} required maxLength={20} placeholder="012-345 6789" autoComplete="off" />
          <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
            <Input label="Date" type="date" value={form.date} min={localDate()} onValueChange={(day) => setForm({ ...form, date: day })} required />
            <Input label="Time" type="time" value={form.time} step={900} onValueChange={(time) => setForm({ ...form, time })} required />
          </div>
          <Input label="People" type="number" inputMode="numeric" min={1} max={50} value={form.party_size} onValueChange={(size) => setForm({ ...form, party_size: Number(size) })} required />
          <Input label="Note (optional)" value={form.note ?? ''} onValueChange={(note) => setForm({ ...form, note })} maxLength={500} placeholder="Baby chair, birthday…" hint="Shown to staff on the booking." />
        </form>
      </Sheet>
    </div>
  )
}
