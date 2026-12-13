import { useId, type ReactNode } from 'react'
import type { DiningTable, FloorArea, TableInput } from '../api'

export type Bounds = { id: number, x: number, y: number, width: number, height: number }
export type Rotation = DiningTable['rotation']

export function areaBounds(area: FloorArea): Bounds {
  return { id: area.id, x: Number(area.position_x), y: Number(area.position_y), width: Number(area.width), height: Number(area.height) }
}

export function nextRotation(rotation: Rotation): Rotation {
  return ((rotation + 90) % 360) as Rotation
}

export function tableFootprint(shape: DiningTable['shape'], rotation: Rotation) {
  if (shape !== 'rectangle') return { width: 60, height: 60 }
  return rotation === 90 || rotation === 270
    ? { width: 54, height: 96 }
    : { width: 96, height: 54 }
}

export function tableInput(table: DiningTable): TableInput {
  return {
    floor_area_id: table.floor_area_id,
    label: table.label,
    capacity: table.capacity,
    shape: table.shape,
    rotation: table.rotation,
    position_x: Number(table.position_x),
    position_y: Number(table.position_y),
  }
}

export function seatsLabel(capacity: number) {
  return `${capacity} ${capacity === 1 ? 'seat' : 'seats'}`
}

export const glyphRadius: Record<DiningTable['shape'], string> = {
  round: 'rounded-full',
  square: 'rounded-[13px]',
  rectangle: 'rounded-[12px]',
}

export function glyphSurface(selected: boolean) {
  return selected
    ? 'border-[var(--select-text)] bg-[var(--select)] text-white'
    : 'border-[var(--wood-line,#d6a86d)] bg-[var(--wood,#efc78c)] text-[var(--wood-ink,#654829)]'
}

const markerPosition: Record<Rotation, string> = {
  0: 'left-1/2 top-1 h-1 w-[17px] -translate-x-1/2',
  90: 'right-1 top-1/2 h-[17px] w-1 -translate-y-1/2',
  180: 'bottom-1 left-1/2 h-1 w-[17px] -translate-x-1/2',
  270: 'left-1 top-1/2 h-[17px] w-1 -translate-y-1/2',
}

export function OrientationMarker({ rotation, selected }: { rotation: Rotation, selected: boolean }) {
  return <span aria-hidden="true" className={`absolute rounded-full ${markerPosition[rotation]} ${selected ? 'bg-white/80' : 'bg-[var(--wood-mark,#9a6432)]'}`} />
}

export function TablePreview({ label, shape, rotation }: { label: string, shape: DiningTable['shape'], rotation: Rotation }) {
  const size = tableFootprint(shape, rotation)
  return (
    <div
      className={`relative box-border flex shrink-0 flex-col items-center justify-center border-2 px-1 text-[12px] font-bold shadow-[0_8px_16px_#314e3520] ${glyphRadius[shape]} ${glyphSurface(false)}`}
      style={{ width: size.width, height: size.height }}
    >
      <OrientationMarker rotation={rotation} selected={false} />
      <span className="max-w-full truncate">{label || 'Table'}</span>
    </div>
  )
}

type SelectFieldProps = {
  label: string
  value: string
  onChange: (value: string) => void
  children: ReactNode
  hint?: ReactNode
  disabled?: boolean
  className?: string
}

export function SelectField({ label, value, onChange, children, hint, disabled, className = '' }: SelectFieldProps) {
  const id = useId()
  return (
    <div className={`flex w-full flex-col ${className}`}>
      <label htmlFor={id} className="mb-1.5 w-fit text-sm font-medium leading-5 text-fg">{label}</label>
      <select
        id={id}
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.value)}
        aria-describedby={hint ? `${id}-hint` : undefined}
        className="h-9 w-full min-w-0 rounded-[14px] bg-surface px-3 text-sm text-fg shadow-[var(--shadow-control)] outline-none transition-[background-color,box-shadow] hover:bg-subtle focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--bg)] disabled:cursor-not-allowed disabled:opacity-50 pointer-coarse:h-11"
      >
        {children}
      </select>
      {hint && <p id={`${id}-hint`} className="pt-1.5 text-[13px] leading-5 text-fg-muted">{hint}</p>}
    </div>
  )
}
