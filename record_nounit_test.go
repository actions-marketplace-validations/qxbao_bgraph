package bgraph

import (
	"strings"
	"testing"
)

func TestNoUnitErrorKeepsTheReasons(t *testing.T) {
	if got := noUnitError(RecordSummary{}).Error(); got != "no test unit to record" {
		t.Fatalf("empty summary: %q", got)
	}
	got := noUnitError(RecordSummary{
		Warnings: []string{"a::lib: cargo test --no-run: error[E0463]", "b::lib: x", "c::lib: y"},
		Skipped:  []string{"d::lib: z"},
	}).Error()
	for _, want := range []string{"no test unit to record:", "error[E0463]", "c::lib: y", "(and 1 more)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}
