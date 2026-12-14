import { useState } from 'react'
import { tableName } from '../api'
import type { FloorLayout, FloorArea, ServiceTable } from '../api'
import { isPlaced, sortTables } from '../tables'
import { OrientationMarker } from './TableFloorParts'
import { glyphRadius, glyphSurface, tableFootprint } from '../tableFloor'
import { Badge } from './uistacks/badge'
import { Tabs } from './uistacks/tabs'

type View = 'grid' | 'floor'
const storageKey = 'fnb.tableView'

type Props = {
  tables: ServiceTable[]
  areas: FloorArea[]
  layout: FloorLayout
  selectedId: number | null
  onSelect: (id: number) => void
}

function savedView(): View {
  try { return localStorage.getItem(storageKey) === 'floor' ? 'floor' : 'grid' } catch { return 'grid' }
}

/**
 * One way to choose a table, two ways to look at it. Both views list the same tables and select the same
 * one. The grid is the default; the floor plan is offered once at least one table has been placed on it.
 * Each device remembers the view it used last.
 */
export function TablePicker({ tables, areas, layout, selectedId, onSelect }: Props) {
  const [preferred, setPreferred] = useState<View>(savedView)
  const hasPlan = areas.length > 0 && tables.some(isPlaced)
  const view: View = hasPlan ? preferred : 'grid'
  const sorted = sortTables(tables)

  function choose(next: string) {
    setPreferred(next as View)
    try { localStorage.setItem(storageKey, next) } catch { /* private mode: the choice just lasts for this visit */ }
  }

  function tableButton(table: ServiceTable) {
    const occupied = table.visit !== null
    const selected = selectedId === table.id
    return (
      <button
        key={table.id}
        type="button"
        aria-pressed={selected}
        aria-label={`Select ${tableName(table.label)}, ${table.capacity} seats, ${occupied ? 'occupied' : 'free'}`}
        onClick={() => onSelect(table.id)}
        className={`flex min-h-[88px] flex-col justify-between rounded-[16px] p-3 text-left outline-none transition-shadow focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 ${selected ? 'bg-select-soft shadow-[0_0_0_2px_var(--select)]' : 'bg-surface shadow-[var(--shadow-control)] hover:shadow-[var(--shadow-card)]'}`}
      >
        <span className="text-lg font-semibold leading-6 tracking-[-0.01em] text-fg">{table.label}</span>
        <span className="flex w-full items-center justify-between gap-2 text-xs text-fg-muted">
          <Badge size="sm" tone={occupied ? 'warning' : 'success'} dot>{occupied ? 'Occupied' : 'Free'}</Badge>
          <span>{table.capacity} seats</span>
        </span>
      </button>
    )
  }

  const unplaced = sorted.filter((table) => !isPlaced(table))

  return (
    <div className="grid gap-4">
      {hasPlan && (
        <Tabs
          label="How to choose a table"
          variant="pill"
          size="sm"
          items={[{ value: 'grid', label: 'Tables' }, { value: 'floor', label: 'Floor plan' }]}
          value={view}
          onValueChange={choose}
        />
      )}

      {view === 'grid' && (
        <div className="grid grid-cols-[repeat(auto-fill,minmax(8.5rem,1fr))] gap-3" role="group" aria-label="Tables">
          {sorted.map(tableButton)}
        </div>
      )}

      {view === 'floor' && <>
        <div className="min-w-0 max-w-full overflow-x-auto overscroll-x-contain rounded-[16px]">
          <div
            aria-label="Restaurant floor plan"
            className="relative h-[520px] min-w-[560px] overflow-hidden rounded-[16px] border border-border bg-subtle"
            style={{
              backgroundImage: 'linear-gradient(color-mix(in srgb, var(--fg) 7%, transparent) 1px, transparent 1px), linear-gradient(90deg, color-mix(in srgb, var(--fg) 7%, transparent) 1px, transparent 1px)',
              backgroundSize: '24px 24px',
            }}
          >
            {areas.map((area) => (
              <div
                key={area.id}
                className="absolute box-border min-h-[10%] min-w-[10%] rounded-[12px] border-2 border-dashed border-[color-mix(in_srgb,var(--select)_35%,transparent)] bg-[color-mix(in_srgb,var(--select)_4%,transparent)]"
                style={{ left: `${area.position_x}%`, top: `${area.position_y}%`, width: `${area.width}%`, height: `${area.height}%` }}
              >
                <span className="pointer-events-none absolute left-2 top-2 z-[2] max-w-[calc(100%-20px)] truncate rounded-full bg-surface px-2.5 py-1 text-[11px] font-bold leading-4 text-fg shadow-[var(--shadow-control)]">{area.name}</span>
                {tables.filter((table) => table.floor_area_id === area.id).map((table) => {
                  const size = tableFootprint(table.shape, table.rotation)
                  const selected = selectedId === table.id
                  return (
                    <button
                      key={table.id}
                      type="button"
                      aria-pressed={selected}
                      aria-label={`Select ${tableName(table.label)}, ${table.capacity} seats in ${area.name}, ${table.visit ? 'occupied' : 'free'}`}
                      onClick={() => onSelect(table.id)}
                      className={`absolute box-border flex cursor-pointer select-none flex-col items-center justify-center border-2 text-[12px] font-bold shadow-[0_2px_6px_#314e3524] outline-none transition-colors focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 ${glyphRadius[table.shape]} ${glyphSurface(selected)}`}
                      style={{ width: size.width, height: size.height, left: `min(${table.position_x}%, calc(100% - ${size.width}px))`, top: `min(${table.position_y}%, calc(100% - ${size.height}px))` }}
                    >
                      <OrientationMarker rotation={table.rotation} selected={selected} />
                      <strong className="max-w-full truncate px-1 text-[11px]">{table.label}</strong>
                      <small className="text-[9px]">{table.visit ? 'Occupied' : 'Free'}</small>
                    </button>
                  )
                })}
              </div>
            ))}
            <span
              className="absolute z-[4] box-border grid h-[30px] w-[90px] -translate-x-1/2 -translate-y-1/2 place-items-center whitespace-nowrap rounded-full bg-select-soft text-[10px] font-extrabold tracking-[0.1em] text-select-text shadow-[0_0_0_1px_color-mix(in_srgb,var(--select)_45%,transparent)]"
              style={{ left: `clamp(45px, ${layout.entrance_x}%, calc(100% - 45px))`, top: `clamp(15px, ${layout.entrance_y}%, calc(100% - 15px))` }}
            >ENTRANCE</span>
          </div>
        </div>
        {unplaced.length > 0 && (
          <div>
            <p className="mb-2 text-[13px] font-medium text-fg">Not on the floor plan</p>
            <div className="grid grid-cols-[repeat(auto-fill,minmax(8.5rem,1fr))] gap-3">{unplaced.map(tableButton)}</div>
          </div>
        )}
      </>}
    </div>
  )
}
