//go:build windows

package inventory

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"quelefalta/internal/model"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed windows.ps1
var script string
var kernel = syscall.NewLazyDLL("kernel32.dll")
var psapi = syscall.NewLazyDLL("psapi.dll")

type counters struct {
	Cb, PageFaultCount                                                                                                                                                     uint32
	PeakWorkingSetSize, WorkingSetSize, QuotaPeakPagedPoolUsage, QuotaPagedPoolUsage, QuotaPeakNonPagedPoolUsage, QuotaNonPagedPoolUsage, PagefileUsage, PeakPagefileUsage uintptr
}

func processPeak(h syscall.Handle) float64 {
	c := counters{}
	c.Cb = uint32(unsafe.Sizeof(c))
	r, _, _ := psapi.NewProc("GetProcessMemoryInfo").Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.Cb))
	if r == 0 {
		return 0
	}
	return float64(c.PeakWorkingSetSize) / 1048576
}
func peakMemory() float64 {
	h, _, _ := kernel.NewProc("GetCurrentProcess").Call()
	return processPeak(syscall.Handle(h))
}

type section struct {
	OK         bool             `json:"ok"`
	Error      string           `json:"error"`
	Data       []map[string]any `json:"data"`
	DurationMs int64            `json:"duration_ms"`
}

