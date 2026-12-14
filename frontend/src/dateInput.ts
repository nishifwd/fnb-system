/** YYYY-MM-DD for a Date, in the browser's own clock (what <input type="date"> uses). */
export function toDateInput(date: Date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

/** Move a YYYY-MM-DD day forward or back. Noon avoids daylight-saving edges. */
export function shiftDay(value: string, days: number) {
  const date = new Date(`${value}T12:00:00`)
  date.setDate(date.getDate() + days)
  return toDateInput(date)
}

/** Number of calendar days from one YYYY-MM-DD day to another, counting both ends. */
export function daysBetween(start: string, end: string) {
  return Math.round((new Date(`${end}T12:00:00`).getTime() - new Date(`${start}T12:00:00`).getTime()) / 86400000) + 1
}

/** "21 Dec" or "21–23 Dec" for a leave range. */
export function rangeLabel(start: string, end: string) {
  const first = new Date(`${start}T12:00:00`)
  const last = new Date(`${end}T12:00:00`)
  const month = (date: Date) => date.toLocaleDateString([], { month: 'short' })
  if (start === end) return `${first.getDate()} ${month(first)}`
  return first.getMonth() === last.getMonth()
    ? `${first.getDate()}–${last.getDate()} ${month(last)}`
    : `${first.getDate()} ${month(first)} – ${last.getDate()} ${month(last)}`
}
