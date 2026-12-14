package main

import (
	"encoding/json"
	"testing"

	// Blocked on purpose: a custom rule in the demo org's Socket policy blocks this module,
	// so `go mod download` gets a 403 from the firewall and the build stops before compiling.
	"github.com/google/go-cmp/cmp"
)

func TestStatsWithCmp(t *testing.T) {
	var got map[string]any
	if err := json.Unmarshal(get(t, "/stats?n=3,1,2").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"count": 3.0, "sum": 6.0, "mean": 2.0, "sorted": []any{1.0, 2.0, 3.0}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("/stats mismatch (-want +got):\n%s", diff)
	}
}
