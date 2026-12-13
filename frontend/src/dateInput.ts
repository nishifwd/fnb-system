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
