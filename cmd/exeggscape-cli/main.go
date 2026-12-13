// The CLI exposes the same planner used by the Windows application. JSON output
// is useful for repeatable acceptance checks without automating the desktop.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Exeggscape:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, diagnostics io.Writer) error {
	fs := flag.NewFlagSet("exeggscape-cli", flag.ContinueOnError)
	fs.SetOutput(diagnostics)
	seed := fs.String("seed", "", "encounter seed: exactly eight hex digits")
	pid := fs.String("pid", "", "accepted PID: exactly eight hex digits")
	dex := fs.Int("species", 113, "National Pokédex number of Safari species")
	game := fs.String("game", "de", "game language: en,de,ja,es,fr,it")
	mode := fs.String("mode", "bait-rock", "catch mode: ball or bait-rock")
	method := fs.String("method", "sweet-scent", "encounter method: sweet-scent or fishing")
	lead := fs.String("lead", string(model.LeadHigher), "lead level relative to target: higher or same-or-lower")
	minimum := fs.Int("min", 6, "minimum per phase for matches after the first three recommendations")
	end := fs.Int64("end", planner.DefaultSearchEnd, "search bound in raw advances from before the encounter")
	count := fs.Int("results", 5, "maximum number of returned routes")
	format := fs.String("format", "json", "output format: json or text")
	progress := fs.Bool("progress", false, "print search progress to standard error")
	timeout := fs.Duration("timeout", 0, "optional execution deadline, e.g.30s;0 means no deadline")
	version := fs.Bool("version", false, "print version")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *version {
		_, err := fmt.Fprintln(out, "Exeggscape 1.0")
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	if *format != "json" && *format != "text" {
		return fmt.Errorf("format must be json or text")
	}
	if *timeout < 0 {
		return fmt.Errorf("timeout cannot be negative")
	}
	encounter, err := model.ParseHex32(*seed)
	if err != nil {
		return fmt.Errorf("encounter seed: %w", err)
	}
	personality, err := model.ParseHex32(*pid)
	if err != nil {
		return fmt.Errorf("PID: %w", err)
	}
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}
	var report func(planner.Progress)
	if *progress {
		last := time.Time{}
		report = func(p planner.Progress) {
			if time.Since(last) < time.Second && p.Scanned < p.Limit {
				return
			}
			last = time.Now()
			fmt.Fprintf(diagnostics, "Scanned %d / %d raw advances\n", p.Scanned, p.Limit)
		}
	}
	result, err := planner.Search(ctx, planner.Request{
		SpeciesDex: *dex, EncounterSeed: encounter, PID: personality,
		GameLanguage: model.Language(*game), Mode: model.Mode(*mode), Method: model.Method(*method),
		Lead: model.Lead(*lead), Minimum: *minimum, SearchEnd: *end, Results: *count,
	}, report)
	if err != nil {
		return err
	}
	if *format == "json" {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	// Only EonTimer selects a console-specific timer rate. This duration is a
	// fixed approximate wait for comparing routes, not a timer instruction.
	const approximateFPS = 59.7275
	fmt.Fprintf(out, "Exeggscape | %s | %s\n", *game, *mode)
	fmt.Fprintf(out, "Encounter %08X | PID %08X | %s | %d PID rolls\n", encounter, personality, model.NatureName(result.Encounter.NatureIndex, model.English), result.Encounter.PIDRolls)
	fmt.Fprintf(out, "Scanned %d raw advances | search complete: %t\n", result.Scanned, result.Complete)
	fmt.Fprintf(out, "Lead %s | first phase adjustment %+d (included)\n", result.Request.Lead, result.FirstPhaseAdjustment)
	fmt.Fprintln(out, result.Recommendation)
	if len(result.Routes) == 0 {
		fmt.Fprintln(out, "No complete guarded route within this search range.")
		return nil
	}
	for i, r := range result.Routes {
		phases := make([]string, len(r.Phases))
		widths := make([]string, len(r.Windows))
		for j, p := range r.Phases {
			name := "Safari Ball (A)"
			if result.Request.Mode == model.BaitRock {
				name = []string{"Encounter text (A)", "Bait (A)", "Safari Ball (A)"}[j]
			}
			phases[j] = fmt.Sprintf("%s %d", name, p)
		}
		for j, w := range r.Windows {
			widths[j] = fmt.Sprint(w.Width)
		}
		tag := ""
		if r.Recommended {
			tag = " [recommended]"
		}
		fmt.Fprintf(out, "%d%s: phases %s | windows (frames) %s | added time %s\n", i+1, tag, strings.Join(phases, " / "), strings.Join(widths, " / "), clock(float64(r.Total)/approximateFPS))
	}
	return nil
}

func clock(seconds float64) string {
	ms := int64(seconds*1000 + 0.5)
	if ms < 0 {
		ms = 0
	}
	hours, minutes := ms/3600000, ms/60000%60
	secs := fmt.Sprintf("%d.%03d s", ms/1000%60, ms%1000)
	if hours > 0 {
		return fmt.Sprintf("%d h %d min %s", hours, minutes, secs)
	}
	if minutes > 0 {
		return fmt.Sprintf("%d min %s", minutes, secs)
	}
	return secs
}
