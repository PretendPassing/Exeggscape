package core

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var natureEnglish = []string{
	"Hardy", "Lonely", "Brave", "Adamant", "Naughty",
	"Bold", "Docile", "Relaxed", "Impish", "Lax",
	"Timid", "Hasty", "Serious", "Jolly", "Naive",
	"Modest", "Mild", "Quiet", "Bashful", "Rash",
	"Calm", "Gentle", "Sassy", "Careful", "Quirky",
}

var natureGerman = []string{
	"Robust", "Solo", "Mutig", "Hart", "Frech",
	"Kühn", "Sanft", "Locker", "Pfiffig", "Lasch",
	"Scheu", "Hastig", "Ernst", "Froh", "Naiv",
	"Mäßig", "Mild", "Ruhig", "Zaghaft", "Hitzig",
	"Still", "Zart", "Forsch", "Sacht", "Kauzig",
}

type EncounterInfo struct {
	EncounterSeed   uint32
	PreviousSeed    uint32
	PID             uint32
	NatureIndex     int
	PIDRolls        int
	GenerationCalls int
	SlotRoll        int
	LevelRoll       int
}

func (e EncounterInfo) Nature(german bool) string {
	if e.NatureIndex < 0 || e.NatureIndex >= len(natureEnglish) {
		return "?"
	}
	if german {
		return natureGerman[e.NatureIndex]
	}
	return natureEnglish[e.NatureIndex]
}

func ParseHex32(text string) (uint32, error) {
	t := strings.TrimSpace(text)
	t = strings.TrimPrefix(strings.TrimPrefix(t, "0x"), "0X")
	if len(t) != 8 {
		return 0, fmt.Errorf("expected exactly 8 hexadecimal digits")
	}
	v, err := strconv.ParseUint(t, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid hexadecimal value")
	}
	return uint32(v), nil
}

func VerifyEncounter(encounterSeed, suppliedPID uint32) (EncounterInfo, error) {
	state := encounterSeed
	state = Next(state)
	slot := int(High16(state) % 100)
	state = Next(state)
	level := int(High16(state))
	state = Next(state)
	nature := int(High16(state) % 25)

	const maxPIDRolls = 1_000_000
	for roll := 1; roll <= maxPIDRolls; roll++ {
		state = Next(state)
		lo := uint32(High16(state))
		state = Next(state)
		hi := uint32(High16(state))
		pid := (hi << 16) | lo
		if int(pid%25) == nature {
			if pid != suppliedPID {
				return EncounterInfo{}, fmt.Errorf("seed generates accepted PID %08X, not %08X", pid, suppliedPID)
			}
			return EncounterInfo{
				EncounterSeed:   encounterSeed,
				PreviousSeed:    Previous(encounterSeed),
				PID:             suppliedPID,
				NatureIndex:     nature,
				PIDRolls:        roll,
				GenerationCalls: 5 + 2*roll,
				SlotRoll:        slot,
				LevelRoll:       level,
			}, nil
		}
	}
	return EncounterInfo{}, errors.New("PID roll safety limit reached")
}
