package main

import (
	"strings"
	"testing"

	"github.com/hungngocphat01/tokimeki/client"
)

func TestPSRunningGroupOrder(t *testing.T) {
	const group = "a-group-name-longer-than-sixteen"
	jobs := []client.Job{
		{ID: "waiting", EffectiveStatus: "queued"},
		{ID: "other", Name: "z", EffectiveStatus: "running"},
		{ID: "later", Name: group, EffectiveStatus: "running", StartedAtNs: 2, Priority: 10},
		{ID: "earlier", Name: group, EffectiveStatus: "running", StartedAtNs: 1},
		{ID: "coord", Name: group, EffectiveStatus: "running", Kind: "coordinator", StartedAtNs: 3},
	}
	sortPS(jobs)
	var out strings.Builder
	if err := printPS(&out, jobs); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out.String(), "\n")[1:]
	for i, id := range []string{"coord", "earlier", "later", "other", "waiting"} {
		if !strings.HasPrefix(lines[i], id+" ") || (i < 3 && !strings.Contains(lines[i], group)) {
			t.Fatalf("unexpected row: %s", lines[i])
		}
	}
}
