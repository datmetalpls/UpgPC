//go:build windows

package inventory

import (
	"context"
	"quelefalta/internal/model"
	"testing"
	"time"
)

func TestFailedProvider(t *testing.T) {
	inv := &model.Inventory{}
	err := parseWindows([]byte(`{"system":{"ok":true,"data":[{"Model":"PC"}]},"cpu":{"ok":false,"error":"denegado"}}`), inv)
	if err != nil || inv.Machine.Model.V != "PC" || len(inv.Scanner.Providers) != 2 {
		t.Fatalf("%v %+v", err, inv)
	}
}
func TestRealScan(t *testing.T) {
	start := time.Now()
	inv, e := Scan(context.Background())
	if e != nil || time.Since(start) >= 15*time.Second || inv.Scanner.Metrics.HelperProcesses != 1 {
		t.Fatalf("scan: %v, %v", e, time.Since(start))
	}
}

func TestIntegratedGPUAndSoldered(t *testing.T) {
	inv := &model.Inventory{}
	data := `{"system":{"ok":true,"data":[{"PCSystemType":2}]},"memory":{"ok":true,"data":[{"SMBIOSMemoryType":35,"FormFactor":0,"DeviceLocator":"Onboard","Capacity":8589934592}]},"gpu":{"ok":true,"data":[{"Name":"AMD Radeon(TM) Graphics","AdapterRAM":4294967295}]}}`
	if e := parseWindows([]byte(data), inv); e != nil {
		t.Fatal(e)
	}
	if len(inv.GPUs) != 1 || inv.GPUs[0].Kind.V != "integrada" || inv.GPUs[0].DedicatedVRAMGB.Known() || len(inv.Memory.Modules) != 1 || !inv.Memory.Modules[0].Soldered.V || inv.Memory.Modules[0].Soldered.P != model.Inferred {
		t.Fatalf("%+v %+v", inv.GPUs, inv.Memory)
	}
}
func TestWindowsHardwareMapping(t *testing.T) {
	data := `{"system":{"ok":true,"data":[{"TotalPhysicalMemory":32000000000}]},"enclosure":{"ok":true,"data":[{"ChassisTypes":[3]}]},"memory":{"ok":true,"data":[{"BankLabel":"BANK 0","DeviceLocator":"DIMM 0","FormFactor":8,"Capacity":17179869184},{"BankLabel":"BANK 1","DeviceLocator":"DIMM 0","FormFactor":8,"Capacity":17179869184}]},"gpu":{"ok":true,"data":[{"Name":"RTX 4060","AdapterRAM":4293918720}]},"vram":{"ok":true,"data":[{"DriverDesc":"RTX 4060","HardwareInformation.qwMemorySize":8589934592}]},"disks":{"ok":true,"data":[{"Index":0,"DeviceID":"disk0","Model":"Fast Disk","InterfaceType":"SCSI"}]},"physicaldisk":{"ok":true,"data":[{"DeviceId":"0","FriendlyName":"Fast Disk","BusType":17,"MediaType":4}]},"systemdisk":{"ok":true,"data":[{"DeviceID":"disk0"}]}}`
	inv := &model.Inventory{}
	if e := parseWindows([]byte(data), inv); e != nil {
		t.Fatal(e)
	}
	if inv.Memory.TotalGB.V != 32 || inv.Memory.Modules[0].Slot.V == inv.Memory.Modules[1].Slot.V || !inv.Memory.Modules[0].Soldered.Known() || inv.Memory.Modules[0].Soldered.V {
		t.Fatalf("memoria: %+v", inv.Memory)
	}
	if inv.GPUs[0].DedicatedVRAMGB.V != 8 {
		t.Fatalf("GPU: %+v", inv.GPUs[0])
	}
	d := inv.Storage[0]
	if d.Bus.V != "NVMe" || d.MediaType.V != "SSD" || !d.System.V {
		t.Fatalf("disco: %+v", d)
	}
	for _, vr := range []string{`{"ok":false}`, `{"ok":true,"data":[]}`} {
		text := `{"gpu":{"ok":true,"data":[{"Name":"RTX","AdapterRAM":4293918720}]},"vram":` + vr + `}`
		test := &model.Inventory{}
		if e := parseWindows([]byte(text), test); e != nil {
			t.Fatal(e)
		}
		if test.GPUs[0].DedicatedVRAMGB.Known() {
			t.Fatal("VRAM truncada marcada como detectada")
		}
	}
}
