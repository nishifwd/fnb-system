import { useState } from 'react'
import { Minus, Plus } from 'lucide-react'
import { defaultDrinkOptions, type DrinkPreparation, type DrinkSize, type ServiceMenuItem } from '../api'
import { Sheet } from './Sheet'
import { Button } from './uistacks/button'
import { IconButton } from './uistacks/icon-button'
import { Textarea } from './uistacks/textarea'

export type CartLine = {
  key: number
  menu_item_id: number
  name: string
  price: number
  quantity: number
  preparation: DrinkPreparation | null
  remark: string | null
}

type Props = {
  item: ServiceMenuItem
  initial?: CartLine
  currency: string
  onClose: () => void
  onSave: (line: Omit<CartLine, 'key'>) => void
}

type ChoiceGroupProps<T extends string> = {
  legend: string
  name: string
  value: T
  options: readonly { value: T, label: string }[]
  onChange: (value: T) => void
}

function ChoiceGroup<T extends string>({ legend, name, value, options, onChange }: ChoiceGroupProps<T>) {
  return <fieldset className="m-0 min-w-0 border-0 p-0">
    <legend className="mb-2 p-0 text-sm font-medium text-fg">{legend}</legend>
    <div className="grid grid-cols-[repeat(auto-fit,minmax(6.5rem,1fr))] gap-2">
      {options.map((option) => <label
        key={option.value}
        className="relative flex min-h-12 min-w-0 cursor-pointer items-center justify-center rounded-[14px] bg-surface px-3 py-2 text-center text-sm font-medium text-fg shadow-[var(--shadow-control)] transition-shadow hover:shadow-[var(--shadow-card)] has-[:checked]:bg-select-soft has-[:checked]:text-select-text has-[:checked]:shadow-[0_0_0_2px_var(--select)] has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-[var(--select)] has-[:focus-visible]:ring-offset-2"
      >
        <input
          type="radio"
          name={name}
          value={option.value}
          checked={value === option.value}
          onChange={() => onChange(option.value)}
          className="sr-only"
        />
        {option.label}
      </label>)}
    </div>
  </fieldset>
}

const sizeLabel = (value: DrinkSize) => `${value[0].toUpperCase()}${value.slice(1)}`

export function OrderItemCustomizer({ item, initial, currency, onClose, onSave }: Props) {
  const options = item.drink_options ?? defaultDrinkOptions()
  const [temperature, setTemperature] = useState<NonNullable<DrinkPreparation['temperature']>>(initial?.preparation?.temperature ?? 'iced')
  const [sugar, setSugar] = useState<NonNullable<DrinkPreparation['sugar']>>(initial?.preparation?.sugar ?? 'standard')
  const [ice, setIce] = useState<NonNullable<DrinkPreparation['ice']>>(initial?.preparation?.ice ?? 'normal')
  const [size, setSize] = useState<DrinkSize>(initial?.preparation?.size && options.sizes.includes(initial.preparation.size) ? initial.preparation.size : 'standard')
  const [remark, setRemark] = useState(initial?.remark ?? '')
  const [quantity, setQuantity] = useState(initial?.quantity ?? 1)

  function save() {
    const preparation: DrinkPreparation | null = item.is_drink ? {
      temperature: options.temperature ? temperature : null,
      sugar: options.sugar ? sugar : null,
      ice: options.ice && (!options.temperature || temperature === 'iced') ? ice : null,
      size,
    } : null
    onSave({
      menu_item_id: item.id,
      name: item.name,
      price: Number(item.price),
      quantity,
      preparation,
      remark: item.is_drink ? null : (remark.trim() || null),
    })
  }

  const lineTotal = (Number(item.price) * quantity).toFixed(2)

  return <Sheet
    open
    title={initial ? 'Edit item' : 'Add to order'}
    description={item.is_drink ? 'Choose how the drink is made.' : 'Add a quantity and any request for the kitchen.'}
    onClose={onClose}
    focusField={false}
    footer={<>
      <Button variant="secondary" size="lg" onClick={onClose}>Cancel</Button>
      <Button size="lg" className="min-w-0 flex-1" onClick={save}>{initial ? 'Save changes' : 'Add item'} · {currency} {lineTotal}</Button>
    </>}
  >
    <div className="grid gap-6">
      <div className="grid gap-3">
        {item.image_url && <img className="max-h-44 w-full rounded-[16px] object-cover" src={item.image_url} alt="" />}
        <div className="flex items-start justify-between gap-3 rounded-[16px] bg-select-soft px-4 py-3">
          <div className="min-w-0">
            <p className="break-words text-base font-semibold leading-6 text-fg">{item.name}</p>
            {item.description && <p className="mt-0.5 break-words text-[13px] leading-5 text-fg-muted">{item.description}</p>}
          </div>
          <p className="shrink-0 text-base font-semibold leading-6 tabular-nums text-fg">{currency} {item.price}</p>
        </div>
      </div>

      {item.is_drink && <div className="grid gap-5">
        {options.temperature && <ChoiceGroup
          legend="Temperature"
          name="temperature"
          value={temperature}
          onChange={setTemperature}
          options={[{ value: 'hot', label: 'Hot' }, { value: 'iced', label: 'Iced' }]}
        />}
        {options.sugar && <ChoiceGroup
          legend="Sugar"
          name="sugar"
          value={sugar}
          onChange={setSugar}
          options={[{ value: 'standard', label: 'Standard' }, { value: 'less', label: 'Less sugar' }, { value: 'more', label: 'More sugar' }]}
        />}
        {options.ice && (!options.temperature || temperature === 'iced') && <ChoiceGroup
          legend="Ice"
          name="ice"
          value={ice}
          onChange={setIce}
          options={[{ value: 'normal', label: 'Normal ice' }, { value: 'less', label: 'Less ice' }, { value: 'none', label: 'No ice' }]}
        />}
        {options.sizes.length > 1
          ? <ChoiceGroup
            legend="Size"
            name="size"
            value={size}
            onChange={setSize}
            options={options.sizes.map((value) => ({ value, label: sizeLabel(value) }))}
          />
          : <p className="text-[13px] text-fg-muted">Standard size</p>}
      </div>}

      {!item.is_drink && <Textarea
        label="Item remark (optional)"
        value={remark}
        onValueChange={setRemark}
        maxLength={500}
        minRows={3}
        placeholder="e.g. no onions"
      />}

      <div className="flex items-center justify-between gap-4 rounded-[16px] bg-subtle px-4 py-3">
        <span className="text-sm font-medium text-fg" id="customizer-quantity-label">Quantity</span>
        <div className="flex items-center gap-3" role="group" aria-labelledby="customizer-quantity-label">
          <IconButton aria-label="Decrease quantity" variant="outline" size="lg" disabled={quantity <= 1} onClick={() => setQuantity((value) => value - 1)}><Minus /></IconButton>
          <strong className="min-w-8 text-center text-lg font-semibold tabular-nums" aria-live="polite">{quantity}</strong>
          <IconButton aria-label="Increase quantity" variant="outline" size="lg" disabled={quantity >= 20} onClick={() => setQuantity((value) => value + 1)}><Plus /></IconButton>
        </div>
      </div>
    </div>
  </Sheet>
}
