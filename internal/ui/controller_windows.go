//go:build windows

package ui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

func (a *app) captureTarget(dex int) {
	lead := a.settings.Lead
	a.settings.setTarget(dex, textOf(a.controls[idSeed]), textOf(a.controls[idPID]))
	if a.settings.Lead != lead {
		a.syncLeadButtons()
	}
}

func (a *app) captureSettings() {
	a.captureTarget(a.settings.SpeciesDex)
	if v, err := strconv.Atoi(strings.TrimSpace(textOf(a.controls[idCount]))); err == nil {
		a.settings.Results = v
	}
	if v, err := strconv.Atoi(strings.TrimSpace(textOf(a.controls[idMinimum]))); err == nil {
		a.settings.Minimum = v
	}
}

func (a *app) cancelSearch() {
	a.token++
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.searching = false
	setLabel(a.controls[idSearch], a.t("find"))
}

func (a *app) invalidate() {
	a.cancelSearch()
	hadRows := a.result != nil
	a.result = nil
	a.selected = -1
	if hadRows {
		a.renderRoutes()
	} else {
		a.renderSelection()
	}
	a.setStatus(a.t("ready") + " · " + a.t("input_hint"))
}

func (a *app) command(id, code int) {
	switch id {
	case idSearch:
		if code != 0 { // BN_CLICKED, including keyboard activation
			return
		}
		if a.searching {
			a.cancelSearch()
			a.setStatus(a.t("search_cancelled"))
		} else {
			a.startSearch()
		}
	case idInfoTitle:
		if code != 0 {
			return
		}
		a.toggleInfo(send(a.controls[idInfoTitle], 0x00f0, 0, 0) == 0) // BM_GETCHECK
	case idHelp:
		if code != 0 {
			return
		}
		text := quickGuide(a.settings)
		pMessageBox.Call(a.window, uintptr(unsafe.Pointer(utf(text))), uintptr(unsafe.Pointer(utf(a.t("help")))), 0x40)
	case idPreviousPage, idNextPage:
		if code != 0 || a.result == nil || a.pageCapacity <= 0 {
			return
		}
		next := a.pageStart + a.pageCapacity
		if id == idPreviousPage {
			next = a.pageStart - a.pageCapacity
		}
		if next >= 0 && next < len(a.result.Routes) {
			a.selected = next
			a.renderRoutes()
			pSetFocus.Call(a.controls[idResults])
			a.setHint(controlHint(idResults, a.settings))
		}
	case idCopy1, idCopy2, idCopy3:
		if code != 0 || a.result == nil || a.selected < 0 || a.selected >= len(a.result.Routes) {
			return
		}
		route := a.result.Routes[a.selected]
		value, ok := phaseClipboard(route, id-idCopy1)
		if !ok {
			return
		}
		if err := clipboard(a.window, value); err != nil {
			a.setStatus(a.t("copy_failed"))
		} else {
			a.setStatus(a.t("copied") + " · " + a.t("units_advances"))
		}
	case idLead, idLeadLower:
		if code != 0 {
			return
		}
		lead := model.LeadHigher
		if id == idLeadLower {
			lead = model.LeadSameOrLower
		}
		if a.settings.Lead != lead {
			a.settings.Lead = lead
			a.syncLeadButtons()
			a.invalidate()
		}
		a.setHint("info_lead")
	case idApp, idGame, idSpecies, idMode, idMethod:
		if code == 8 {
			a.redrawAll()
			return
		} // CBN_CLOSEUP: clear any exposed popup pixels.
		if code != 1 {
			return
		}
		index := comboSelection(a.controls[id])
		if index < 0 {
			return
		}
		switch id {
		case idApp:
			if index >= len(model.Languages()) {
				return
			}
			a.captureSettings()
			a.settings.AppLanguage = model.Languages()[index]
			a.loadControls()
			a.renderRoutes()
			a.setHint(controlHint(id, a.settings))
			if a.result != nil {
				a.showResultStatus()
			} else if a.searching {
				a.setStatus(a.t("searching"))
			} else {
				a.setStatus(a.t("ready") + " · " + a.t("input_hint"))
			}
			return
		case idGame:
			if index >= len(model.Languages()) {
				return
			}
			a.settings.GameLanguage = model.Languages()[index]
		case idSpecies:
			if index >= len(a.species) {
				return
			}
			a.captureTarget(a.species[index].Dex)
			a.suppress = true
			a.populateMethods()
			a.suppress = false
		case idMode:
			a.settings.Mode = model.BallOnly
			if index == 1 {
				a.settings.Mode = model.BaitRock
			}
		case idMethod:
			if index >= len(a.methods) {
				return
			}
			a.settings.Method = a.methods[index]
		}
		a.invalidate()
		a.setHint(controlHint(id, a.settings))
		if id == idMode {
			a.resize()
		}
	case idSeed, idPID, idMinimum, idCount:
		if code == 0x0300 {
			if id == idSeed || id == idPID {
				a.captureTarget(a.settings.SpeciesDex)
			}
			a.invalidate()
		} // EN_CHANGE, mathematical inputs invalidate copied/results state.
	}
}

