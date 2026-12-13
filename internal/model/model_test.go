package model

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestMeasuredLCGTransitions(t *testing.T) {
	cases := []struct {
		before, after uint32
		calls         uint64
	}{
		{0, 0x00006073, 1},
		{0x5707C576, 0x1BBD67B1, 1},
		{0x777C712E, 0x42BA9348, 2},
		{0xB3A80788, 0x4CAB3136, 6},
		{0x7DFA495B, 0x83B4E9EC, 3},
		{0xBEAE7174, 0xB0FA5E0D, 7},
		{0xFB1B99D2, 0x4C0677DE, 76},
	}
	for _, c := range cases {
		if got := Advance(c.before, c.calls); got != c.after {
			t.Errorf("%08X +%d = %08X; want %08X", c.before, c.calls, got, c.after)
		}
	}
	for _, s := range []uint32{0, 1, 0xFFFFFFFF, 0x1BBD67B1} {
		if Previous(Next(s)) != s {
			t.Errorf("inverse failed for %08X", s)
		}
		if Advance(s, 1<<32) != s {
			t.Errorf("full period failed for %08X", s)
		}
	}
}

func TestVerifiedGenerationFixtures(t *testing.T) {
	fixtures := []struct {
		seed, pid, base uint32
		rolls           int
	}{
		{0x1BBD67B1, 0x6ECAE9F8, 0x5707C576, 4},
		{0xA58A0FBF, 0x6937DA48, 0x0928ECFC, 15},
		{0xDD1570D4, 0xF8DB4BA7, 0x93718145, 14},
		{0x6EC286EC, 0xD9DC6AA1, 0x375B40BD, 41},
	}
	for _, f := range fixtures {
		e, err := VerifyEncounter(context.Background(), f.seed, f.pid)
		if err != nil {
			t.Fatal(err)
		}
		if e.BaseSeed != f.base || e.PIDRolls != f.rolls || e.GenerationCalls != 5+2*f.rolls {
			t.Errorf("wrong generation for %08X: %+v", f.seed, e)
		}
	}
	if _, err := VerifyEncounter(context.Background(), 0x1BBD67B1, 0x6ECAE9F9); err == nil {
		t.Error("accepted a PID other than the first nature-matching PID")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := VerifyEncounter(ctx, 0x1BBD67B1, 0x6ECAE9F8); !errors.Is(err, context.Canceled) {
		t.Errorf("cancellation lost: %v", err)
	}
}

func TestSpeciesSpecificCatchAndFleeMath(t *testing.T) {
	de, _ := ProfileFor(German)
	jp, _ := ProfileFor(Japanese)
	chansey, _ := FindSpecies(113)
	c := MathFor(chansey, de)
	want := CatchMath{BaseFactor: 2, BaitFactor: 3, FinalFactor: 6, BaseThreshold: 30840, BaitThreshold: 34952, FinalThreshold: 41942, TextFlee: 45, BaitFlee: 10}
	if c != want {
		t.Errorf("Chansey math: %+v; want %+v", c, want)
	}
	if got := MathFor(chansey, jp); got.BaitFlee != 45 || got.FinalThreshold != 41942 {
		t.Errorf("Japanese modifiers: %+v", got)
	}
	nidorino, _ := FindSpecies(33)
	n := MathFor(nidorino, de)
	if n.BaseThreshold != 45589 || n.TextFlee != 25 || n.BaitFlee != 5 {
		t.Errorf("Nidorino must retain its own thresholds, including five-percent bait flee: %+v", n)
	}
	magikarp, _ := FindSpecies(129)
	m := MathFor(magikarp, de)
	if m.BaseFactor != 20 || m.FinalFactor != 20 || m.TextFlee != 10 || m.BaitFlee != 5 {
		t.Errorf("factor clamps wrong: %+v", m)
	}
	for _, p := range Profiles() {
		if MathFor(chansey, p).FinalThreshold != 41942 {
			t.Error("language changed catch math")
		}
	}
}

func TestMeasuredProfiles(t *testing.T) {
	want := map[Language][3]int64{
		German: {76, 767, 77}, English: {76, 763, 69}, Japanese: {74, 721, 63},
		Spanish: {76, 771, 69}, French: {76, 753, 75}, Italian: {76, 743, 69},
	}
	for language, lags := range want {
		p, err := ProfileFor(language)
		if err != nil {
			t.Fatal(err)
		}
		if [3]int64{p.TextLag, p.BaitLag, p.BallLag} != lags {
			t.Errorf("wrong profile %+v", p)
		}
		if p.JapaneseFlee != (language == Japanese) {
			t.Errorf("wrong flee rule for %s", language)
		}
	}
	if _, err := ProfileFor("xx"); err == nil {
		t.Error("unknown game language accepted")
	}
	if got := Languages(); !reflect.DeepEqual(got, []Language{English, German, Japanese, Spanish, French, Italian}) {
		t.Errorf("unstable language order: %v", got)
	}
}

func TestLocalizedDataAndEncounterAvailability(t *testing.T) {
	list := SpeciesList()
	if len(list) != 24 {
		t.Fatalf("wrong safari species count: %d", len(list))
	}
	for _, s := range list {
		for _, language := range Languages() {
			if s.Name(language) == "" {
				t.Errorf("missing %s name for %d", language, s.Dex)
			}
		}
		if !s.Supports(s.DefaultMethod()) {
			t.Errorf("unsupported default for %d", s.Dex)
		}
	}
	for _, dex := range []int{54, 79} {
		s, _ := FindSpecies(dex)
		if !s.Supports(Fishing) || !s.Supports(SweetScent) {
			t.Errorf("missing method choice for %d", dex)
		}
	}
	dragonair, _ := FindSpecies(148)
	if dragonair.Supports(SweetScent) || !dragonair.Supports(Fishing) {
		t.Error("Dragonair encounter availability")
	}
	list[0].Names[English] = "changed"
	s, _ := FindSpecies(29)
	if s.Name(English) != "Nidoran♀" {
		t.Error("callers can mutate global data")
	}
	if NatureName(3, Italian) != "Decisa" || NatureName(23, Spanish) != "Cauta" || NatureName(23, English) != "Careful" {
		t.Error("validated nature translations changed")
	}
}

func TestHexInput(t *testing.T) {
	for _, input := range []string{"1BBD67B1", "  0x1bbd67b1  "} {
		v, err := ParseHex32(input)
		if err != nil || v != 0x1BBD67B1 {
			t.Errorf("parse %q: %08X %v", input, v, err)
		}
	}
	for _, input := range []string{"123", "GGGGGGGG", "FFFFFFFFF", "-0000001", "+0000001"} {
		if _, err := ParseHex32(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
