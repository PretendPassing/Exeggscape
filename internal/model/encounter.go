package model

import (
	"context"
	"fmt"
)

// PIDMismatchError identifies an input pair that refers to different encounters.
type PIDMismatchError struct {
	Expected, Provided uint32
}

func (e *PIDMismatchError) Error() string {
	return fmt.Sprintf("encounter generates PID %08X, not %08X", e.Expected, e.Provided)
}

// VerifyEncounter starts at the supplied encounter seed, consumes slot, level
// and nature draws, then checks the first PID accepted by that nature loop.
// Subsequent IV-method differences do not alter this PID acceptance process.
func VerifyEncounter(ctx context.Context, seed, suppliedPID uint32) (Encounter, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Encounter{}, err
	}
	state := Next(seed)
	slot := int(High16(state) % 100)
	state = Next(state)
	level := int(High16(state))
	state = Next(state)
	nature := int(High16(state) % 25)
	for rolls := 1; rolls <= 1_000_000; rolls++ {
		if rolls&255 == 0 {
			if err := ctx.Err(); err != nil {
				return Encounter{}, err
			}
		}
		state = Next(state)
		low := uint32(High16(state))
		state = Next(state)
		candidate := uint32(High16(state))<<16 | low
		if int(candidate%25) != nature {
			continue
		}
		if candidate != suppliedPID {
			return Encounter{}, &PIDMismatchError{Expected: candidate, Provided: suppliedPID}
		}
		return Encounter{
			EncounterSeed: seed, BaseSeed: Previous(seed), PID: candidate,
			NatureIndex: nature, PIDRolls: rolls, GenerationCalls: 5 + 2*rolls,
			SlotRoll: slot, LevelRoll: level,
		}, nil
	}
	return Encounter{}, fmt.Errorf("encounter PID search exceeded its safety limit")
}
