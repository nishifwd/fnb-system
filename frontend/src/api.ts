export type BusinessProfile = {
  id: number
  name: string
  phone: string | null
  address: string | null
  currency: string
  service_mode: 'dine_in' | 'takeaway' | 'both'
  service_charge_rate: string
  tax_rate: string
  has_payment_qr: boolean
  brand_color: string
  has_logo: boolean
  timezone: string
  opening_hours: OpeningHours | null
  halal_status: HalalStatus
  halal_note: string | null
  about: string | null
}
export const dayKeys = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'] as const
export type DayKey = typeof dayKeys[number]
export type DayHours = { closed: boolean, open: string | null, close: string | null }
export type OpeningHours = Record<DayKey, DayHours>
export type HalalStatus = 'certified' | 'muslim_friendly' | 'no_pork_no_lard' | 'not_stated'
export type EmploymentType = 'full_time' | 'part_time' | 'contract'
export type PayBasis = 'monthly' | 'hourly'
export type Employee = {
  id: number
  user_id: number | null
  login_email: string | null
  name: string
  position: string | null
  employment_type: EmploymentType
  pay_basis: PayBasis
  phone: string | null
  emergency_contact_name: string | null
  emergency_contact_phone: string | null
  start_date: string | null
  end_date: string | null
  is_active: boolean
  has_pin: boolean
  /** True only when the server sent the sensitive fields below (owner opening one employee). */
  sensitive: boolean
  rate_cents?: number
  ic_number?: string | null
  bank_name?: string | null
  bank_account?: string | null
  notes?: string | null
}
export type EmployeeInput = {
  name: string
  user_id: number | null
  position: string | null
  employment_type: EmploymentType
  pay_basis: PayBasis
  rate_cents: number
  phone: string | null
  emergency_contact_name: string | null
  emergency_contact_phone: string | null
  ic_number: string | null
  bank_name: string | null
  bank_account: string | null
  start_date: string | null
  end_date: string | null
  notes: string | null
  is_active: boolean
}

export type AttendanceFlag = 'missing_clock_out' | 'long_shift' | 'very_short' | 'corrected' | 'late' | 'left_early' | 'off_roster'

/** A planned shift. `work_date` is YYYY-MM-DD and the times are HH:MM, all on the shop's clock. Drafts have no `published_at`. */
export type Shift = { id: number, employee_id: number, work_date: string, start_time: string, end_time: string, note: string | null, published_at: string | null }
export type ShiftInput = { employee_id: number, work_date: string, start_time: string, end_time: string, note: string | null }
export type RosterLeave = { employee_id: number, start_date: string, end_date: string, leave_type: string }
export type RosterWeek = { week_start: string, dates: string[], employees: { id: number, name: string, position: string | null }[], shifts: Shift[], drafts: number, leave: RosterLeave[] }

export type LeaveType = { id: number, name: string, days_per_year: number | null, is_paid: boolean, is_active: boolean }
export type LeaveTypeInput = { name: string, days_per_year: number | null, is_paid: boolean, is_active: boolean }
export type LeaveStatus = 'pending' | 'approved' | 'rejected' | 'cancelled'
export type LeaveRequest = { id: number, employee_id: number, employee_name: string, leave_type_id: number, leave_type: string, start_date: string, end_date: string, days: number, reason: string | null, status: LeaveStatus, decision_note: string | null, decided_at: string | null, created_at: string }
export type LeaveBalance = { type: LeaveType, entitled: number | null, used: number, pending: number, remaining: number | null }
export type MyLeave = { linked: boolean, name?: string, balances: LeaveBalance[], requests: LeaveRequest[] }
export type LeaveInbox = { pending: LeaveRequest[], decided: LeaveRequest[] }
export type LeaveRequestInput = { leave_type_id: number, start_date: string, end_date: string, days: number, reason: string | null }
export type MyShifts = { linked: boolean, name?: string, shifts: Shift[] }
export type AttendanceEntry = {
  id: number
  employee_id: number
  employee_name: string
  clock_in_at: string
  clock_out_at: string | null
  minutes: number
  flags: AttendanceFlag[]
  has_in_photo: boolean
  has_out_photo: boolean
  original_clock_in_at: string | null
  original_clock_out_at: string | null
  correction_reason: string | null
  corrected_at: string | null
}
export type AttendanceInput = { employee_id: number, clock_in_at: string, clock_out_at: string | null, reason: string }
export type KioskDevice = { id: number, name: string, last_seen_at: string | null, revoked_at: string | null, created_at: string }
export type KioskPerson = { id: number, name: string, clocked_in: boolean }

