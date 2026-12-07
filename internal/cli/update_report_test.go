package cli

import (
	"bytes"
	"testing"
)

func TestUpdateRunSummary(t *testing.T) {
	cases := []struct {
		name     string
		updated  []string
		upToDate int
		dryRun   bool
		failed   bool
		want     string
	}{
		{name: "single check says nothing extra", updated: []string{"demo"}, want: ""},
		{name: "nothing changed", upToDate: 3, want: "\nEverything is up to date.\n"},
		{name: "nothing changed but failures", upToDate: 3, failed: true, want: ""},
		{name: "some changed", updated: []string{"zanka"}, upToDate: 3, want: "\nUpdated 1 skill: zanka. 3 already up to date.\n"},
		{name: "same skill in many places", updated: []string{"gusteau", "zanka", "gusteau"}, upToDate: 2, want: "\nUpdated 2 skills in 3 places: gusteau, zanka. 2 already up to date.\n"},
		{name: "dry run", updated: []string{"a", "b"}, dryRun: true, want: "\nWould update 2 skills: a, b.\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			run := &updateRun{updated: tc.updated, upToDate: tc.upToDate}
			out := &bytes.Buffer{}
			run.printSummary(out, tc.dryRun, tc.failed)
			if out.String() != tc.want {
				t.Fatalf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}
