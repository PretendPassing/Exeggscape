package ui

import "testing"

func TestHeaderControlsNeverOverlap(t *testing.T) {
	for _, width := range []int32{980, 1165, 1600, 2400} {
		for _, scale := range []float64{1.0, 1.25, 1.5, 2.0} {
			h := computeHeaderControls(width, scale)
			if h.BaitRight >= h.LanguageLabelLeft {
				t.Fatalf("bait overlaps language label at width=%d scale=%.2f: %+v", width, scale, h)
			}
			if h.LanguageLabelRight >= h.LanguageComboLeft {
				t.Fatalf("language label overlaps combo at width=%d scale=%.2f: %+v", width, scale, h)
			}
			if h.LanguageDropdownBottom-h.ControlTop <= h.ControlBottom-h.ControlTop {
				t.Fatalf("language combo has no dropdown height: %+v", h)
			}
		}
	}
}
