package rules

import (
	"testing"

	"quelefalta/internal/model"
)

func TestIntelCoreGen(t *testing.T) {
	cases := map[string]int{
		"intel(r) core(tm) i5-10500 cpu @ 3.10ghz":       10,
		"intel(r) core(tm) i5-9500 cpu @ 3.00ghz":        9,
		"intel(r) core(tm) i5-8250u cpu @ 1.60ghz":       8,
		"intel(r) core(tm) i5-4590 cpu @ 3.30ghz":        4,
		"11th gen intel(r) core(tm) i5-1135g7 @ 2.40ghz": 11,
		"intel(r) core(tm) i7-1065g7 cpu @ 1.30ghz":      10,
		"13th gen intel(r) core(tm) i7-13700k":           13,
		"intel(r) core(tm) i3-7100 cpu @ 3.90ghz":        7,
		"intel(r) pentium(r) silver n5030 cpu @ 1.10ghz": 0,
	}
	for in, want := range cases {
		if got := intelCoreGen(in); got != want {
			t.Errorf("%s: gen %d, want %d", in, got, want)
		}
	}
}

func TestWin11CPU(t *testing.T) {
	cases := map[string]tri{
		"Intel(R) Core(TM) i5-10500 CPU @ 3.10GHz":    triYes,
		"Intel(R) Core(TM) i5-4590 CPU @ 3.30GHz":     triNo,
		"AMD Ryzen 5 3600 6-Core Processor":           triYes,
		"AMD Ryzen 5 2600 Six-Core Processor":         triYes,
		"AMD Ryzen 7 1700 Eight-Core Processor":       triNo,
		"AMD Ryzen 5 2400G with Radeon Vega Graphics": triUnknown,
		"AMD Ryzen 7 5700U with Radeon Graphics":      triYes,
		"Intel(R) Core(TM) Ultra 7 155H":              triYes,
		"Intel(R) Celeron(R) N4020 CPU @ 1.10GHz":     triUnknown,
	}
	for name, want := range cases {
		inv := &model.Inventory{CPU: model.CPU{Name: model.S(name, model.Detected, "")}}
		if got, why := win11CPU(inv); got != want {
			t.Errorf("%s: %v (%s), want %v", name, got, why, want)
		}
	}
}

func TestWindows11PorFixture(t *testing.T) {
	cases := map[string]model.OSLevel{
		"oficina-cumple":                 model.OSMeetsOfficial, // i5-10500, TPM 2.0, UEFI+SB
		"demo-ofimatica-ia":              model.OSMeetsOfficial, // Ryzen 5 3600, TPM 2.0, UEFI+SB
		"igpu-memoria-compartida":        model.OSMeetsOfficial,
		"laboratorio-windows-especifico": model.OSNotMet,  // i5-4590, TPM 1.2, Legacy
		"placa-requiere-bios":            model.OSUnknown, // UEFI con Secure Boot desactivado
	}
	for fx, want := range cases {
		inv := loadFixture(t, fx)
		got := evalWindows11(inv)
		if got.Level != want {
			t.Errorf("%s: %s, want %s; %v", fx, got.Level, want, got.Reasons)
		}
	}
}
