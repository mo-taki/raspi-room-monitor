package nagios

const (
	OK       = 0
	Warning  = 1
	Critical = 2
	Unknown  = 3
)

func Evaluate(value, warn, crit int) int {
	var n int
	if value >= crit {
		n = Critical
	} else if value >= warn {
		n = Warning
	} else {
		n = OK
	}
	return n
}
