package main

import (
	"quelefalta/internal/model"
	"testing"
)

func TestManualSet(t *testing.T) {
	var m model.Manual
	for _, s := range []string{"psu_watts=550", "has_12vhpwr=no", "m2=M2:si:M:NVMe|SATA:2280"} {
		if e := setManual(&m, s); e != nil {
			t.Fatal(e)
		}
	}
	if m.PSUWatts.V != 550 || m.PSUWatts.P != model.UserProvided || !m.Has12VHPWR.Known() || m.Has12VHPWR.V || len(m.M2Slots) != 1 || len(m.M2Slots[0].Protocols) != 2 {
		t.Fatalf("manual: %+v", m)
	}
	if setManual(&m, "psu_watts=-1") == nil {
		t.Fatal("aceptó valor negativo")
	}
}
