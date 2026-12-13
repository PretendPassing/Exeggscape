package model

import (
	"fmt"
	"strconv"
	"strings"
)

const multiplier uint32 = 0x41C64E6D
const increment uint32 = 0x6073
const inverse uint32 = 0xEEB9EB65

// Next returns the state after one raw LCRNG call. uint32 overflow is intentional.
func Next(state uint32) uint32 { return state*multiplier + increment }

func Previous(state uint32) uint32 { return (state - increment) * inverse }

func High16(state uint32) uint16 { return uint16(state >> 16) }

// Advance composes the affine transformation in O(log calls), preserving the
// entire 32-bit state. A battle frame normally consumes two calls, not one.
func Advance(state uint32, calls uint64) uint32 {
	m, b := uint32(1), uint32(0)
	stepM, stepB := multiplier, increment
	for calls != 0 {
		if calls&1 != 0 {
			m, b = m*stepM, b*stepM+stepB
		}
		stepM, stepB = stepM*stepM, stepB*(stepM+1)
		calls >>= 1
	}
	return state*m + b
}

func ParseHex32(input string) (uint32, error) {
	input = strings.TrimSpace(input)
	if strings.HasPrefix(input, "0x") || strings.HasPrefix(input, "0X") {
		input = input[2:]
	}
	if len(input) != 8 {
		return 0, fmt.Errorf("expected exactly eight hexadecimal digits")
	}
	for _, digit := range input {
		if !((digit >= '0' && digit <= '9') || (digit >= 'A' && digit <= 'F') || (digit >= 'a' && digit <= 'f')) {
			return 0, fmt.Errorf("invalid hexadecimal value")
		}
	}
	v, err := strconv.ParseUint(input, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid hexadecimal value")
	}
	return uint32(v), nil
}

func Hex(state uint32) string { return fmt.Sprintf("%08X", state) }
