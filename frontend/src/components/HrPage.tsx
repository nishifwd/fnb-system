import { useState } from 'react'
import { Tabs } from './uistacks/tabs'
import { HrAttendance } from './HrAttendance'
import { HrEmployees } from './HrEmployees'
import { HrLeave } from './HrLeave'
import { HrRoster } from './HrRoster'

/** HR: Employees, Roster, Leave and Attendance. Only the owner sees pay data, sets PINs and registers the clock-in tablet. */
export function HrPage({ isOwner, currency }: { isOwner: boolean, currency: string }) {
  const [tab, setTab] = useState('employees')

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <Tabs label="HR sections" value={tab} onValueChange={setTab} items={[{ value: 'employees', label: 'Employees' }, { value: 'roster', label: 'Roster' }, { value: 'leave', label: 'Leave' }, { value: 'attendance', label: 'Attendance' }]} />
      {tab === 'employees' && <HrEmployees canManage={isOwner} currency={currency} />}
      {tab === 'roster' && <HrRoster />}
      {tab === 'leave' && <HrLeave canManage={isOwner} />}
      {tab === 'attendance' && <HrAttendance canManage={isOwner} />}
    </div>
  )
}
