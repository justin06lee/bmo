package cli

import (
	"fmt"
	"io"
	"strings"
)

// updateRun carries one `bmo update` invocation's state across every scope,
// harness, and project it visits: the shared source downloads, and a tally of
// what changed so the run can end by saying plainly whether anything did.
type updateRun struct {
	// cache lets skills tracked from the same source share one download.
	cache map[string]sourceResolution
	// updated lists every copy that changed (or would, on a dry run), in
	// order; a skill updated in several places appears once per place.
	updated []string
	// upToDate counts the copies that already matched their source.
	upToDate int
}

func newUpdateRun() *updateRun {
	return &updateRun{cache: map[string]sourceResolution{}}
}

// cleanup removes every temporary download the run resolved.
func (r *updateRun) cleanup() {
	for _, res := range r.cache {
		cleanupResolved(res.resolved)
	}
}

// reportUpToDate prints an unchanged skill, dimmed on a terminal so the lines
// that did change stand out from a long sweep.
func (r *updateRun) reportUpToDate(w io.Writer, name string) {
	r.upToDate++
	dim, reset := "", ""
	if useColor(w) {
		dim, reset = "\x1b[2m", "\x1b[0m"
	}
	fmt.Fprintf(w, "%s%s is up to date%s\n", dim, name, reset)
}

// reportUpdated prints a skill whose installed copy changed, highlighted on a
// terminal.
func (r *updateRun) reportUpdated(w io.Writer, name string, dryRun bool) {
	r.updated = append(r.updated, name)
	on, reset := "", ""
	if useColor(w) {
		on, reset = "\x1b[1;32m", "\x1b[0m"
	}
	if dryRun {
		fmt.Fprintf(w, "%s%s would be updated%s (dry run)\n", on, name, reset)
		return
	}
	fmt.Fprintf(w, "%s%s has been updated%s\n", on, name, reset)
}

// printSummary closes a run that checked more than one copy with a single
// line saying what changed, so an update is never lost among the
// "is up to date" lines. A lone check already said everything on its line.
func (r *updateRun) printSummary(w io.Writer, dryRun, failed bool) {
	checked := len(r.updated) + r.upToDate
	if checked < 2 {
		return
	}
	names := uniqueInOrder(r.updated)
	if len(names) == 0 {
		if !failed {
			fmt.Fprintln(w, "\nEverything is up to date.")
		}
		return
	}
	fmt.Fprintln(w)
	verb := "Updated"
	if dryRun {
		verb = "Would update"
	}
	line := fmt.Sprintf("%s %d %s", verb, len(names), plural(len(names), "skill", "skills"))
	if len(r.updated) > len(names) {
		line += fmt.Sprintf(" in %d places", len(r.updated))
	}
	line += ": " + strings.Join(names, ", ") + "."
	if r.upToDate > 0 {
		line += fmt.Sprintf(" %d already up to date.", r.upToDate)
	}
	on, reset := "", ""
	if useColor(w) {
		on, reset = "\x1b[1m", "\x1b[0m"
	}
	fmt.Fprintf(w, "%s%s%s\n", on, line, reset)
}

func uniqueInOrder(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}