export type FaqEntry = { id: number, question: string, answer: string, is_active: boolean, sort_order: number }
export type FaqInput = Omit<FaqEntry, 'id' | 'sort_order'>
export type UnansweredQuestion = { id: number, question: string, asked_at: string }
export type ReservationStatus = 'confirmed' | 'seated' | 'cancelled' | 'no_show'
export type Reservation = { id: number, reference: string, customer_name: string, phone: string, party_size: number, date: string, time: string, day: string, table_label: string | null, status: ReservationStatus, source: 'staff' | 'chatbot', note: string | null }
export type ReservationInput = { customer_name: string, phone: string, party_size: number, date: string, time: string, note: string | null }
export type ChatInfo = { business_name: string, brand_color: string, phone: string | null, bookings_enabled: boolean }
export type ChatBooking = { reference: string, customer_name: string, party_size: number, date: string, time: string, day: string, status: ReservationStatus, note: string | null }
export type ChatResponse = { conversation_id: string, reply: string, booking: ChatBooking | null, offline: boolean }
export type Branding = { name: string, brand_color: string, logo_version: string | null }
export type StoreItem = { id: number, name: string, description: string | null, price: string, image_url: string | null, is_drink: boolean }
export type StoreDay = { day: DayKey, label: string, open: string | null, close: string | null }
export type Storefront = {
  name: string
  about: string | null
  phone: string | null
  address: string | null
  currency: string
  brand_color: string
  logo_url: string | null
  halal: { label: string | null, note: string | null }
  hours: StoreDay[]
  today: DayKey
  local_time: string
  open_now: boolean
  status_text: string | null
  bookings_enabled: boolean
  best_sellers: string[]
  menu: { name: string, items: StoreItem[] }[]
}

export type StaffRole = 'owner' | 'manager' | 'waiter' | 'kitchen'
export type StaffUser = { id: number, name: string, email: string, role: StaffRole }
export type StaffUpdate = { name: string, email: string, role?: Exclude<StaffRole, 'owner'> }
export type StaffInput = { name: string, email: string, role: Exclude<StaffRole, 'owner'>, password: string }
export type ServiceTable = DiningTable & { area: string, visit: { id: number, paid: boolean } | null }
export type DrinkSize = 'small' | 'standard' | 'large'
export type DrinkOptions = { temperature: boolean, sugar: boolean, ice: boolean, sizes: DrinkSize[] }
export const defaultDrinkOptions = (): DrinkOptions => ({ temperature: false, sugar: false, ice: false, sizes: ['standard'] })
export type ServiceMenuItem = { id: number, name: string, description: string | null, image_url: string | null, price: string, category: string, is_drink: boolean, drink_options: DrinkOptions | null }
export type ServiceCatalog = { tables: ServiceTable[], areas: FloorArea[], layout: FloorLayout, menu: ServiceMenuItem[], currency: string, service_mode: BusinessProfile['service_mode'] }
export type OrderStatus = 'placed' | 'preparing' | 'ready' | 'served'
type SugarLevel = 'standard' | 'less' | 'more'
type IceLevel = 'normal' | 'less' | 'none'
export type DrinkPreparation =
  { temperature: 'hot' | 'iced' | null, sugar: SugarLevel | null, ice: IceLevel | null, size: DrinkSize }
