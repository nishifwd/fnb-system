package hr

import (
	"context"
	"strconv"

	"go.laravel.com/model"

	"app/models"
)

// EnsureLeaveTypes creates the starting leave types the first time they are needed. The numbers are only a
// starting point: the owner edits them, and they should match the staff contracts and current law.
func EnsureLeaveTypes(ctx context.Context) error {
	exists, err := model.Query[models.LeaveType]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	eight, fourteen := int64(8), int64(14)
	for _, leaveType := range []models.LeaveType{
		{Name: "Annual leave", DaysPerYear: &eight, IsPaid: true, IsActive: true},
		{Name: "Sick leave", DaysPerYear: &fourteen, IsPaid: true, IsActive: true},
		{Name: "Unpaid leave", IsPaid: false, IsActive: true},
	} {
		if err := model.Create(ctx, &leaveType); err != nil {
			return err
		}
	}

	return nil
}

// Balance is what one person has for one leave type in one year. Remaining is nil when the type has no limit.
type Balance struct {
	Type      models.LeaveType `json:"type"`
	Entitled  *int64           `json:"entitled"`
	Used      int64            `json:"used"`
	Pending   int64            `json:"pending"`
	Remaining *int64           `json:"remaining"`
}

// Balances counts approved and pending days by the year each leave starts in.
func Balances(ctx context.Context, employeeID int64, year int) ([]Balance, error) {
	types, err := model.Query[models.LeaveType]().WhereEq("is_active", true).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	requests, err := model.Query[models.LeaveRequest]().
		WhereEq("employee_id", employeeID).
		WhereGe("start_date", strconv.Itoa(year)+"-01-01").WhereLe("start_date", strconv.Itoa(year)+"-12-31").
		WhereIn("status", []string{models.LeavePending, models.LeaveApproved}).Get(ctx)
	if err != nil {
		return nil, err
	}

	balances := make([]Balance, 0, len(types))
	for _, leaveType := range types {
		balance := Balance{Type: leaveType, Entitled: leaveType.DaysPerYear}
		for _, request := range requests {
			if request.LeaveTypeID != leaveType.ID {
				continue
			}
			if request.Status == models.LeaveApproved {
				balance.Used += request.Days
			} else {
				balance.Pending += request.Days
			}
		}
		if leaveType.DaysPerYear != nil {
			left := *leaveType.DaysPerYear - balance.Used - balance.Pending
			balance.Remaining = &left
		}
		balances = append(balances, balance)
	}

	return balances, nil
}

// Overlaps reports whether the employee already has pending or approved leave touching these dates.
func Overlaps(ctx context.Context, employeeID int64, start, end string, ignore int64) (bool, error) {
	return model.Query[models.LeaveRequest]().
		WhereEq("employee_id", employeeID).WhereNe("id", ignore).
		WhereIn("status", []string{models.LeavePending, models.LeaveApproved}).
		WhereLe("start_date", end).WhereGe("end_date", start).Exists(ctx)
}
