package ui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"exeggscape/internal/i18n"
	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

// Settings stores presentation choices independently from the game profile.
type Settings struct {
	AppLanguage  model.Language `json:"app_language"`
	GameLanguage model.Language `json:"game_language"`
	SpeciesDex   int            `json:"species_dex"`
	Mode         model.Mode     `json:"mode"`
	Method       model.Method   `json:"method"`
	Lead         model.Lead     `json:"selected_lead,omitempty"`
	Minimum      int            `json:"minimum"`
	Results      int            `json:"results"`
	Seed         string         `json:"seed"`
	PID          string         `json:"pid"`
}

func defaults() Settings {
	return Settings{AppLanguage: model.English, GameLanguage: model.German, SpeciesDex: 113,
		Mode: model.BaitRock, Method: model.SweetScent, Minimum: planner.AbsoluteMinimum,
		Results: 5}
}

func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Exeggscape", "settings.json")
}

func readSettings(path string) Settings {
	s := defaults()
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &s) != nil {
		return defaults()
	}
	// Earlier previews stored a recommendation toggle. When enabled, its
	// effective search floor was6 even if a remembered manual value was higher.
	// Retain that effective floor once, then omit the obsolete flag on save.
	var legacy struct {
		Recommend *bool      `json:"recommend"`
		Lead      model.Lead `json:"lead"`
	}
	if json.Unmarshal(b, &legacy) == nil {
		if legacy.Recommend != nil && *legacy.Recommend {
			s.Minimum = planner.AbsoluteMinimum
		}
		// Only the lower preset could not have come from the old automatic default.
		if s.Lead == "" && legacy.Lead == model.LeadSameOrLower {
			s.Lead = legacy.Lead
		}
	}
	validLanguage := func(l model.Language) bool {
		for _, candidate := range model.Languages() {
			if l == candidate {
				return true
			}
		}
		return false
	}
	if !validLanguage(s.AppLanguage) {
		s.AppLanguage = model.English
	}
	if !validLanguage(s.GameLanguage) {
		s.GameLanguage = model.German
	}
	if _, ok := model.FindSpecies(s.SpeciesDex); !ok {
		s.SpeciesDex = 113
	}
	if s.Mode != model.BallOnly && s.Mode != model.BaitRock {
		s.Mode = model.BaitRock
	}
	sp, _ := model.FindSpecies(s.SpeciesDex)
	if !sp.Supports(s.Method) {
		s.Method = sp.DefaultMethod()
	}
	if s.Lead != model.LeadHigher && s.Lead != model.LeadSameOrLower {
		s.Lead = ""
	}
	if s.Minimum < planner.AbsoluteMinimum || s.Minimum > 1000 {
		s.Minimum = planner.AbsoluteMinimum
	}
	if s.Results < 1 || s.Results > 100 {
		s.Results = 5
	}
	return s
}

// The GUI always searches the same50-million-raw-call horizon. Legacy saved
// search limits are ignored; the developer CLI remains independently scoped.
func (s Settings) requestForTarget(seed, pid uint32, minimum, count int) (planner.Request, error) {
	if s.Lead != model.LeadHigher && s.Lead != model.LeadSameOrLower {
		return planner.Request{}, errors.New(i18n.Text(s.AppLanguage, "lead_required"))
	}
	return planner.Request{SpeciesDex: s.SpeciesDex, EncounterSeed: seed, PID: pid, GameLanguage: s.GameLanguage,
		Mode: s.Mode, Method: s.Method, Lead: s.Lead, Minimum: minimum, SearchEnd: planner.DefaultSearchEnd, Results: count}, nil
}

// A choice made while entering a new target is already a deliberate choice.
// Once that target is complete, another encounter needs its own comparison.
func (s *Settings) setTarget(dex int, seed, pid string) {
	seed, pid = strings.TrimSpace(seed), strings.TrimSpace(pid)
	if dex == s.SpeciesDex && seed == s.Seed && pid == s.PID {
		return
	}
	oldDex := s.SpeciesDex
	oldSeed, seedErr := model.ParseHex32(s.Seed)
	oldPID, pidErr := model.ParseHex32(s.PID)
	s.SpeciesDex, s.Seed, s.PID = dex, seed, pid
	if s.Lead == "" || seedErr != nil || pidErr != nil {
		return
	}
	nextSeed, seedErr := model.ParseHex32(seed)
	nextPID, pidErr := model.ParseHex32(pid)
	if dex != oldDex || seedErr != nil || pidErr != nil || oldSeed != nextSeed || oldPID != nextPID {
		s.Lead = ""
	}
}

func writeSettings(path string, s Settings) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "settings-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
