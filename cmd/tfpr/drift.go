package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/aloutfi/actions/ci"
	"github.com/aloutfi/actions/core"
)

// runMode is TFPR_MODE: "pr" (the default) or "drift".
func runMode() (string, error) {
	switch m := envOr("TFPR_MODE", "pr"); m {
	case "pr", "drift":
		return m, nil
	default:
		return "", fmt.Errorf("TFPR_MODE must be pr or drift, got '%s'", m)
	}
}

// drift reports a scheduled drift check for one stack: the full filtered
// plan goes to the run summary and no PR is touched. It sets drift_check
// (complete or incomplete) and has_changes. If the plan would change
// anything, it warns with the stack's name and, on Azure Pipelines, tags the
// run "drift". With TFPR_FAIL_ON_DRIFT, drift ends the step
// SucceededWithIssues where the CI has that, and fails it elsewhere.
//
// A changed output is drift. An output whose value is the same and whose
// type changed (an object became a map) is not: when that is all the plan
// changes, it warns, naming the outputs, without tag or failure.
//
// A plan that failed or didn't run is no evidence either way: the check is
// incomplete, which is not drift (no tag, has_changes empty).
func (a *app) drift() error {
	r, texts, err := a.readPlanDir()
	if err != nil {
		return a.driftIncomplete(err.Error())
	}
	links := core.Links{Job: a.ci.JobURL(), PlanText: os.Getenv("TFPR_PLAN_TXT_URL")}
	if _, err := a.writeSummary(r, texts, links); err != nil {
		return fmt.Errorf("%w; nothing was published", err)
	}
	if s := r.Summary.Status; s == core.StatusError || s == core.StatusNotRun {
		var reasons []string
		for _, u := range r.Units {
			if u.Status == core.StatusError || u.Status == core.StatusNotRun {
				reasons = append(reasons, cmp.Or(u.Error, u.Path+": "+u.Status))
			}
		}
		return a.driftIncomplete("the plan did not complete: " + strings.Join(reasons, "; "))
	}
	typesOnly := r.Summary.Status == core.StatusOutputsOnly && onlyTypesChange(r)
	drifted := r.Summary.Status != core.StatusNoOp && !typesOnly
	if err := a.outputs(
		core.Field{Name: "drift_check", Value: "complete"},
		core.Field{Name: "has_changes", Value: strconv.FormatBool(drifted)},
	); err != nil {
		return err
	}
	summary := core.StatsOf(r.Summary.Counts).Summary() + outputChanges(r)
	switch {
	case typesOnly:
		a.ci.Log(ci.Warning, fmt.Sprintf("No drift in '%s' (%s), but output types change with the same values: %s.", a.stack, a.workspace, summary))
		return nil
	case !drifted:
		fmt.Fprintf(a.stdout, "No drift in '%s' (%s).\n", a.stack, a.workspace)
		return nil
	}
	msg := fmt.Sprintf("Drift detected in '%s' (%s): %s.", a.stack, a.workspace, summary)
	a.ci.Log(ci.Warning, msg)
	if t, ok := a.ci.(ci.Tagger); ok {
		if err := t.AddBuildTag("drift"); err != nil {
			a.ci.Log(ci.Warning, "Could not tag the run: "+err.Error())
		}
	}
	if os.Getenv("TFPR_FAIL_ON_DRIFT") != "true" {
		return nil
	}
	if p, ok := a.ci.(ci.PartialSucceeder); ok {
		return p.CompleteWithIssues(msg)
	}
	return errors.New("failing on drift (TFPR_FAIL_ON_DRIFT=true): " + msg)
}

// onlyTypesChange reports whether every output r changes keeps its value.
func onlyTypesChange(r core.PlanResult) bool {
	for _, u := range r.Units {
		for _, o := range u.Outputs {
			if !o.TypeOnly {
				return false
			}
		}
	}
	return true
}

// maxDriftOutputs is how many changed outputs a drift message names.
const maxDriftOutputs = 5

// outputChanges is ", N output changes (name: action, ...)" for the root
// outputs r changes, or "" when it changes none.
func outputChanges(r core.PlanResult) string {
	n := r.Summary.Counts.Output
	if n == 0 {
		return ""
	}
	var named []string
	for _, u := range r.Units {
		for _, o := range u.Outputs {
			if len(named) == maxDriftOutputs {
				break
			}
			s := o.Name + ": " + o.Action
			if o.TypeOnly {
				s += ", type only"
			}
			named = append(named, s)
		}
	}
	if more := n - len(named); more > 0 {
		named = append(named, fmt.Sprintf("and %d more", more))
	}
	noun := "output changes"
	if n == 1 {
		noun = "output change"
	}
	return fmt.Sprintf(", %d %s (%s)", n, noun, strings.Join(named, "; "))
}

// driftIncomplete reports a drift check that couldn't tell: a warning, or
// with TFPR_FAIL_ON_DRIFT a failure, giving the reason.
func (a *app) driftIncomplete(reason string) error {
	if err := a.outputs(
		core.Field{Name: "drift_check", Value: "incomplete"},
		core.Field{Name: "has_changes", Value: ""},
	); err != nil {
		return err
	}
	msg := fmt.Sprintf("Drift check incomplete for '%s' (%s): %s", a.stack, a.workspace, reason)
	if os.Getenv("TFPR_FAIL_ON_DRIFT") == "true" {
		return errors.New(msg)
	}
	a.ci.Log(ci.Warning, msg)
	return nil
}
