package model

// MathFor follows the integer operations and clamps used by FRLG. TextFlee and
// BaitFlee are inclusive survival minima for High16(state)%100, not stay odds.
func MathFor(species Species, profile Profile) CatchMath {
	base := species.CatchRate * 100 / 1275
	bait := base / 2
	if bait < 3 {
		bait = 3
	}
	final := bait * 2
	if final > 20 {
		final = 20
	}
	escape := species.FleeRate * 100 / 1275
	if escape < 2 {
		escape = 2
	}
	afterBait := escape
	if !profile.JapaneseFlee {
		afterBait /= 4
		if afterBait == 0 {
			afterBait = 1
		}
	}
	return CatchMath{
		BaseFactor: base, BaitFactor: bait, FinalFactor: final,
		BaseThreshold:  ThresholdFromFactor(base),
		BaitThreshold:  ThresholdFromFactor(bait),
		FinalThreshold: ThresholdFromFactor(final),
		TextFlee:       escape * 5, BaitFlee: afterBait * 5,
	}
}

// ThresholdFromFactor computes the strict High16 comparison threshold, retaining
// every intermediate integer division. Equality fails a shake check.
func ThresholdFromFactor(factor int) int {
	if factor <= 0 {
		return 0
	}
	effectiveRate := factor * 1275 / 100
	odds := (effectiveRate * 15 / 10) / 3
	if odds <= 0 {
		return 0
	}
	denominator := integerSqrt(integerSqrt(16711680 / odds))
	if denominator == 0 {
		return 65536
	}
	threshold := 1048560 / denominator
	if threshold > 65536 {
		return 65536
	}
	return threshold
}

func integerSqrt(value int) int {
	if value <= 0 {
		return 0
	}
	x := value
	y := (x + 1) / 2
	for y < x {
		x = y
		y = (x + value/x) / 2
	}
	return x
}