func (a *app) request() (planner.Request, error) {
	a.captureSettings()
	seed, err := model.ParseHex32(a.settings.Seed)
	if err != nil {
		pSetFocus.Call(a.controls[idSeed])
		return planner.Request{}, fmt.Errorf("%s: %s", a.t("encounter_seed"), a.t("input_hint"))
	}
	pid, err := model.ParseHex32(a.settings.PID)
	if err != nil {
		pSetFocus.Call(a.controls[idPID])
		return planner.Request{}, fmt.Errorf("%s: %s", a.t("pid"), a.t("input_hint"))
	}
	count, err := strconv.Atoi(strings.TrimSpace(textOf(a.controls[idCount])))
	if err != nil || count < 1 || count > 100 {
		a.focusSetting(idCount)
		return planner.Request{}, fmt.Errorf("%s: 1–100", a.t("result_limit"))
	}
	minimum, err := strconv.Atoi(strings.TrimSpace(textOf(a.controls[idMinimum])))
	if err != nil || minimum < planner.AbsoluteMinimum || minimum > 1000 {
		a.focusSetting(idMinimum)
		return planner.Request{}, fmt.Errorf("%s: 6–1000", a.t("minimum"))
	}
	req, err := a.settings.requestForTarget(seed, pid, minimum, count)
	if err != nil {
		a.setHint("info_lead")
		pSetFocus.Call(a.controls[idLead])
	}
	return req, err
}

func (a *app) startSearch() {
	req, err := a.request()
	if err != nil {
		a.setStatus(a.t("invalid_input") + " " + err.Error())
		return
	}
	// Edits already discard invalid results. Keep the valid page and
	// selection on screen during a repeat search.
	if a.searching {
		return
	}
	a.token++
	token := a.token
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.searching = true
	setText(a.controls[idSearch], a.t("cancel"))
	a.setStatus(a.t("searching"))
	go func() {
		var result planner.Result
		var err error
		defer func() {
			if v := recover(); v != nil {
				err = fmt.Errorf("search: %v", v)
			}
			a.mu.Lock()
			a.completed[token] = completion{result, err}
			a.mu.Unlock()
			pPostMessage.Call(a.window, wmResult, uintptr(token), 0)
		}()
		lastUpdate := time.Now()
		result, err = planner.Search(ctx, req, func(p planner.Progress) {
			if time.Since(lastUpdate) < 65*time.Millisecond {
				return
			}
			lastUpdate = time.Now()
			a.mu.Lock()
			_, pending := a.progress[token]
			a.progress[token] = p
			a.mu.Unlock()
			if !pending {
				pPostMessage.Call(a.window, wmProgress, uintptr(token), 0)
			}
		})
	}()
}

func (a *app) acceptProgress(token uint64) {
	a.mu.Lock()
	p, ok := a.progress[token]
	delete(a.progress, token)
	a.mu.Unlock()
	if !ok || token != a.token || !a.searching {
		return
	}
	percent := float64(0)
	if p.Limit > 0 {
		percent = float64(p.Scanned) * 100 / float64(p.Limit)
	}
	a.setStatus(fmt.Sprintf("%s: %.1f%%", a.t("progress"), percent))
}

func (a *app) acceptResult(token uint64) {
	a.mu.Lock()
	c, ok := a.completed[token]
	delete(a.completed, token)
	delete(a.progress, token)
	a.mu.Unlock()
	if !ok || token != a.token {
		return
	}
	a.searching = false
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	setText(a.controls[idSearch], a.t("find"))
	if c.err != nil {
		if errors.Is(c.err, context.Canceled) {
			a.setStatus(a.t("search_cancelled"))
		} else {
			a.setStatus(searchFailureMessage(a.settings.AppLanguage, c.err))
		}
		return
	}
	a.result = &c.result
	if len(c.result.Routes) == 0 {
		a.selected = -1
	} else if a.selected < 0 || a.selected >= len(c.result.Routes) {
		a.selected = 0
	}
	a.renderRoutes()
	a.showResultStatus()
}

func (a *app) showResultStatus() {
	if a.result == nil {
		return
	}
	if len(a.result.Routes) == 0 {
		a.setStatus(a.t("no_routes"))
		return
	}
	enc := a.result.Encounter
	status := fmt.Sprintf("%s · %s: %s · %s: %d", a.t("verified"), a.t("nature"), model.NatureName(enc.NatureIndex, a.settings.AppLanguage), a.t("results"), len(a.result.Routes))
	state := "search_complete"
	if !a.result.Complete {
		state = "search_partial"
	}
	status += " · " + a.t(state)
	a.setStatus(status)
}

func (a *app) syncLeadButtons() {
	var higher, lower uintptr
	switch a.settings.Lead {
	case model.LeadHigher:
		higher = 1
	case model.LeadSameOrLower:
		lower = 1
	}
	send(a.controls[idLead], 0x00f1, higher, 0) // BM_SETCHECK
	send(a.controls[idLeadLower], 0x00f1, lower, 0)
}

func (a *app) focusSetting(id int) {
	pSetFocus.Call(a.controls[id])
	a.focusHint()
}
