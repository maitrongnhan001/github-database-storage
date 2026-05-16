package branching

import "time"

func Name(prefix string, date time.Time) string {
	return prefix + date.Format("02-01-2006")
}
