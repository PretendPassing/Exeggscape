package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRejectsMalformedInputBeforeSearch(t *testing.T) {
	for _, args := range [][]string{
		{"-seed", "not-a-seed", "-pid", "6ECAE9F8"},
		{"-seed", "1BBD67B1", "-pid", "6ECAE9F8", "-format", "xml"},
	} {
		var out, diagnostic bytes.Buffer
		if err := run(context.Background(), args, &out, &diagnostic); err == nil {
			t.Errorf("accepted malformed input %v", args)
		}
	}
}

func TestNoHardwareConfiguration(t *testing.T) {
	var out, diagnostic bytes.Buffer
	err := run(context.Background(), []string{"-hardware", "gba"}, &out, &diagnostic)
	if err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
		t.Fatalf("console selection belongs to EonTimer: %v", err)
	}
}

func TestRecommendationsDoNotNeedAModeFlag(t *testing.T) {
	var out, diagnostic bytes.Buffer
	err := run(context.Background(), []string{"-recommend"}, &out, &diagnostic)
	if err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
		t.Fatalf("recommendations must not require a separate mode: %v", err)
	}
}

func TestVersionDoesNotNeedEncounter(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if err := run(context.Background(), []string{"-version"}, &out, &diagnostic); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "Exeggscape 1.0" {
		t.Fatal(out.String())
	}
}

func TestClockRoundsAcrossMinuteBoundary(t *testing.T) {
	if got := clock(59.9999); got != "1 min 0.000 s" {
		t.Fatalf("got%s", got)
	}
	if got := clock(18389 / 59.6555); got != "5 min 8.253 s" {
		t.Fatalf("got%s", got)
	}
	if got := clock(3907); got != "1 h 5 min 7.000 s" {
		t.Fatalf("got%s", got)
	}
}