func str(m map[string]any, k string) string     { return strings.TrimSpace(fmt.Sprint(m[k])) }
func number(m map[string]any, k string) float64 { v, _ := m[k].(float64); return v }
func scanPlatform(ctx context.Context, inv *model.Inventory) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	out := &strings.Builder{}
	cmd.Stdout = out
	cmd.Stderr = &strings.Builder{}
	err := cmd.Start()
	if err != nil {
		status(inv, "powershell", start, err)
		return
	}
	inv.Scanner.Metrics.HelperProcesses = 1
	h, _ := syscall.OpenProcess(0x1000|0x0010, false, uint32(cmd.Process.Pid))
	err = cmd.Wait()
	if h != 0 {
		inv.Scanner.Metrics.HelperPeakMB = processPeak(h)
		syscall.CloseHandle(h)
	}
	inv.Scanner.Metrics.HelperWallMs = time.Since(start).Milliseconds()
	if err != nil {
		status(inv, "powershell", start, err)
		return
	}
	if err = parseWindows([]byte(out.String()), inv); err != nil {
		status(inv, "powershell", start, err)
	}
	var typ uint32
	r, _, _ := kernel.NewProc("GetFirmwareType").Call(uintptr(unsafe.Pointer(&typ)))
	if r != 0 {
		mode := map[uint32]string{1: "Legacy", 2: "UEFI"}[typ]
		if mode != "" {
			inv.Firmware.BootMode = model.S(mode, model.Detected, "GetFirmwareType")
		}
	}
	inv.CPU.Arch = model.S(runtime.GOARCH, model.Detected, "runtime")
	name, _ := os.Hostname()
	inv.Machine.Hostname = model.S(name, model.Detected, "os.Hostname")
	inv.Machine.User = model.S(os.Getenv("USERNAME"), model.Detected, "environment")
}
func parseWindows(data []byte, inv *model.Inventory) error {
	var sections map[string]section
	if e := json.Unmarshal(data, &sections); e != nil {
		return e
	}
	for name, s := range sections {
		p := model.ProviderStatus{Name: name, OK: s.OK, Error: s.Error, DurationMs: s.DurationMs}
		inv.Scanner.Providers = append(inv.Scanner.Providers, p)
	}
	first := func(k string) map[string]any {
		s := sections[k]
		if s.OK && len(s.Data) > 0 {
			return s.Data[0]
		}
		return map[string]any{}
	}
	s := func(m map[string]any, k, src string) model.Str {
		v := str(m, k)
		if v == "<nil>" || v == "" {
			return model.Str{}
		}
		return model.S(v, model.Detected, src)
	}
	n := func(m map[string]any, k, src string, scale float64) model.Num {
		v := number(m, k)
		if v == 0 {
			return model.Num{}
		}
		return model.N(v/scale, model.Detected, src)
	}
	sys := first("system")
	inv.Machine.Manufacturer = s(sys, "Manufacturer", "cim")
	inv.Machine.Model = s(sys, "Model", "cim")
	inv.Machine.SKU = s(sys, "SystemSKUNumber", "cim")
	inv.Machine.Family = s(sys, "SystemFamily", "cim")
	inv.Memory.TotalGB = n(sys, "TotalPhysicalMemory", "cim", 1073741824)
	var chassis []int
	if values, ok := first("enclosure")["ChassisTypes"].([]any); ok {
		for _, v := range values {
			if n, ok := v.(float64); ok {
				chassis = append(chassis, int(n))
			}
		}
	}
	typ := classifyChassis(int(number(sys, "PCSystemType")), chassis)
	manufacturer := strings.ToLower(inv.Machine.Manufacturer.V)
	for _, brand := range []string{"dell", "hewlett", "hp", "lenovo", "acer", "asus", "asustek", "samsung", "microsoft", "msi"} {
		if strings.Contains(manufacturer, brand) {
			inv.Machine.OEM = model.B(true, model.Inferred, "fabricante")
			break
		}
	}
	if typ != "" {
		inv.Machine.Type = model.S(typ, model.Inferred, "cim")
	}
	cpu := first("cpu")
	inv.CPU.Name = s(cpu, "Name", "cim")
	inv.CPU.Vendor = s(cpu, "Manufacturer", "cim")
	inv.CPU.Cores = n(cpu, "NumberOfCores", "cim", 1)
	inv.CPU.Threads = n(cpu, "NumberOfLogicalProcessors", "cim", 1)
	inv.CPU.BaseMHz = n(cpu, "MaxClockSpeed", "cim", 1)
	inv.CPU.Socket = s(cpu, "SocketDesignation", "cim")
	board := first("board")
	inv.Board.Manufacturer = s(board, "Manufacturer", "cim")
	inv.Board.Product = s(board, "Product", "cim")
	boardMaker := strings.ToLower(inv.Board.Manufacturer.V)
	for _, brand := range []string{"msi", "micro-star", "asus", "asustek", "gigabyte", "asrock"} {
		if typ != "notebook" && strings.Contains(manufacturer, brand) && strings.Contains(boardMaker, brand) {
			inv.Machine.OEM = model.B(false, model.Inferred, "fabricante de placa de consumo")
			break
		}
	}
	for _, device := range sections["pnp"].Data {
		name := str(device, "Name")
		lower := strings.ToLower(name)
		if strings.Contains(lower, "chipset") || strings.Contains(lower, "smbus") || strings.Contains(lower, " lpc") {
			inv.Board.Chipset = model.S(name, model.Inferred, "cim:Win32_PnPEntity")
			break
		}
	}
	if !inv.Board.Chipset.Known() {
		if match := regexp.MustCompile(`(?i)\b[abxhzw][0-9]{3}[a-z]?\b`).FindString(inv.Board.Product.V); match != "" {
			inv.Board.Chipset = model.S(strings.ToUpper(match), model.Inferred, "modelo de placa")
		}
	}
	bios := first("bios")
	inv.Board.BIOSVendor = s(bios, "Manufacturer", "cim")
	inv.Board.BIOSVersion = s(bios, "SMBIOSBIOSVersion", "cim")
	date := str(bios, "ReleaseDate")
	if len(date) >= 10 {
		if parsed, err := time.Parse("2006-01-02", date[:10]); err == nil {
			inv.Board.BIOSDate = model.S(parsed.Format("2006-01-02"), model.Detected, "cim:Win32_BIOS")
		}
	}
	inv.Machine.Serial = s(bios, "SerialNumber", "cim")
	arr := first("array")
	inv.Memory.SlotsTotal = n(arr, "MemoryDevices", "cim", 1)
	if v := number(arr, "MaxCapacityEx"); v > 0 {
		inv.Memory.MaxCapacityGB = model.N(v/1048576, model.Inferred, "cim")
	}
	var totalMemory float64
	allCapacities := len(sections["memory"].Data) > 0
	for _, m := range sections["memory"].Data {
		mt := memoryType(int(number(m, "SMBIOSMemoryType")))
		ff := formFactor(int(number(m, "FormFactor")))
		slot := str(m, "DeviceLocator")
		mod := model.MemModule{Slot: s(m, "DeviceLocator", "cim"), CapacityGB: n(m, "Capacity", "cim", 1073741824), SpeedMTs: n(m, "ConfiguredClockSpeed", "cim", 1), PartNumber: s(m, "PartNumber", "cim")}
		if bank := s(m, "BankLabel", "cim"); bank.Known() {
			if mod.Slot.Known() && !strings.EqualFold(bank.V, mod.Slot.V) {
				bank.V += " / " + mod.Slot.V
			}
			mod.Slot = bank
		}
		if mod.CapacityGB.Known() {
			totalMemory += mod.CapacityGB.V
		} else {
			allCapacities = false
		}
		if mt != "" {
			mod.Type = model.S(mt, model.Detected, "cim")
			inv.Memory.Type = mod.Type
		}
		if ff != "" {
			mod.FormFactor = model.S(ff, model.Detected, "cim")
			inv.Memory.FormFactor = mod.FormFactor
		}
		if strings.HasPrefix(mt, "LPDDR") || ff == "Row of chips" || (m["FormFactor"] != nil && number(m, "FormFactor") == 0) || (typ == "notebook" && (strings.Contains(strings.ToLower(slot), "onboard") || strings.Contains(strings.ToLower(slot), "controller0-channel"))) {
			mod.Soldered = model.B(true, model.Inferred, "cim")
		} else if typ == "desktop" && (ff == "DIMM" || ff == "SO-DIMM") {
			mod.Soldered = model.B(false, model.Detected, "cim:Win32_PhysicalMemory.FormFactor")
		}
		inv.Memory.Modules = append(inv.Memory.Modules, mod)
	}
	if allCapacities {
		inv.Memory.TotalGB = model.N(totalMemory, model.Detected, "cim:Win32_PhysicalMemory.Capacity")
	}
	if len(inv.Memory.Modules) > 0 {
		inv.Memory.SlotsUsed = model.N(float64(len(inv.Memory.Modules)), model.Detected, "cim")
	}
	for _, g := range sections["gpu"].Data {
		name := str(g, "Name")
		low := strings.ToLower(name)
		gpu := model.GPU{Name: s(g, "Name", "cim"), Vendor: s(g, "AdapterCompatibility", "cim"), Driver: s(g, "DriverVersion", "cim")}
		integrated := strings.Contains(low, "intel") && (strings.Contains(low, "uhd") || strings.Contains(low, "iris") || strings.Contains(low, "hd graphics")) || strings.Contains(low, "radeon(tm) graphics") || (strings.Contains(low, "vega") && !strings.Contains(low, "rx vega"))
		if integrated {
			gpu.Kind = model.S("integrada", model.Inferred, "nombre")
		} else {
			gpu.Kind = model.S("dedicada", model.Inferred, "nombre")
			if sections["vram"].OK && number(g, "AdapterRAM") < 4293918720 {
				gpu.DedicatedVRAMGB = n(g, "AdapterRAM", "cim", 1073741824)
			}
			for _, v := range sections["vram"].Data {
				if strings.EqualFold(str(v, "DriverDesc"), name) {
					size := number(v, "HardwareInformation.qwMemorySize")
					if size == 0 {
						size = number(v, "HardwareInformation.MemorySize")
						if bytes, ok := v["HardwareInformation.MemorySize"].([]any); ok {
							for i, b := range bytes {
								if i >= 8 {
									break
								}
								if n, ok := b.(float64); ok {
									size += n * float64(uint64(1)<<(8*i))
								}
							}
						}
					}
					if size > 0 {
						gpu.DedicatedVRAMGB = model.N(size/1073741824, model.Detected, "registro")
					}
					break
				}
			}
		}
		inv.GPUs = append(inv.GPUs, gpu)
	}
	for _, d := range sections["disks"].Data {
		disk := model.Disk{Model: s(d, "Model", "cim"), SizeGB: n(d, "Size", "cim", 1e9)}
		for _, pd := range sections["physicaldisk"].Data {
			deviceID := str(pd, "DeviceId")
			index, indexOK := d["Index"].(float64)
			if (deviceID != "<nil>" && indexOK && deviceID == fmt.Sprint(int(index))) || (disk.Model.Known() && strings.EqualFold(disk.Model.V, str(pd, "FriendlyName"))) {
				if bus := map[int]string{17: "NVMe", 11: "SATA", 7: "USB", 3: "SATA"}[int(number(pd, "BusType"))]; bus != "" {
					disk.Bus = model.S(bus, model.Detected, "cim:MSFT_PhysicalDisk.BusType")
				}
				if media := map[int]string{4: "SSD", 3: "HDD"}[int(number(pd, "MediaType"))]; media != "" {
					disk.MediaType = model.S(media, model.Detected, "cim:MSFT_PhysicalDisk.MediaType")
				}
				break
			}
		}
		if sections["systemdisk"].OK {
			for _, sysdisk := range sections["systemdisk"].Data {
				if id := str(d, "DeviceID"); id != "<nil>" && strings.EqualFold(id, str(sysdisk, "DeviceID")) {
					disk.System = model.B(true, model.Detected, "cim:Win32_LogicalDiskToPartition")
					break
				}
			}
		}
		inv.Storage = append(inv.Storage, disk)
	}
	if b := first("battery"); len(b) > 0 {
		inv.Battery = &model.Battery{Present: model.B(true, model.Detected, "cim"), Status: s(b, "Status", "cim")}
		design := number(first("battery_static"), "DesignedCapacity")
		full := number(first("battery_full"), "FullChargedCapacity")
		if design > 0 {
			inv.Battery.DesignWh = model.N(design/1000, model.Detected, "wmi")
		}
		if full > 0 {
			inv.Battery.FullWh = model.N(full/1000, model.Detected, "wmi")
		}
		if design > 0 && full > 0 {
			inv.Battery.HealthPct = model.N(full/design*100, model.Inferred, "wmi")
		}
	}
	if t := first("tpm"); len(t) > 0 {
		inv.Firmware.TPMPresent = model.B(true, model.Detected, "cim")
		inv.Firmware.TPMVersion = s(t, "SpecVersion", "cim")
	}
	o := first("os")
	inv.OS.Name = s(o, "Caption", "cim")
	inv.OS.Version = s(o, "Version", "cim")
	inv.OS.Build = s(o, "BuildNumber", "cim")
	inv.OS.Arch = s(o, "OSArchitecture", "cim")
	inv.OS.Family = model.S("windows", model.Detected, "runtime")
	if sec := first("secureboot"); sec["enabled"] != nil {
		v, _ := sec["enabled"].(bool)
		inv.Firmware.SecureBoot = model.B(v, model.Detected, "Confirm-SecureBootUEFI")
	}
	return nil
}
