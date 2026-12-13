import { useEffect, useState } from 'react'
import { Pencil, Plus, QrCode, Trash2, Users } from 'lucide-react'
import { api, type DiningTable, type AreaInput, type FloorArea, type FloorLayout, type TableInput, tableName } from '../api'
import { isPlaced, sortTables } from '../tables'
import { AddTablesPanel } from './AddTablesPanel'
import { AreaFormSheet } from './AreaFormSheet'
import { FloorPlanEditor, type EntrancePosition } from './FloorPlanEditor'
import { TableFormSheet } from './TableFormSheet'
import { TableQrCard } from './TableQrCard'
import { seatsLabel, tableInput, nextRotation, type Bounds } from './TableFloorParts'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { IconButton } from './uistacks/icon-button'
import { Tabs } from './uistacks/tabs'
import { card, pageLead, pageTitle } from './ui'

type Props = {
  areas: FloorArea[]
  layout: FloorLayout
  tables: DiningTable[]
  onChanged: () => Promise<void>
}

type View = 'grid' | 'floor'
type TableSheetState = { key: number, open: boolean, table: DiningTable | null, defaultAreaId: number | null }
type AreaSheetState = { key: number, open: boolean, area: FloorArea | null }

const plural = (count: number, one: string, many: string) => `${count} ${count === 1 ? one : many}`

