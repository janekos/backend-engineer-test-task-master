package enums

type Calculation int

var CalculationEnum = struct {
	Ticket Calculation
	Period Calculation
}{
	Ticket: 0,
	Period: 1,
}

func (p Calculation) String() string {
	return [...]string{
		"Ticket",
		"Period"}[p]
}
