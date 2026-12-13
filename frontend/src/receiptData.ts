import { preparationLabel, tableName, type Bill, type DrinkPreparation, type PaymentMethod, type TableBill } from './api'

/** One on-screen receipt for both a single order and a whole table. Digital first: it reads well on a phone, and "Save as PDF" prints the same card. */
export type ReceiptData = {
  business: { name: string, address: string | null, phone: string | null }
  number: string
  /** Where it was served: "Table 4", "Takeaway · Priya". */
  place: string
  currency: string
  groups: { heading: string | null, items: { id: number, quantity: number, name: string, notes: string[], total: string }[] }[]
  subtotal: string
  discount: string
  serviceCharge: { rate: string, amount: string }
  tax: { rate: string, amount: string }
  total: string
  paidAt: string | null
  method: PaymentMethod | null
  reference: string | null
}

export const methodNames: Record<PaymentMethod, string> = { cash: 'Cash', card: 'Card', qr: 'QR payment', e_wallet: 'E-wallet', online: 'Paid online' }

function notesOf(item: { preparation: DrinkPreparation | null, remark: string | null }): string[] {
  return [item.preparation ? preparationLabel(item.preparation) : '', item.remark ? `Note: ${item.remark}` : ''].filter(Boolean)
}

function shared(bill: Bill | TableBill) {
  return {
    number: bill.number,
    currency: bill.currency,
    subtotal: bill.subtotal,
    discount: bill.discount_amount,
    total: bill.grand_total,
    paidAt: bill.paid_at,
    method: bill.payment_method,
    reference: bill.payment_reference,
  }
}

type Line = { id: number, quantity: number, name: string, line_total: string, preparation: DrinkPreparation | null, remark: string | null }

const lineOf = (item: Line) => ({ id: item.id, quantity: item.quantity, name: item.name, notes: notesOf(item), total: item.line_total })

/** One order's lines and bill: used for staff Billing and for the guest's own phone. */
export function receiptOfOrder({ items, bill }: { items: Line[], bill: Bill }): ReceiptData {
  return {
    ...shared(bill),
    business: bill.business,
    place: bill.destination,
    groups: [{ heading: null, items: items.map(lineOf) }],
    serviceCharge: { rate: bill.service_charge_rate, amount: bill.service_charge_amount },
    tax: { rate: bill.tax_rate, amount: bill.tax_amount },
  }
}

export function receiptOfTable(bill: TableBill): ReceiptData {
  const first = bill.orders[0]?.bill
  const sum = (pick: (entry: Bill) => string) => bill.orders.reduce((total, entry) => total + Number(pick(entry.bill)), 0).toFixed(2)
  return {
    ...shared(bill),
    business: first?.business ?? { name: 'Receipt', address: null, phone: null },
    place: tableName(bill.table_label),
    groups: bill.orders.map(({ order }) => ({ heading: bill.orders.length > 1 ? `Order #${order.id}` : null, items: order.items.map(lineOf) })),
    serviceCharge: { rate: first?.service_charge_rate ?? '0', amount: sum((entry) => entry.service_charge_amount) },
    tax: { rate: first?.tax_rate ?? '0', amount: sum((entry) => entry.tax_amount) },
  }
}
