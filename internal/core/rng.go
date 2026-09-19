package core

const (
	LCGMultiplier uint32 = 0x41C64E6D
	LCGIncrement  uint32 = 0x00006073
	LCGInverse    uint32 = 0xEEB9EB65
)

// Next advances the Generation III 32-bit LCRNG by one call.
func Next(seed uint32) uint32 {
	return seed*LCGMultiplier + LCGIncrement
}

// Previous moves the Generation III 32-bit LCRNG back by one call.
func Previous(seed uint32) uint32 {
	return (seed - LCGIncrement) * LCGInverse
}

// Advance jumps ahead by n calls using affine-LCG exponentiation.
func Advance(seed uint32, n uint64) uint32 {
	accMult := uint32(1)
	accPlus := uint32(0)
	curMult := LCGMultiplier
	curPlus := LCGIncrement

	for n > 0 {
		if n&1 != 0 {
			accMult = accMult * curMult
			accPlus = accPlus*curMult + curPlus
		}
		curPlus = (curMult + 1) * curPlus
		curMult = curMult * curMult
		n >>= 1
	}
	return accMult*seed + accPlus
}

func High16(seed uint32) uint16 {
	return uint16(seed >> 16)
}
