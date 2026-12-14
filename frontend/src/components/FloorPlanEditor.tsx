import { useRef, useState, type FormEvent, type PointerEvent } from 'react'
import { ArrowDownRight, LayoutGrid, Pencil, Plus, QrCode, RotateCw, Trash2 } from 'lucide-react'
import { tableName, type DiningTable, type FloorArea, type FloorLayout } from '../api'
import { isPlaced, sortTables } from '../tables'
import { OrientationMarker } from './TableFloorParts'
import { areaBounds, glyphRadius, glyphSurface, seatsLabel, tableFootprint, type Bounds } from '../tableFloor'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { Tabs } from './uistacks/tabs'
import { card } from './ui'

type Position = { id: number, x: number, y: number }
export type EntrancePosition = { x: string, y: string }

type Props = {
  areas: FloorArea[]
  layout: FloorLayout
  tables: DiningTable[]
  busy: boolean
  selectedAreaId: number | null
  selectedTableId: number | null
  onSelectArea: (id: number) => void
  onSelectTable: (id: number | null) => void
  onAddArea: () => void
  onEditArea: (area: FloorArea) => void
  onDeleteArea: (area: FloorArea) => void
  onEditTable: (table: DiningTable) => void
  onDeleteTable: (table: DiningTable) => void
  onRotateTable: (table: DiningTable) => void
  onShowQr: (table: DiningTable) => void
  onPlaceTable: (table: DiningTable, areaId: number) => void
  onMoveTable: (table: DiningTable, x: number, y: number) => Promise<void>
  onResizeArea: (area: FloorArea, bounds: Bounds) => Promise<void>
  onSaveEntrance: (position: EntrancePosition) => Promise<boolean>
  onShowGrid: () => void
}

const coarseTarget = 'pointer-coarse:min-h-11'

