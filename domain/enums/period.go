package enums

type Period int

var PeriodEnum = struct {
	Year  Period
	Month Period
	Week  Period
	Day   Period
}{
	Year:  0,
	Month: 1,
	Week:  2,
	Day:   3,
}

func (p Period) String() string {
	return [...]string{
		"Year",
		"Month",
		"Week",
		"Day"}[p]
}
