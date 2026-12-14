import type { DiningTable, FloorArea, TableInput } from './api'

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
