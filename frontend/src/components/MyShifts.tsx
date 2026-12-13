import { useEffect, useState } from 'react'
import { api, type MyShifts as MyShiftsData } from '../api'
import { shiftDay, toDateInput } from '../dateInput'
import { EmptyState } from './uistacks/empty-state'
import { Skeleton } from './uistacks/skeleton'
import { AlertBanner } from './uistacks/alert-banner'
import { card, pageLead, pageTitle } from './ui'

function dayName(day: string) {
  const today = toDateInput(new Date())
  if (day === today) return 'Today'
  if (day === shiftDay(today, 1)) return 'Tomorrow'
  return new Date(`${day}T12:00:00`).toLocaleDateString([], { weekday: 'long', day: 'numeric', month: 'short' })
}

/** The signed-in person's own published shifts for the next four weeks. */
export function MyShifts() {
  const [data, setData] = useState<MyShiftsData | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    void api.myShifts().then(setData).catch((caught) => setError(caught instanceof Error ? caught.message : 'Could not load your shifts.'))
  }, [])

  const days = data ? [...new Set(data.shifts.map((shift) => shift.work_date))] : []

  return <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
    <header>
      <p className="text-[13px] text-fg-muted">Your schedule</p>
      <h1 className={pageTitle}>My shifts</h1>
      <p className={pageLead}>{data?.name ? `${data.name}, here is when you are working over the next four weeks.` : 'When you are working over the next four weeks.'}</p>
    </header>
    {error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
    {!data && !error && <div className="grid gap-3" role="status" aria-label="Loading your shifts">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={64} radius={16} />)}</div>}
    {data && !data.linked && <div className={`${card} grid place-items-center p-6`}>
      <EmptyState size="sm" variant="first-use" title="Your login is not linked to an employee yet" description="Ask the owner to link it in HR, then your shifts will show here." />
    </div>}
    {data?.linked && days.length === 0 && <div className={`${card} grid place-items-center p-6`}>
      <EmptyState size="sm" variant="first-use" title="No shifts published yet" description="When your manager publishes the roster, your shifts will appear here." />
    </div>}
    {days.length > 0 && <ul className="grid gap-3">
      {days.map((day) => <li key={day} className={`${card} grid gap-2 p-4`}>
        <h2 className="text-sm font-semibold">{dayName(day)}</h2>
        <ul className="grid gap-2">
          {data!.shifts.filter((shift) => shift.work_date === day).map((shift) => <li key={shift.id} className="flex items-baseline justify-between gap-3 rounded-xl bg-subtle px-3 py-2.5">
            <strong className="text-base font-semibold tabular-nums">{shift.start_time}–{shift.end_time}</strong>
            {shift.note && <span className="min-w-0 truncate text-[13px] text-fg-muted">{shift.note}</span>}
          </li>)}
        </ul>
      </li>)}
    </ul>}
  </div>
}
