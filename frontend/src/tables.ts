import type { DiningTable } from './api'

/** "Table 2" before "Table 10". The server sorts labels as plain text, so the UI re-sorts. */
export function sortTables<T extends Pick<DiningTable, 'label'>>(tables: T[]): T[] {
  return [...tables].sort((first, second) => first.label.localeCompare(second.label, undefined, { numeric: true, sensitivity: 'base' }))
}

export const isPlaced = (table: Pick<DiningTable, 'floor_area_id'>): boolean => table.floor_area_id !== null

/** The labels a batch would create: it continues after the highest "<prefix> <number>" and skips labels in use. */
export function previewBatchLabels(existing: string[], prefix: string, count: number): string[] {
  const name = prefix.trim() || 'Table'
  const pattern = new RegExp(`^${name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')} (\\d+)$`)
  let next = 1 + existing.reduce((highest, label) => Math.max(highest, Number(pattern.exec(label)?.[1] ?? 0)), 0)
  const used = new Set(existing)
  const labels: string[] = []
  while (labels.length < count) {
    const label = `${name} ${next++}`
    if (!used.has(label)) { used.add(label); labels.push(label) }
  }
  return labels
}
