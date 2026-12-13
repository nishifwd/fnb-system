import { type DrinkPreparation, type OrderLine } from '../api'

function drinkDetails(preparation: DrinkPreparation): string[] {
  return [
    `Size: ${preparation.size}`,
    preparation.temperature && `Temperature: ${preparation.temperature}`,
    preparation.sugar && `Sugar: ${preparation.sugar}`,
    preparation.ice && `Ice: ${preparation.ice}`,
  ].filter((detail): detail is string => Boolean(detail))
}

export function ItemDetails({ item }: { item: OrderLine }) {
  return <>
    {item.preparation && <div className="mt-1.5 grid gap-0.5">
      {drinkDetails(item.preparation).map((detail) => <small key={detail} className="block text-[11px] capitalize leading-[1.5] text-fg-muted">{detail}</small>)}
    </div>}
    {item.remark && <div className="mt-2 grid gap-0.5 break-words rounded-lg bg-warning-soft px-3 py-2 text-warning-text">
      <span className="text-[11px] font-semibold">Additional request</span>
      <p className="text-xs leading-[1.5]">{item.remark}</p>
    </div>}
  </>
}

export function OrderItemList({ items }: { items: OrderLine[] }) {
  return <div className="grid gap-2">
    {items.map((item) => <div key={item.id} className="rounded-xl bg-subtle px-3 py-2.5">
      <strong className="text-sm font-semibold">{item.quantity} × {item.name}</strong>
      <ItemDetails item={item} />
    </div>)}
  </div>
}
