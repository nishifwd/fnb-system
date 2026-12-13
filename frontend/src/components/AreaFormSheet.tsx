import { useState, type FormEvent } from 'react'
import type { AreaInput, FloorArea } from '../api'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { Input } from './uistacks/input'

type Props = {
  open: boolean
  area: FloorArea | null
  areaCount: number
  busy: boolean
  error: string
  onSave: (input: AreaInput, id?: number) => void
  onClose: () => void
}

/** Name an area of the floor plan and set where it sits. Mount it with a new key each time it opens. */
export function AreaFormSheet({ open, area, areaCount, busy, error, onSave, onClose }: Props) {
  const [name, setName] = useState(area?.name ?? '')
  const [order, setOrder] = useState(String(area?.sort_order ?? areaCount))
  const [left, setLeft] = useState(area?.position_x ?? '65')
  const [top, setTop] = useState(area?.position_y ?? '0')
  const [width, setWidth] = useState(area?.width ?? '35')
  const [height, setHeight] = useState(area?.height ?? '100')

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    onSave({
      name: name.trim(), sort_order: Number(order),
      position_x: Number(left), position_y: Number(top),
      width: Number(width), height: Number(height),
    }, area?.id)
  }

  return (
    <Sheet
      open={open}
      title={area ? `Edit ${area.name}` : 'Add area'}
      description="An area is a part of your floor plan, such as Indoor, Terrace or Bar. You can also drag it on the plan."
      onClose={() => { if (!busy) onClose() }}
      footer={<>
        <Button type="button" variant="ghost" disabled={busy} onClick={onClose}>Cancel</Button>
        <Button type="submit" form="area-form" loading={busy}>{area ? 'Save area' : 'Add area'}</Button>
      </>}
    >
      {error && <AlertBanner variant="danger" title="Could not save this area" className="mb-4">{error}</AlertBanner>}
      <form id="area-form" className="grid gap-5" onSubmit={submit}>
        <Input label="Area name" value={name} onValueChange={setName} required maxLength={255} placeholder="e.g. Terrace" />
        <Input label="Display order" type="number" inputMode="numeric" min="0" value={order} onValueChange={setOrder} required hint="Lower numbers come first." />
        <fieldset className="grid gap-4 rounded-[16px] bg-subtle p-4">
          <legend className="sr-only">Position and size</legend>
          <p className="text-sm font-medium">Position and size <span className="font-normal text-fg-muted">(% of the floor plan)</span></p>
          <div className="grid gap-4 sm:grid-cols-2">
            <Input label="Left" type="number" inputMode="decimal" min="0" max="90" value={left} onValueChange={setLeft} required />
            <Input label="Top" type="number" inputMode="decimal" min="0" max="90" value={top} onValueChange={setTop} required />
            <Input label="Width" type="number" inputMode="decimal" min="10" max="100" value={width} onValueChange={setWidth} required />
            <Input label="Height" type="number" inputMode="decimal" min="10" max="100" value={height} onValueChange={setHeight} required />
          </div>
        </fieldset>
      </form>
    </Sheet>
  )
}