export function TableManager({ areas, layout, tables, onChanged }: Props) {
  const [view, setView] = useState<View>('grid')
  const [selectedAreaId, setSelectedAreaId] = useState<number | null>(areas[0]?.id ?? null)
  const [selectedTableId, setSelectedTableId] = useState<number | null>(null)
  const [tableSheet, setTableSheet] = useState<TableSheetState>({ key: 0, open: false, table: null, defaultAreaId: null })
  const [areaSheet, setAreaSheet] = useState<AreaSheetState>({ key: 0, open: false, area: null })
  const [busy, setBusy] = useState(false)
  const [addingTables, setAddingTables] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [qrTableId, setQrTableId] = useState<number | null>(null)
  const [qrOpen, setQrOpen] = useState(false)
  const [createdQrTable, setCreatedQrTable] = useState<DiningTable | null>(null)
  const [occupied, setOccupied] = useState<Set<number> | null>(null)

  useEffect(() => {
    let active = true
    api.serviceCatalog()
      .then((catalog) => { if (active) setOccupied(new Set(catalog.tables.filter((table) => table.visit !== null).map((table) => table.id))) })
      .catch(() => { /* Occupancy is a nicety: without it the cards just omit the badge. */ })
    return () => { active = false }
  }, [tables])

  const activeAreaId = areas.some((area) => area.id === selectedAreaId) ? selectedAreaId : (areas[0]?.id ?? null)
  const sortedTables = sortTables(tables)
  const unplacedCount = tables.filter((table) => !isPlaced(table)).length
  const qrTable = tables.find((table) => table.id === qrTableId) ?? (createdQrTable?.id === qrTableId ? createdQrTable : null)
  const formOpen = tableSheet.open || areaSheet.open

  function openTableSheet(table: DiningTable | null = null, defaultAreaId: number | null = null) {
    setError('')
    setTableSheet((current) => ({ key: current.key + 1, open: true, table, defaultAreaId }))
  }

  function closeTableSheet() {
    setTableSheet((current) => ({ ...current, open: false }))
    setError('')
  }

  function openAreaSheet(area: FloorArea | null = null) {
    setError('')
    setAreaSheet((current) => ({ key: current.key + 1, open: true, area }))
  }

  function closeAreaSheet() {
    setAreaSheet((current) => ({ ...current, open: false }))
    setError('')
  }

  function showQr(table: DiningTable) {
    setQrTableId(table.id)
    setQrOpen(true)
  }

  async function saveArea(input: AreaInput, id?: number) {
    setBusy(true)
    setError('')
    setMessage('')
    try {
      const saved = await api.saveArea(input, id)
      await onChanged()
      setSelectedAreaId(saved.id)
      setSelectedTableId(null)
      setAreaSheet((current) => ({ ...current, open: false }))
      setMessage('Area saved.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save area.')
    } finally {
      setBusy(false)
    }
  }

  async function removeArea(area: FloorArea) {
    if (!window.confirm(`Delete ${area.name}? Move or remove its tables first.`)) return
    setBusy(true)
    setError('')
    try {
      await api.deleteArea(area.id)
      await onChanged()
      const fallbackArea = areas.find((candidate) => candidate.id !== area.id)
      setSelectedAreaId(fallbackArea?.id ?? null)
      setSelectedTableId(null)
      setMessage('Area deleted.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete area.')
    } finally {
      setBusy(false)
    }
  }

  async function saveTable(input: TableInput, id?: number) {
    const isNewTable = id === undefined
    setBusy(true)
    setError('')
    setMessage('')
    try {
      const saved = await api.saveTable(input, id)
      if (saved.floor_area_id !== null) setSelectedAreaId(saved.floor_area_id)
      setTableSheet((current) => ({ ...current, open: false }))
      if (isNewTable) {
        setCreatedQrTable(saved)
        setQrTableId(saved.id)
        setQrOpen(true)
      }
      setMessage(isNewTable ? 'Table added. Its customer QR is ready to print.' : 'Table saved.')
      try {
        await onChanged()
      } catch {
        setError('Table saved, but the list could not refresh. Its QR is available; reload the page to update the list.')
      }
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save table.')
    } finally {
      setBusy(false)
    }
  }

  async function removeTable(table: DiningTable) {
    if (!window.confirm(`Delete ${tableName(table.label)}?`)) return
    setBusy(true)
    setError('')
    try {
      await api.deleteTable(table.id)
      await onChanged()
      if (selectedTableId === table.id) setSelectedTableId(null)
      setMessage('Table deleted.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete table.')
    } finally {
      setBusy(false)
    }
  }

  async function rotateSavedTable(table: DiningTable) {
    setBusy(true)
    setError('')
    try {
      const updated = await api.saveTable({ ...tableInput(table), rotation: nextRotation(table.rotation) }, table.id)
      await onChanged()
      setMessage(`${table.label} rotated to ${updated.rotation}°.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not rotate table.')
    } finally {
      setBusy(false)
    }
  }

  async function placeTable(table: DiningTable, areaId: number) {
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.saveTable({ ...tableInput(table), floor_area_id: areaId, position_x: 10, position_y: 10 }, table.id)
      await onChanged()
      setSelectedTableId(table.id)
      setMessage(`${table.label} is on the floor plan. Drag it where you want it.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not place table.')
    } finally {
      setBusy(false)
    }
  }

  async function moveTable(table: DiningTable, x: number, y: number) {
    setBusy(true)
    setError('')
    try {
      await api.saveTable({ ...tableInput(table), position_x: x, position_y: y }, table.id)
      await onChanged()
      setMessage('Table position saved.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not move table.')
    } finally {
      setBusy(false)
    }
  }

  async function resizeArea(area: FloorArea, bounds: Bounds) {
    setBusy(true)
    setError('')
    try {
      await api.saveArea({ name: area.name, sort_order: area.sort_order, position_x: bounds.x, position_y: bounds.y, width: bounds.width, height: bounds.height }, area.id)
      await onChanged()
      setMessage(`${area.name} layout saved.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not move area.')
    } finally {
      setBusy(false)
    }
  }

  async function saveEntrance(position: EntrancePosition) {
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.saveLayout({ entrance_x: position.x, entrance_y: position.y })
      await onChanged()
      setMessage('Entrance saved.')
      return true
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save entrance.')
      return false
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="min-w-0">
          <p className="text-[13px] text-fg-muted">Your floor</p>
          <h1 className={pageTitle}>Tables</h1>
          <p className={pageLead}>Add your tables first, then print a QR code for each. A floor plan is optional.</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button variant="outline" onClick={() => openTableSheet(null, view === 'floor' ? activeAreaId : null)}>Add one table</Button>
          <Button leadingIcon={<Plus />} onClick={() => setAddingTables(true)}>Add tables</Button>
        </div>
      </header>

      {!formOpen && error && <AlertBanner key={error} variant="danger" title="Something went wrong">{error}</AlertBanner>}
      {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}

      <Tabs
        label="How to see your tables"
        variant="pill"
        size="sm"
        items={[{ value: 'grid', label: 'Tables', count: tables.length }, { value: 'floor', label: 'Floor plan' }]}
        value={view}
        onValueChange={(next) => setView(next as View)}
      />

      {tables.length === 0 && view === 'grid' && (
        <section className={card} aria-label="Tables">
          <EmptyState
            variant="first-use"
            title="Add your first tables"
            description="Tell us how many tables you have. Each one gets its own QR code so customers can order from their seat."
            primaryAction={{ label: 'Add tables', onClick: () => setAddingTables(true), icon: <Plus /> }}
            secondaryAction={{ label: 'Add one table', onClick: () => openTableSheet() }}
          />
        </section>
      )}

      {view === 'floor' && (
        <FloorPlanEditor
          areas={areas}
          layout={layout}
          tables={tables}
          busy={busy}
          selectedAreaId={activeAreaId}
          selectedTableId={selectedTableId}
          onSelectArea={setSelectedAreaId}
          onSelectTable={setSelectedTableId}
          onAddArea={() => openAreaSheet()}
          onEditArea={openAreaSheet}
          onDeleteArea={(area) => void removeArea(area)}
          onEditTable={(table) => openTableSheet(table)}
          onDeleteTable={(table) => void removeTable(table)}
          onRotateTable={(table) => void rotateSavedTable(table)}
          onShowQr={showQr}
          onPlaceTable={(table, areaId) => void placeTable(table, areaId)}
          onMoveTable={moveTable}
          onResizeArea={resizeArea}
          onSaveEntrance={saveEntrance}
          onShowGrid={() => setView('grid')}
        />
      )}

      {view === 'grid' && tables.length > 0 && <>
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,15rem),1fr))] gap-4" aria-label="Tables">
          {sortedTables.map((table) => {
            const areaName = areas.find((area) => area.id === table.floor_area_id)?.name
            const isOccupied = occupied?.has(table.id) ?? false
            return (
              <li key={table.id} className={`${card} flex min-w-0 flex-col gap-3 p-4`}>
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <h2 className="truncate text-lg font-semibold leading-6 tracking-[-0.01em]">{table.label}</h2>
                    <p className="truncate text-[13px] text-fg-muted">{areaName ?? 'Not on the floor plan'}</p>
                  </div>
                  {occupied && <Badge size="sm" tone={isOccupied ? 'warning' : 'success'} dot>{isOccupied ? 'Occupied' : 'Free'}</Badge>}
                </div>
                <div className="flex flex-wrap gap-1.5">
                  <Badge icon={<Users />}>{seatsLabel(table.capacity)}</Badge>
                  {!table.qr_enabled && <Badge tone="warning">Ordering paused</Badge>}
                </div>
                <div className="mt-auto flex items-center gap-1 pt-1">
                  <Button className="min-w-0 flex-1" variant="outline" size="sm" leadingIcon={<QrCode />} disabled={busy} onClick={() => showQr(table)}>QR code</Button>
                  <IconButton aria-label={`Edit ${table.label}`} variant="ghost" disabled={busy} onClick={() => openTableSheet(table)}><Pencil /></IconButton>
                  <IconButton aria-label={`Delete ${table.label}`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void removeTable(table)}><Trash2 /></IconButton>
                </div>
              </li>
            )
          })}
        </ul>

        <section className={`${card} flex flex-wrap items-center justify-between gap-3 p-4 sm:p-5`} aria-label="Floor plan">
          <div className="min-w-0">
            <h2 className="text-sm font-semibold">Floor plan <span className="font-normal text-fg-muted">(optional)</span></h2>
            <p className="mt-0.5 text-[13px] leading-5 text-fg-muted">
              {areas.length === 0
                ? 'Draw Indoor, Terrace or other areas and drop your tables into them.'
                : `${plural(areas.length, 'area', 'areas')}. ${unplacedCount === 0 ? 'All tables are on the plan.' : `${plural(unplacedCount, 'table is', 'tables are')} not on it yet.`}`}
            </p>
          </div>
          <Button variant="outline" onClick={() => setView('floor')}>{areas.length === 0 ? 'Set up floor plan' : 'Open floor plan'}</Button>
        </section>
      </>}

      <AddTablesPanel
        open={addingTables}
        existingLabels={tables.map((table) => table.label)}
        onClose={() => setAddingTables(false)}
        onAdded={async (created) => {
          setMessage(`${plural(created.length, 'table', 'tables')} added (${created[0]?.label}${created.length > 1 ? ` to ${created[created.length - 1].label}` : ''}). Print their QR codes with the QR code button on each card.`)
          setError('')
          await onChanged()
        }}
      />

      <TableFormSheet
        key={`table-${tableSheet.key}`}
        open={tableSheet.open}
        table={tableSheet.table}
        areas={areas}
        defaultAreaId={tableSheet.defaultAreaId}
        busy={busy}
        error={error}
        onSave={(input, id) => void saveTable(input, id)}
        onClose={closeTableSheet}
      />

      <AreaFormSheet
        key={`area-${areaSheet.key}`}
        open={areaSheet.open}
        area={areaSheet.area}
        areaCount={areas.length}
        busy={busy}
        error={error}
        onSave={(input, id) => void saveArea(input, id)}
        onClose={closeAreaSheet}
      />

      {qrTable && <TableQrCard table={qrTable} open={qrOpen} onChanged={onChanged} onClose={() => setQrOpen(false)} />}
    </div>
  )
}
