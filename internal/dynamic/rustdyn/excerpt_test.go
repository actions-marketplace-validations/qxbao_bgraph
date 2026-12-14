package rustdyn

import "testing"

func TestFromFirstError(t *testing.T) {
	for in, want := range map[string]string{
		"   Compiling a\n   Compiling b\nerror[E0463]: can't find crate\nnote": "error[E0463]: can't find crate\nnote",
		"error: linking failed":                 "error: linking failed",
		"   Compiling thiserror v2\nwarning: x": "   Compiling thiserror v2\nwarning: x",
		"":                                      "",
	} {
		if got := fromFirstError(in); got != want {
			t.Errorf("fromFirstError(%q) = %q, want %q", in, got, want)
		}
	}
}
