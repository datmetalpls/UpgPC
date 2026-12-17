package inventory

import (
	"quelefalta/internal/model"
	"testing"
)

func TestInventoryHelpers(t *testing.T) {
	if classifyChassis(2, nil) != "notebook" || classifyChassis(0, []int{13}) != "all-in-one" || memoryType(34) != "DDR5" || formFactor(12) != "SO-DIMM" {
		t.Fatal("clasificación incorrecta")
	}
	a := &model.Inventory{}
	a.Machine.Serial = model.S("serial", model.Detected, "test")
	a.Machine.User = model.S("usuario", model.Detected, "test")
	b := *a
	b.CPU.Name = model.S("CPU", model.Detected, "test")
	if len(Diff(a, &b).Changes) != 1 {
		t.Fatal("diff incorrecto")
	}
	Redact(a)
	if a.Machine.Serial.Known() || a.Machine.User.Known() {
		t.Fatal("datos privados")
	}
}
