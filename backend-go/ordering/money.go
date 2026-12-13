package ordering

import (
	"strconv"
	"time"

	"go.laravel.com/numeric"
)

// Cents returns amount in whole cents, rounded half away from zero.
func Cents(amount numeric.Decimal) int64 {
	cents, _ := strconv.ParseInt(amount.Mul(numeric.FromInt(100)).Round(0).String(), 10, 64)

	return cents
}

func FromCents(cents int64) numeric.Decimal {
	return numeric.New(cents, 2)
}

// ISO formats a moment the way Carbon's toIso8601String does.
func ISO(moment time.Time) string {
	return moment.UTC().Format("2006-01-02T15:04:05-07:00")
}

func ISOPointer(moment *time.Time) *string {
	if moment == nil {
		return nil
	}

	return new(ISO(*moment))
}

func RoundPointer(amount *numeric.Decimal) *numeric.Decimal {
	if amount == nil {
		return nil
	}

	return new(amount.Round(2))
}