export function preparationLabel(preparation: DrinkPreparation | null): string {
  if (!preparation) return ''
  return [
    `${preparation.size[0].toUpperCase()}${preparation.size.slice(1)} size`,
    preparation.temperature && (preparation.temperature === 'iced' ? 'Iced' : 'Hot'),
    preparation.sugar && `${preparation.sugar} sugar`,
    preparation.ice && `${preparation.ice} ice`,
  ].filter(Boolean).join(' · ')
}
export type OrderLine = { id: number, menu_item_id: number | null, name: string, unit_price: string, quantity: number, line_total: string, preparation: DrinkPreparation | null, remark: string | null, is_drink: boolean, status: OrderStatus }
export type OrderItemInput = { menu_item_id: number, quantity: number, remark?: string | null, temperature?: 'hot' | 'iced', sugar?: SugarLevel, ice?: IceLevel, size?: DrinkSize }
export type ServiceOrder = { id: number, dining_table_id: number | null, table_label: string | null, order_type: 'dine_in' | 'takeaway', source: 'staff' | 'customer_qr', pickup_name: string | null, status: OrderStatus, total: string, currency: string, grand_total: string | null, paid_at: string | null, note: string | null, created_at: string, items: OrderLine[] }
export type CustomerCatalog = { business_name: string, table: { label: string, visit_open: boolean }, currency: string, menu: ServiceMenuItem[] }
export type CustomerReceipt = { items: { id: number, name: string, quantity: number, line_total: string, preparation: DrinkPreparation | null, remark: string | null }[], bill: Bill }
/** `receipt` is present once staff have recorded the payment. */
export type CustomerOrder = { id: number, status: OrderStatus, total: string, currency: string, can_pay_online?: boolean, receipt?: CustomerReceipt }
export type CustomerOrderInput = { order_key: string, expected_total: string, note: string | null, items: OrderItemInput[] }
export type TableBill = { visit_id: number, table_label: string, number: string, currency: string, subtotal: string, discount_amount: string, service_charge_amount: string, tax_amount: string, grand_total: string, payment_qr_available: boolean, payment_method: PaymentMethod | null, payment_reference: string | null, paid_at: string | null, orders: BillingDetail[] }
export type PaymentMethod = 'cash' | 'card' | 'qr' | 'e_wallet' | 'online'
/** What staff can record themselves; "online" only ever comes from Billplz. */
export type StaffPaymentMethod = Exclude<PaymentMethod, 'e_wallet' | 'online'>
export type Bill = {
  number: string
  business: { name: string, phone: string | null, address: string | null }
  currency: string
  destination: string
  subtotal: string
  discount_amount: string
  service_charge_rate: string
  service_charge_amount: string
  tax_rate: string
  tax_amount: string
  grand_total: string
  payment_method: PaymentMethod | null
  payment_reference: string | null
  payment_qr_available: boolean
  paid_at: string | null
}
export type BillingDetail = { order: ServiceOrder, bill: Bill, online_issue?: string }
export type BillingHistory = { orders: ServiceOrder[], page: number, pages: number, total: number }
export type RevenueSummary = {
  currency: string
  total: string
  last_7_days: string
  last_30_days: string
  paid_orders: number
  methods: { method: PaymentMethod | null, total: string, orders: number }[]
}
export type DashboardSummary = { currencies: RevenueSummary[] }

/** Labels can already say "Table 4"; short ones like "T4" or "4" still get the word in front. */
export function tableName(label: string): string {
  return /^table\b/i.test(label.trim()) ? label : `Table ${label}`
}

export function orderDestination(order: ServiceOrder): string {
  return order.order_type === 'takeaway'
    ? `Takeaway${order.pickup_name ? ` · ${order.pickup_name}` : ''}`
    : `${tableName(order.table_label ?? '?')}`
}

export class ApiError extends Error {
  status: number
  constructor(message: string, status: number) { super(message); this.status = status }
}

let csrfToken = ''
let csrfRequest: Promise<void> | null = null

