package enums

type Calculation int

const (
	CalculationTicket Calculation = iota
	CalculationPeriod
)

func (c Calculation) String() string {
	switch c {
	case CalculationTicket:
		return "Ticket"
	case CalculationPeriod:
		return "Period"
	default:
		return "Unknown"
	}
}
