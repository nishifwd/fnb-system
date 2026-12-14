import type { LeaveStatus } from '../api'
import { Badge, type BadgeTone } from './uistacks/badge'

const statusInfo: Record<LeaveStatus, { label: string, tone: BadgeTone }> = {
  pending: { label: 'Waiting', tone: 'warning' },
  approved: { label: 'Approved', tone: 'success' },
  rejected: { label: 'Rejected', tone: 'danger' },
  cancelled: { label: 'Cancelled', tone: 'neutral' },
}

export function LeaveStatusBadge({ status }: { status: LeaveStatus }) {
  return <Badge tone={statusInfo[status].tone} size="sm">{statusInfo[status].label}</Badge>
}