export type MenuCategory = {
  id: number
  name: string
  sort_order: number
  is_active: boolean
}

export type MenuItem = {
  id: number
  menu_category_id: number
  name: string
  description: string | null
  image_url: string | null
  price: string
  is_available: boolean
  is_drink: boolean
  drink_options: DrinkOptions | null
  sort_order: number
}

export type DiningTable = {
  id: number
  /** null means the table is not on the floor plan (it still appears in the table grid). */
  floor_area_id: number | null
  label: string
  capacity: number
  shape: 'round' | 'square' | 'rectangle'
  rotation: 0 | 90 | 180 | 270
  position_x: string
  position_y: string
  qr_enabled: boolean
  qr_token: string
}

export type FloorArea = {
  id: number
  name: string
  sort_order: number
  position_x: string
  position_y: string
  width: string
  height: string
}

export type FloorLayout = {
  entrance_x: string
  entrance_y: string
}

export type BusinessInput = Omit<BusinessProfile, 'id' | 'has_payment_qr' | 'has_logo'>
export type CategoryInput = Omit<MenuCategory, 'id' | 'sort_order'>
export type AreaInput = Omit<FloorArea, 'id' | 'position_x' | 'position_y' | 'width' | 'height'> & {
  position_x: number
  position_y: number
  width: number
  height: number
}
export type ItemInput = Omit<MenuItem, 'id' | 'image_url' | 'price' | 'sort_order'> & { price: number }
export type TableInput = Omit<DiningTable, 'id' | 'position_x' | 'position_y' | 'qr_enabled' | 'qr_token'> & {
  position_x: number
  position_y: number
}

async function request<T>(path: string, method = 'GET', payload?: unknown, extraHeaders: Record<string, string> = {}): Promise<T> {
  if (method !== 'GET' && !csrfToken) await api.csrf()
  let response: Response
  try {
    response = await fetch(`/api/v1${path}`, {
      method,
      headers: {
        Accept: 'application/json',
        ...extraHeaders,
        ...(payload === undefined || payload instanceof FormData ? {} : { 'Content-Type': 'application/json' }),
        ...(method === 'GET' ? {} : { 'X-CSRF-TOKEN': csrfToken }),
      },
      body: payload === undefined ? undefined : payload instanceof FormData ? payload : JSON.stringify(payload),
    })
  } catch {
    throw new Error('Cannot reach the server. Start the backend on port 8001.')
  }

  if (response.status === 204) {
    return undefined as T
  }

  const body: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    if (typeof body === 'object' && body !== null && 'message' in body && typeof body.message === 'string') {
      throw new ApiError(body.message, response.status)
    }
    throw new ApiError(`Request failed (${response.status}).`, response.status)
  }
  if (typeof body !== 'object' || body === null || !('data' in body)) {
    throw new Error('The server returned an unexpected response.')
  }
  return body.data as T
}

