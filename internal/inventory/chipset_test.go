package inventory

import "testing"

func TestInferChipset(t *testing.T) {
	pnp := func(names ...string) []map[string]any {
		var out []map[string]any
		for _, n := range names {
			out = append(out, map[string]any{"Name": n})
		}
		return out
	}
	cases := []struct {
		board string
		pnp   []map[string]any
		want  string
	}{
		{"MAG B550 TOMAHAWK (MS-7C91)", pnp("AMD SMBus"), "B550"},
		{"PRIME B450M-A", nil, "B450"},
		{"0FIXTR", pnp("Intel(R) Q370 Chipset LPC/eSPI Controller - A306"), "Q370"},
		{"0FIXTR", pnp("AMD SMBus", "PCI standard host CPU bridge"), ""}, // SMBus genérico no basta
		{"LNVNB161216", nil, ""},
	}
	for _, c := range cases {
		got := inferChipset(c.board, c.pnp)
		if got.V != c.want {
			t.Errorf("%q: %q, want %q", c.board, got.V, c.want)
		}
		if c.want == "" && got.Known() {
			t.Errorf("%q: debería quedar desconocido", c.board)
		}
	}
}
