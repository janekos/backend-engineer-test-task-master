package enums

type Period int

const (
	PeriodYear Period = iota
	PeriodMonth
	PeriodWeek
	PeriodDay
)

func (p Period) String() string {
	switch p {
	case PeriodYear:
		return "Year"
	case PeriodMonth:
		return "Month"
	case PeriodWeek:
		return "Week"
	case PeriodDay:
		return "Day"
	default:
		return "Unknown"
	}
}