export const api = {
  csrf: () => {
    csrfRequest ??= request<{ token: string }>('/auth/csrf')
      .then((result) => { csrfToken = result.token })
      .finally(() => { csrfRequest = null })
    return csrfRequest
  },
  me: () => request<StaffUser>('/auth/me'),
  login: async (email: string, password: string) => {
    const result = await request<{ user: StaffUser, csrf_token: string }>('/auth/login', 'POST', { email, password })
    csrfToken = result.csrf_token
    return result.user
  },
  logout: async () => {
    const result = await request<{ csrf_token: string }>('/auth/logout', 'POST')
    csrfToken = result.csrf_token
  },
  staff: () => request<StaffUser[]>('/staff'),
  branding: () => request<Branding>('/business/branding'),
  dashboard: () => request<DashboardSummary>('/dashboard'),
  createStaff: (data: StaffInput) => request<StaffUser>('/staff', 'POST', data),
  updateStaff: (id: number, data: StaffUpdate) => request<StaffUser>(`/staff/${id}`, 'PUT', data),
  deleteStaff: (id: number) => request<void>(`/staff/${id}`, 'DELETE'),
  resetStaffPassword: (id: number, password: string) => request<void>(`/staff/${id}/password`, 'PUT', { password }),
  changePassword: (current_password: string, password: string) => request<void>('/auth/password', 'PUT', { current_password, password }),
  serviceCatalog: () => request<ServiceCatalog>('/service/catalog'),
  orders: () => request<ServiceOrder[]>('/orders'),
  placeOrder: (data: { order_type: 'dine_in' | 'takeaway', dining_table_id?: number, pickup_name?: string | null, note: string | null, items: OrderItemInput[] }) =>
    request<ServiceOrder>('/orders', 'POST', data),
  customerCatalog: (token: string) => request<CustomerCatalog>(`/customer/tables/${encodeURIComponent(token)}/catalog`),
  placeCustomerOrder: (token: string, data: CustomerOrderInput) =>
    request<CustomerOrder>(`/customer/tables/${encodeURIComponent(token)}/orders`, 'POST', data),
  payOnline: (token: string, key: string, data: { name: string, contact: string }) =>
    request<{ url: string }>(`/customer/tables/${encodeURIComponent(token)}/orders/${encodeURIComponent(key)}/pay-online`, 'POST', data),
  confirmOnlinePayment: (token: string, key: string, params: Record<string, string>) =>
    request<void>(`/customer/tables/${encodeURIComponent(token)}/orders/${encodeURIComponent(key)}/pay-online/confirm`, 'POST', { params }),
  customerOrderStatus: (token: string, key: string) =>
    request<CustomerOrder>(`/customer/tables/${encodeURIComponent(token)}/orders/${encodeURIComponent(key)}`),
  updateOrderStatus: (id: number, status: OrderStatus) => request<ServiceOrder>(`/orders/${id}/status`, 'PATCH', { status }),
  updateStationStatus: (id: number, station: 'food' | 'drinks', status: 'preparing' | 'ready') =>
    request<ServiceOrder>(`/orders/${id}/stations/${station}/status`, 'PATCH', { status }),
  updateItemStatus: (orderId: number, itemId: number, status: 'preparing' | 'ready' | 'served') =>
    request<ServiceOrder>(`/orders/${orderId}/items/${itemId}/status`, 'PATCH', { status }),
  billingOrders: (filter: 'all' | 'unpaid' | 'paid', page: number) =>
    request<BillingHistory>(`/billing/orders?filter=${filter}&page=${page}`),
  billingOrder: (id: number, discountAmount = '0') =>
    request<BillingDetail>(`/billing/orders/${id}?discount_amount=${encodeURIComponent(discountAmount)}`),
  payOrder: (id: number, paymentMethod: StaffPaymentMethod, discountAmount: string, expectedGrandTotal: string, paymentReference: string | null) =>
    request<BillingDetail>(`/billing/orders/${id}/payment`, 'POST', {
      payment_method: paymentMethod,
      discount_amount: discountAmount,
      expected_grand_total: expectedGrandTotal,
      payment_reference: paymentReference,
      ...(paymentMethod === 'cash' ? {} : { confirmed_payment: true }),
    }),
  openTableVisit: (id: number) => request<{ id: number, table_id: number }>(`/tables/${id}/visit`, 'POST'),
  closeTableVisit: (id: number) => request<void>(`/tables/${id}/visit`, 'DELETE'),
  tableVisitBill: (id: number, discountAmount = '0') => request<TableBill>(`/table-visits/${id}/bill?discount_amount=${encodeURIComponent(discountAmount)}`),
  payTableVisit: (id: number, paymentMethod: StaffPaymentMethod, discountAmount: string, expectedGrandTotal: string, paymentReference: string | null) =>
    request<TableBill>(`/table-visits/${id}/payment`, 'POST', { payment_method: paymentMethod, discount_amount: discountAmount, expected_grand_total: expectedGrandTotal, payment_reference: paymentReference, ...(paymentMethod === 'cash' ? {} : { confirmed_payment: true }) }),
  uploadPaymentQr: (file: File) => {
    const form = new FormData()
    form.append('qr', file)
    return request<BusinessProfile>('/business/payment-qr', 'POST', form)
  },
  removePaymentQr: () => request<void>('/business/payment-qr', 'DELETE'),
  uploadLogo: (file: File) => {
    const form = new FormData()
    form.append('logo', file)
    return request<BusinessProfile>('/business/logo', 'POST', form)
  },
  removeLogo: () => request<void>('/business/logo', 'DELETE'),
  health: async () => {
    const response = await fetch('/api/v1/health')
    const body: unknown = await response.json()
    if (!response.ok || typeof body !== 'object' || body === null || !('status' in body) || body.status !== 'ok') {
      throw new Error('The server health check failed.')
    }
  },
  business: () => request<BusinessProfile | null>('/business'),
  saveBusiness: (data: BusinessInput) => request<BusinessProfile>('/business', 'PUT', data),
  categories: () => request<MenuCategory[]>('/categories'),
  saveCategory: (data: CategoryInput, id?: number) =>
    request<MenuCategory>(id ? `/categories/${id}` : '/categories', id ? 'PUT' : 'POST', data),
  deleteCategory: (id: number) => request<void>(`/categories/${id}`, 'DELETE'),
  items: () => request<MenuItem[]>('/items'),
  saveItem: (data: ItemInput, id?: number) =>
    request<MenuItem>(id ? `/items/${id}` : '/items', id ? 'PUT' : 'POST', data),
  deleteItem: (id: number) => request<void>(`/items/${id}`, 'DELETE'),
  uploadItemImage: (id: number, file: File) => {
    const form = new FormData()
    form.append('image', file)
    return request<MenuItem>(`/items/${id}/image`, 'POST', form)
  },
  removeItemImage: (id: number) => request<void>(`/items/${id}/image`, 'DELETE'),
  areas: () => request<FloorArea[]>('/areas'),
  saveArea: (data: AreaInput, id?: number) =>
    request<FloorArea>(id ? `/areas/${id}` : '/areas', id ? 'PUT' : 'POST', data),
  deleteArea: (id: number) => request<void>(`/areas/${id}`, 'DELETE'),
  layout: () => request<FloorLayout>('/layout'),
  saveLayout: (data: FloorLayout) => request<FloorLayout>('/layout', 'PUT', data),
  tables: () => request<DiningTable[]>('/tables'),
  saveTable: (data: TableInput, id?: number) =>
    request<DiningTable>(id ? `/tables/${id}` : '/tables', id ? 'PUT' : 'POST', data),
  deleteTable: (id: number) => request<void>(`/tables/${id}`, 'DELETE'),
  createTables: (data: { count: number, prefix: string, capacity: number }) => request<DiningTable[]>('/tables/batch', 'POST', data),
  employees: () => request<Employee[]>('/hr/employees'),
  employee: (id: number) => request<Employee>(`/hr/employees/${id}`),
  saveEmployee: (data: EmployeeInput, id?: number) => request<Employee>(id ? `/hr/employees/${id}` : '/hr/employees', id ? 'PUT' : 'POST', data),
  deleteEmployee: (id: number) => request<void>(`/hr/employees/${id}`, 'DELETE'),
  importStaffAsEmployees: () => request<{ created: number }>('/hr/employees/import-staff', 'POST'),
  setEmployeePin: (id: number, pin: string) => request<void>(`/hr/employees/${id}/pin`, 'PUT', { pin }),
  attendance: (date: string) => request<{ date: string, entries: AttendanceEntry[] }>(`/hr/attendance?date=${encodeURIComponent(date)}`),
  saveAttendance: (data: AttendanceInput, id?: number) => request<AttendanceEntry>(id ? `/hr/attendance/${id}` : '/hr/attendance', id ? 'PUT' : 'POST', data),
  roster: (week: string) => request<RosterWeek>(`/hr/roster?week=${encodeURIComponent(week)}`),
  saveShift: (data: ShiftInput, id?: number) => request<Shift>(id ? `/hr/shifts/${id}` : '/hr/shifts', id ? 'PUT' : 'POST', data),
  deleteShift: (id: number) => request<void>(`/hr/shifts/${id}`, 'DELETE'),
  publishRoster: (week: string) => request<{ published: number }>('/hr/roster/publish', 'POST', { week }),
  copyRoster: (fromWeek: string, toWeek: string) => request<{ created: number, skipped: number }>('/hr/roster/copy', 'POST', { from_week: fromWeek, to_week: toWeek }),
  leaveInbox: () => request<LeaveInbox>('/hr/leave'),
  decideLeave: (id: number, decision: 'approved' | 'rejected', note: string | null) => request<LeaveRequest>(`/hr/leave/${id}`, 'PUT', { decision, note }),
  leaveTypes: () => request<LeaveType[]>('/hr/leave-types'),
  saveLeaveType: (data: LeaveTypeInput, id?: number) => request<LeaveType>(id ? `/hr/leave-types/${id}` : '/hr/leave-types', id ? 'PUT' : 'POST', data),
  myLeave: () => request<MyLeave>('/my/leave'),
  requestLeave: (data: LeaveRequestInput) => request<LeaveRequest>('/my/leave', 'POST', data),
  cancelLeave: (id: number) => request<void>(`/my/leave/${id}`, 'DELETE'),
  myShifts: () => request<MyShifts>('/my/shifts'),
  kioskDevices: () => request<KioskDevice[]>('/hr/kiosk-devices'),
  registerKioskDevice: (name: string) => request<{ device: KioskDevice, token: string }>('/hr/kiosk-devices', 'POST', { name }),
  revokeKioskDevice: (id: number) => request<void>(`/hr/kiosk-devices/${id}`, 'DELETE'),
  kioskPeople: (token: string) => request<{ device: string, people: KioskPerson[] }>('/kiosk/people', 'GET', undefined, { 'X-Kiosk-Token': token }),
  kioskPunch: (token: string, employeeId: number, pin: string, action: 'in' | 'out', photo: Blob) => {
    const form = new FormData()
    form.set('employee_id', String(employeeId))
    form.set('pin', pin)
    form.set('action', action)
    form.set('photo', photo, 'selfie.jpg')
    return request<{ action: 'in' | 'out', name: string, at: string }>('/kiosk/punch', 'POST', form, { 'X-Kiosk-Token': token })
  },
  faqs: () => request<FaqEntry[]>('/faqs'),
  saveFaq: (data: FaqInput, id?: number) => request<FaqEntry>(id ? `/faqs/${id}` : '/faqs', id ? 'PUT' : 'POST', data),
  deleteFaq: (id: number) => request<void>(`/faqs/${id}`, 'DELETE'),
  unansweredQuestions: () => request<UnansweredQuestion[]>('/faqs/unanswered'),
  reservations: (date: string) => request<{ date: string, reservations: Reservation[] }>(`/reservations?date=${encodeURIComponent(date)}`),
  createReservation: (data: ReservationInput) => request<Reservation>('/reservations', 'POST', data),
  updateReservationStatus: (id: number, status: Exclude<ReservationStatus, 'confirmed'>) =>
    request<Reservation>(`/reservations/${id}/status`, 'PATCH', { status }),
  chatInfo: () => request<ChatInfo>('/customer/chat/info'),
  storefront: () => request<Storefront>('/customer/store'),
  sendChat: (data: { conversation_id: string | null, message: string, table_token: string | null }) =>
    request<ChatResponse>('/customer/chat', 'POST', data),
  setTableQrEnabled: (id: number, qrEnabled: boolean) => request<DiningTable>(`/tables/${id}/qr`, 'PATCH', { qr_enabled: qrEnabled }),
  rotateTableQr: (id: number) => request<DiningTable>(`/tables/${id}/qr/rotate`, 'POST'),
}
