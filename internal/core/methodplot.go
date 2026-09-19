package core

import "fmt"

type MethodLikelihood struct {
	BandStart int
	BandEnd   int
	Samples   int
	Method1   float64
	Method2   float64
	Method4   float64
	Available bool
}

// MethodLikelihoodForRolls preserves the explicitly recovered v0.6 regression
// bands. The original complete observation table was not present in the
// recovered source bundle, so unknown bands are labelled honestly rather than
// fabricated.
func MethodLikelihoodForRolls(rolls int) MethodLikelihood {
	switch {
	case rolls >= 10 && rolls <= 20:
		return MethodLikelihood{10, 20, 27, 100, 0, 0, true}
	case rolls >= 2 && rolls <= 9:
		return MethodLikelihood{2, 12, 34, 100, 0, 0, true}
	case rolls >= 80 && rolls <= 90:
		return MethodLikelihood{80, 90, 5, 0, 60, 40, true}
	case rolls >= 93 && rolls <= 103:
		// The retail fixture at 98 rolls was Method 2. This is shown as a
		// fixture observation, not a statistical probability.
		return MethodLikelihood{93, 103, 1, 0, 100, 0, true}
	default:
		start := rolls - 5
		if start < 1 {
			start = 1
		}
		return MethodLikelihood{BandStart: start, BandEnd: rolls + 5}
	}
}

func (m MethodLikelihood) Summary(german bool) string {
	if !m.Available {
		if german {
			return fmt.Sprintf("FRLG-Lockduft-Datenplot • %d–%d PID-Rolls • keine eingebettete Stichprobe", m.BandStart, m.BandEnd)
		}
		return fmt.Sprintf("FRLG Sweet Scent data plot • %d–%d PID rolls • no embedded sample", m.BandStart, m.BandEnd)
	}
	if german {
		return fmt.Sprintf("FRLG-Lockduft-Datenplot • %d–%d PID-Rolls • n=%d", m.BandStart, m.BandEnd, m.Samples)
	}
	return fmt.Sprintf("FRLG Sweet Scent data plot • %d–%d PID rolls • n=%d", m.BandStart, m.BandEnd, m.Samples)
}

func (m MethodLikelihood) ProbabilityLine(german bool) string {
	if !m.Available {
		if german {
			return "Beobachtete Methoden-Wahrscheinlichkeit: keine Daten für diesen Bereich"
		}
		return "Observed method likelihood: no data for this band"
	}
	parts := ""
	add := func(name string, v float64) {
		if v <= 0 {
			return
		}
		if parts != "" {
			parts += " • "
		}
		parts += fmt.Sprintf("%s: %.0f%%", name, v)
	}
	add("Method 1", m.Method1)
	add("Method 2", m.Method2)
	add("Method 4", m.Method4)
	if german {
		return "Beobachtete Methoden-Wahrscheinlichkeit: " + parts
	}
	return "Observed method likelihood: " + parts
}
