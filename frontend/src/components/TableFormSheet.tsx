import { useState, type FormEvent } from 'react'
import { RotateCw } from 'lucide-react'
import type { DiningTable, FloorArea, TableInput } from '../api'
import { Sheet } from './Sheet'
import { SelectField, TablePreview } from './TableFloorParts'
import { nextRotation, type Rotation } from '../tableFloor'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { Input } from './uistacks/input'
import { RadioGroup } from './uistacks/radio-group'

type Props = {
  open: boolean
  table: DiningTable | null
  areas: FloorArea[]
  defaultAreaId: number | null
  busy: boolean
  error: string
  onSave: (input: TableInput, id?: number) => void
  onClose: () => void
}

const shapes = [
  { value: 'round', label: 'Round' },
  { value: 'square', label: 'Square' },
  { value: 'rectangle', label: 'Rectangle' },
]

/** Add or edit one table. Mount it with a new key each time it opens so the fields start from the right table. */
export function TableFormSheet({ open, table, areas, defaultAreaId, busy, error, onSave, onClose }: Props) {
  const [label, setLabel] = useState(table?.label ?? '')
  const [capacity, setCapacity] = useState(String(table?.capacity ?? 2))
  const [areaId, setAreaId] = useState(table ? (table.floor_area_id === null ? '' : String(table.floor_area_id)) : String(defaultAreaId ?? ''))
  const [shape, setShape] = useState<TableInput['shape']>(table?.shape ?? 'round')
  const [rotation, setRotation] = useState<Rotation>(table?.rotation ?? 0)
  const [positionX, setPositionX] = useState(table?.position_x ?? '10')
  const [positionY, setPositionY] = useState(table?.position_y ?? '10')
  const placed = areaId !== ''

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    onSave({
      floor_area_id: placed ? Number(areaId) : null,
      label: label.trim(),
      capacity: Number(capacity),
      shape,
      rotation,
      position_x: placed ? Number(positionX) : 0,
      position_y: placed ? Number(positionY) : 0,
    }, table?.id)
  }

  const orientation = shape === 'rectangle' ? (rotation === 90 || rotation === 270 ? 'Vertical' : 'Horizontal') : shape === 'round' ? 'Round' : 'Square'

  return (
    <Sheet
      open={open}
      title={table ? `Edit ${table.label}` : 'Add one table'}
      description={table ? 'Change its name, seats or place on the floor plan.' : 'For a single table with its own name. To add many at once, use Add tables.'}
      onClose={() => { if (!busy) onClose() }}
      footer={<>
        <Button type="button" variant="ghost" disabled={busy} onClick={onClose}>Cancel</Button>
        <Button type="submit" form="table-form" loading={busy}>{table ? 'Save table' : 'Add table'}</Button>
      </>}
    >
      {error && <AlertBanner variant="danger" title="Could not save this table" className="mb-4">{error}</AlertBanner>}
      <form id="table-form" className="grid gap-5" onSubmit={submit}>
        <Input label="Table name" value={label} onValueChange={setLabel} required maxLength={50} placeholder="e.g. T4 or Window 2" />
        <Input label="Seats" type="number" inputMode="numeric" min="1" max="20" value={capacity} onValueChange={setCapacity} required />
        <SelectField
          label="Floor plan"
          value={areaId}
          onChange={setAreaId}
          hint={placed ? 'Drag it into place on the floor plan, or set the position below.' : 'Optional. Without an area the table still shows in the table list for waiters.'}
        >
          <option value="">Not on the floor plan</option>
          {areas.map((area) => <option key={area.id} value={area.id}>{area.name}</option>)}
        </SelectField>

        {placed && <>
          <RadioGroup label="Shape" orientation="horizontal" value={shape} onValueChange={(value) => setShape(value as TableInput['shape'])} options={shapes} />
          <div className="flex flex-wrap items-center gap-4 rounded-[16px] bg-subtle p-4">
            <div className="grid min-h-[96px] min-w-[96px] place-items-center"><TablePreview label={label} shape={shape} rotation={rotation} /></div>
            <div className="grid min-w-0 flex-1 gap-2">
              <p className="text-[13px] text-fg-muted">{orientation} · {rotation}°</p>
              <Button type="button" variant="outline" size="sm" leadingIcon={<RotateCw />} onClick={() => setRotation(nextRotation(rotation))}>Rotate 90°</Button>
            </div>
          </div>
          <SelectField label="Rotation" value={String(rotation)} onChange={(value) => setRotation(Number(value) as Rotation)}>
            <option value="0">0°</option>
            <option value="90">90°</option>
            <option value="180">180°</option>
            <option value="270">270°</option>
          </SelectField>
          <div className="grid gap-5 sm:grid-cols-2">
            <Input label="Left (%)" type="number" inputMode="decimal" min="0" max="100" step="0.01" value={positionX} onValueChange={setPositionX} required />
            <Input label="Top (%)" type="number" inputMode="decimal" min="0" max="100" step="0.01" value={positionY} onValueChange={setPositionY} required />
          </div>
        </>}
      </form>
    </Sheet>
  )
}
