package security

import "time"

func SameBusinessDay(transactionTime, now time.Time, loc *time.Location) bool {
	tx := transactionTime.In(loc)
	current := now.In(loc)
	return tx.Year() == current.Year() && tx.YearDay() == current.YearDay()
}