export function FloorPlanEditor({
  areas, layout, tables, busy, selectedAreaId, selectedTableId,
  onSelectArea, onSelectTable, onAddArea, onEditArea, onDeleteArea, onEditTable, onDeleteTable,
  onRotateTable, onShowQr, onPlaceTable, onMoveTable, onResizeArea, onSaveEntrance, onShowGrid,
}: Props) {
  const boardRef = useRef<HTMLDivElement>(null)
  const draggingId = useRef<number | null>(null)
  const areaDrag = useRef<{ area: FloorArea, mode: 'move' | 'resize', startX: number, startY: number } | null>(null)
  const draftBoundsRef = useRef<Bounds | null>(null)
  const draftPositionRef = useRef<Position | null>(null)
  const entranceDrag = useRef<{ initial: EntrancePosition, current: EntrancePosition, grabX: number, grabY: number } | null>(null)
  const [draftPosition, setDraftPosition] = useState<Position | null>(null)
  const [draftBounds, setDraftBounds] = useState<Bounds | null>(null)
  const [entranceX, setEntranceX] = useState(layout.entrance_x)
  const [entranceY, setEntranceY] = useState(layout.entrance_y)

  const selectedArea = areas.find((area) => area.id === selectedAreaId) ?? null
  const selectedTable = tables.find((table) => table.id === selectedTableId && isPlaced(table)) ?? null
  const unplaced = sortTables(tables.filter((table) => !isPlaced(table)))

  async function persistEntrance(position: EntrancePosition, rollback?: EntrancePosition) {
    const saved = await onSaveEntrance(position)
    if (!saved && rollback) {
      setEntranceX(rollback.x)
      setEntranceY(rollback.y)
    }
  }

  function saveEntrance(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void persistEntrance({ x: entranceX, y: entranceY })
  }

  function beginEntranceDrag(event: PointerEvent<HTMLButtonElement>) {
    if (busy) return
    const position = { x: entranceX, y: entranceY }
    const marker = event.currentTarget.getBoundingClientRect()
    entranceDrag.current = {
      initial: position,
      current: position,
      grabX: event.clientX - marker.left - marker.width / 2,
      grabY: event.clientY - marker.top - marker.height / 2,
    }
    event.currentTarget.setPointerCapture(event.pointerId)
  }

  function moveEntranceDrag(event: PointerEvent<HTMLButtonElement>) {
    if (!entranceDrag.current || !boardRef.current) return
    const board = boardRef.current.getBoundingClientRect()
    const marker = event.currentTarget.getBoundingClientRect()
    const halfWidth = marker.width / 2
    const halfHeight = marker.height / 2
    const centerX = Math.max(halfWidth, Math.min(board.width - halfWidth, event.clientX - board.left - entranceDrag.current.grabX))
    const centerY = Math.max(halfHeight, Math.min(board.height - halfHeight, event.clientY - board.top - entranceDrag.current.grabY))
    const next = {
      x: String(Math.round(centerX / board.width * 10000) / 100),
      y: String(Math.round(centerY / board.height * 10000) / 100),
    }
    entranceDrag.current.current = next
    setEntranceX(next.x)
    setEntranceY(next.y)
  }

  function endEntranceDrag() {
    const drag = entranceDrag.current
    entranceDrag.current = null
    if (!drag || (drag.current.x === drag.initial.x && drag.current.y === drag.initial.y)) return
    void persistEntrance(drag.current, drag.initial)
  }

  function cancelEntranceDrag() {
    if (entranceDrag.current) {
      setEntranceX(entranceDrag.current.initial.x)
      setEntranceY(entranceDrag.current.initial.y)
    }
    entranceDrag.current = null
  }

  function beginAreaDrag(event: PointerEvent<HTMLElement>, area: FloorArea, mode: 'move' | 'resize') {
    if (busy) return
    onSelectArea(area.id)
    onSelectTable(null)
    areaDrag.current = { area, mode, startX: event.clientX, startY: event.clientY }
    draftBoundsRef.current = areaBounds(area)
    setDraftBounds(draftBoundsRef.current)
    event.currentTarget.setPointerCapture(event.pointerId)
  }

  function moveAreaDrag(event: PointerEvent<HTMLElement>) {
    if (!areaDrag.current || !boardRef.current) return
    const { area, mode, startX, startY } = areaDrag.current
    const initial = areaBounds(area)
    const board = boardRef.current.getBoundingClientRect()
    const dx = Math.round(((event.clientX - startX) / board.width) * 100)
    const dy = Math.round(((event.clientY - startY) / board.height) * 100)
    if (mode === 'move') {
      draftBoundsRef.current = { ...initial, x: Math.max(0, Math.min(100 - initial.width, initial.x + dx)), y: Math.max(0, Math.min(100 - initial.height, initial.y + dy)) }
    } else {
      draftBoundsRef.current = { ...initial, width: Math.max(10, Math.min(100 - initial.x, initial.width + dx)), height: Math.max(10, Math.min(100 - initial.y, initial.height + dy)) }
    }
    setDraftBounds(draftBoundsRef.current)
  }

  async function endAreaDrag() {
    const nextBounds = draftBoundsRef.current
    if (!areaDrag.current || !nextBounds) return
    const { area } = areaDrag.current
    areaDrag.current = null
    if (nextBounds.x === Number(area.position_x) && nextBounds.y === Number(area.position_y) && nextBounds.width === Number(area.width) && nextBounds.height === Number(area.height)) {
      setDraftBounds(null)
      draftBoundsRef.current = null
      return
    }
    try {
      await onResizeArea(area, nextBounds)
    } finally {
      setDraftBounds(null)
      draftBoundsRef.current = null
    }
  }

  function handlePointerDown(event: PointerEvent<HTMLButtonElement>, table: DiningTable) {
    if (busy) return
    onSelectTable(table.id)
    draggingId.current = table.id
    draftPositionRef.current = null
    event.currentTarget.setPointerCapture(event.pointerId)
  }

  function handlePointerMove(event: PointerEvent<HTMLButtonElement>, table: DiningTable) {
    if (draggingId.current !== table.id || !boardRef.current) return
    const zone = event.currentTarget.parentElement
    if (!zone) return
    const bounds = zone.getBoundingClientRect()
    const footprint = tableFootprint(table.shape, table.rotation)
    const maxX = Math.max(0, (1 - footprint.width / bounds.width) * 100)
    const maxY = Math.max(0, (1 - footprint.height / bounds.height) * 100)
    const x = Math.max(0, Math.min(maxX, Math.round(((event.clientX - bounds.left - footprint.width / 2) / bounds.width) * 100)))
    const y = Math.max(0, Math.min(maxY, Math.round(((event.clientY - bounds.top - footprint.height / 2) / bounds.height) * 100)))
    const nextPosition = { id: table.id, x, y }
    draftPositionRef.current = nextPosition
    setDraftPosition(nextPosition)
  }

  async function handlePointerUp(table: DiningTable) {
    if (draggingId.current !== table.id) return
    draggingId.current = null
    const position = draftPositionRef.current
    if (!position || position.id !== table.id) return
    try {
      await onMoveTable(table, position.x, position.y)
    } finally {
      setDraftPosition(null)
      draftPositionRef.current = null
    }
  }

  if (areas.length === 0) {
    return (
      <section className={card} aria-label="Floor plan">
        <EmptyState
          variant="first-use"
          title="Draw your floor plan"
          description="Optional. Add an area such as Indoor or Terrace, then drop your tables into it. Waiters can always pick tables from the list too."
          primaryAction={{ label: 'Add an area', onClick: onAddArea, icon: <Plus /> }}
          secondaryAction={{ label: 'Back to tables', onClick: onShowGrid }}
        />
      </section>
    )
  }

  return (
    <div className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4">
      <section className={`${card} grid min-w-0 gap-4 p-4 sm:p-5`} aria-label="Floor plan">
        <div className="flex min-w-0 flex-wrap items-center justify-between gap-3">
          <div className="min-w-0 max-w-full">
            <Tabs
              label="Floor areas"
              variant="pill"
              size="sm"
              items={areas.map((area) => ({ value: String(area.id), label: area.name, count: tables.filter((table) => table.floor_area_id === area.id).length }))}
              value={selectedAreaId === null ? undefined : String(selectedAreaId)}
              onValueChange={(value) => onSelectArea(Number(value))}
            />
          </div>
          <Button variant="outline" size="sm" leadingIcon={<Plus />} disabled={busy} onClick={onAddArea}>Add area</Button>
        </div>

        {selectedArea && (
          <div className="flex min-w-0 flex-wrap items-center justify-between gap-2 rounded-[14px] bg-subtle px-3 py-2">
            <p className="min-w-0 text-[13px] leading-5 text-fg-muted"><span className="font-medium text-fg">{selectedArea.name}</span> · drag open space to move it, or the corner to resize</p>
            <div className="flex flex-wrap gap-1">
              <Button variant="ghost" size="sm" leadingIcon={<Pencil />} disabled={busy} onClick={() => onEditArea(selectedArea)}>Edit area</Button>
              <Button variant="ghost" size="sm" className="text-danger-text" leadingIcon={<Trash2 />} disabled={areas.length === 1 || busy} onClick={() => onDeleteArea(selectedArea)}>Delete area</Button>
            </div>
          </div>
        )}

        <div className="min-w-0 max-w-full overflow-x-auto overscroll-x-contain rounded-[16px]">
          <div
            ref={boardRef}
            aria-label="Combined restaurant floor plan"
            className="relative h-[520px] min-w-[560px] overflow-hidden rounded-[16px] border border-border bg-subtle"
            style={{
              backgroundImage: 'linear-gradient(color-mix(in srgb, var(--fg) 7%, transparent) 1px, transparent 1px), linear-gradient(90deg, color-mix(in srgb, var(--fg) 7%, transparent) 1px, transparent 1px)',
              backgroundSize: '24px 24px',
            }}
          >
            {areas.map((area) => {
              const bounds = draftBounds?.id === area.id ? draftBounds : areaBounds(area)
              const active = selectedAreaId === area.id
              return (
                <div
                  key={area.id}
                  className={`absolute box-border min-h-[10%] min-w-[10%] cursor-grab touch-none select-none rounded-[12px] border-2 active:cursor-grabbing ${active ? 'z-[1] border-solid border-[var(--select)] bg-[color-mix(in_srgb,var(--select)_10%,transparent)]' : 'border-dashed border-[color-mix(in_srgb,var(--select)_35%,transparent)] bg-[color-mix(in_srgb,var(--select)_4%,transparent)]'}`}
                  style={{ left: `${bounds.x}%`, top: `${bounds.y}%`, width: `${bounds.width}%`, height: `${bounds.height}%` }}
                  onPointerDown={(event) => {
                    if (event.target instanceof HTMLElement && event.target.closest('[data-floor-table], [data-zone-resize]')) return
                    beginAreaDrag(event, area, 'move')
                  }}
                  onPointerMove={moveAreaDrag}
                  onPointerUp={() => void endAreaDrag()}
                  onPointerCancel={() => { areaDrag.current = null; draftBoundsRef.current = null; setDraftBounds(null) }}
                  onClick={() => onSelectArea(area.id)}
                >
                  <span className="pointer-events-none absolute left-2 top-2 z-[2] max-w-[calc(100%-20px)] truncate rounded-full bg-surface px-2.5 py-1 text-[11px] font-bold leading-4 text-fg shadow-[var(--shadow-control)]">{area.name}</span>
                  {tables.filter((table) => table.floor_area_id === area.id).map((table) => {
                    const x = draftPosition?.id === table.id ? draftPosition.x : Number(table.position_x)
                    const y = draftPosition?.id === table.id ? draftPosition.y : Number(table.position_y)
                    const footprint = tableFootprint(table.shape, table.rotation)
                    const selected = selectedTableId === table.id
                    return (
                      <button
                        type="button"
                        key={table.id}
                        data-floor-table
                        className={`absolute box-border flex cursor-grab touch-none select-none flex-col items-center justify-center border-2 text-[12px] font-bold shadow-[0_2px_6px_#314e3524] outline-none transition-colors active:cursor-grabbing focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 ${glyphRadius[table.shape]} ${glyphSurface(selected)}`}
                        style={{
                          width: footprint.width,
                          height: footprint.height,
                          left: `min(${x}%, calc(100% - ${footprint.width}px))`,
                          top: `min(${y}%, calc(100% - ${footprint.height}px))`,
                        }}
                        onClick={(event) => { if (event.detail === 0) onEditTable(table) }}
                        onDoubleClick={() => onEditTable(table)}
                        onPointerDown={(event) => { onSelectArea(area.id); handlePointerDown(event, table) }}
                        onPointerMove={(event) => handlePointerMove(event, table)}
                        onPointerUp={() => void handlePointerUp(table)}
                        onPointerCancel={() => { draggingId.current = null; draftPositionRef.current = null; setDraftPosition(null) }}
                        aria-pressed={selected}
                        aria-label={`${tableName(table.label)}, ${seatsLabel(table.capacity)}, rotated ${table.rotation} degrees. Drag to move. Press Enter to edit.`}
                      >
                        <OrientationMarker rotation={table.rotation} selected={selected} />
                        <strong className="max-w-full truncate px-1 text-[11px]">{table.label}</strong>
                        <small className="text-[9px]">{table.capacity} seats</small>
                      </button>
                    )
                  })}
                  <button
                    type="button"
                    data-zone-resize
                    className="absolute bottom-0 right-0 z-[3] grid size-6 cursor-nwse-resize touch-none select-none place-items-center rounded-br-[10px] rounded-tl-[8px] bg-[var(--select)] text-white outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 pointer-coarse:size-9"
                    onPointerDown={(event) => { event.stopPropagation(); beginAreaDrag(event, area, 'resize') }}
                    aria-label={`Resize ${area.name} area`}
                  ><ArrowDownRight className="size-3.5" aria-hidden="true" /></button>
                </div>
              )
            })}
            <button
              type="button"
              className="absolute z-[4] box-border grid h-[30px] w-[90px] -translate-x-1/2 -translate-y-1/2 cursor-grab touch-none select-none place-items-center whitespace-nowrap rounded-full bg-select-soft text-[10px] font-extrabold tracking-[0.1em] text-select-text shadow-[0_0_0_1px_color-mix(in_srgb,var(--select)_45%,transparent)] outline-none active:cursor-grabbing focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2"
              style={{ left: `clamp(45px, ${entranceX}%, calc(100% - 45px))`, top: `clamp(15px, ${entranceY}%, calc(100% - 15px))` }}
              onPointerDown={beginEntranceDrag}
              onPointerMove={moveEntranceDrag}
              onPointerUp={endEntranceDrag}
              onPointerCancel={cancelEntranceDrag}
              aria-label="Drag entrance anywhere on the floor plan"
            >ENTRANCE</button>
          </div>
        </div>

        {selectedTable
          ? (
            <div className="flex min-w-0 flex-wrap items-center justify-between gap-3 rounded-[14px] bg-select-soft px-3 py-2.5" role="group" aria-label={`Selected table ${selectedTable.label}`}>
              <p className="min-w-0 text-sm"><span className="font-semibold">{selectedTable.label}</span> <span className="text-fg-muted">· {seatsLabel(selectedTable.capacity)} · {areas.find((area) => area.id === selectedTable.floor_area_id)?.name}</span></p>
              <div className="flex flex-wrap items-center gap-1">
                <Button variant="outline" size="sm" leadingIcon={<Pencil />} disabled={busy} onClick={() => onEditTable(selectedTable)}>Edit</Button>
                <Button variant="outline" size="sm" leadingIcon={<RotateCw />} disabled={busy} onClick={() => onRotateTable(selectedTable)}>Rotate 90°</Button>
                <Button variant="outline" size="sm" leadingIcon={<QrCode />} disabled={busy} onClick={() => onShowQr(selectedTable)}>QR code</Button>
                <IconButton aria-label={`Delete ${selectedTable.label}`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => onDeleteTable(selectedTable)}><Trash2 /></IconButton>
              </div>
            </div>
          )
          : <p className="text-[13px] leading-5 text-fg-muted">Tap a table to select it, drag it to move it. Press Enter on a table to edit it.</p>}

        <form className="flex min-w-0 flex-wrap items-end gap-3 border-t border-border pt-4" onSubmit={saveEntrance}>
          <p className="mr-auto w-full text-[13px] leading-5 text-fg-muted sm:w-auto"><span className="font-medium text-fg">Entrance</span> · drag the marker anywhere on the plan</p>
          <Input className="w-28" size="sm" label="Left (%)" type="number" inputMode="decimal" min="0" max="100" step="0.01" value={entranceX} onValueChange={setEntranceX} required />
          <Input className="w-28" size="sm" label="Top (%)" type="number" inputMode="decimal" min="0" max="100" step="0.01" value={entranceY} onValueChange={setEntranceY} required />
          <Button type="submit" variant="outline" size="sm" disabled={busy} className={coarseTarget}>Save entrance</Button>
        </form>
      </section>

      {unplaced.length > 0 && (
        <section className={`${card} p-4 sm:p-5`} aria-label="Tables not on the floor plan">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 className="text-sm font-semibold">Not on the floor plan <span className="ml-1 font-normal text-fg-muted">{unplaced.length}</span></h2>
            <Button variant="ghost" size="sm" leadingIcon={<LayoutGrid />} onClick={onShowGrid}>See all tables</Button>
          </div>
          <p className="mt-1 text-[13px] leading-5 text-fg-muted">They still work for orders and QR codes. Place one in {selectedArea ? selectedArea.name : 'an area'} to show it here.</p>
          <ul className="mt-3 flex flex-wrap gap-2">
            {unplaced.map((table) => (
              <li key={table.id} className="flex items-center gap-2 rounded-[14px] bg-subtle py-1 pl-3 pr-1">
                <span className="text-sm font-medium">{table.label}</span>
                <Button variant="outline" size="xs" disabled={busy || selectedArea === null} onClick={() => selectedArea && onPlaceTable(table, selectedArea.id)}>Place</Button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}
