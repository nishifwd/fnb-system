import { type DrinkPreparation, type OrderLine } from '../api'

function drinkDetails(preparation: DrinkPreparation): string[] {
  return [
    `Size: ${preparation.size}`,
    preparation.temperature && `Temperature: ${preparation.temperature}`,
    preparation.sugar && `Sugar: ${preparation.sugar}`,
    preparation.ice && `Ice: ${preparation.ice}`,
  ].filter((detail): detail is string => Boolean(detail))
}

export function OrderItemList({ items }: { items: OrderLine[] }) {
  return <div className="order-item-list">
    {items.map((item) => <div key={item.id}>
      <strong>{item.quantity} × {item.name}</strong>
      {item.preparation && <div className="order-item-details">
        {drinkDetails(item.preparation).map((detail) => <small key={detail}>{detail}</small>)}
      </div>}
      {item.remark && <div className="order-item-remark"><span>Additional request</span><p>{item.remark}</p></div>}
    </div>)}
  </div>
}
