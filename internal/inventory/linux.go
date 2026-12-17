//go:build linux

package inventory

import (
	"context"
	"os"
	"quelefalta/internal/model"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func scanPlatform(ctx context.Context, inv *model.Inventory) {
	start := time.Now()
	b, e := os.ReadFile("/proc/cpuinfo")
	if e == nil {
		for _, line := range strings.Split(string(b), "\n") {
			p := strings.SplitN(line, ":", 2)
			if len(p) == 2 && strings.TrimSpace(p[0]) == "model name" {
				inv.CPU.Name = model.S(strings.TrimSpace(p[1]), model.Detected, "/proc/cpuinfo")
				break
			}
		}
		inv.CPU.Threads = model.N(float64(runtime.NumCPU()), model.Detected, "runtime")
	}
	status(inv, "cpu", start, e)
	start = time.Now()
	b, e = os.ReadFile("/proc/meminfo")
	if e == nil {
		for _, l := range strings.Split(string(b), "\n") {
			f := strings.Fields(l)
			if len(f) > 1 && f[0] == "MemTotal:" {
				n, _ := strconv.ParseFloat(f[1], 64)
				inv.Memory.TotalGB = model.N(n/1048576, model.Detected, "/proc/meminfo")
			}
		}
	}
	status(inv, "memoria", start, e)
	start = time.Now()
	read := func(path string) string { b, _ := os.ReadFile(path); return strings.TrimSpace(string(b)) }
	inv.Machine.Manufacturer = model.S(read("/sys/class/dmi/id/sys_vendor"), model.Detected, "sysfs")
	inv.Machine.Model = model.S(read("/sys/class/dmi/id/product_name"), model.Detected, "sysfs")
	inv.Machine.Serial = model.S(read("/sys/class/dmi/id/product_serial"), model.Detected, "sysfs")
	inv.OS.Family = model.S("linux", model.Detected, "runtime")
	inv.OS.Arch = model.S(runtime.GOARCH, model.Detected, "runtime")
	status(inv, "sistema", start, nil)
	start = time.Now()
	entries, e := os.ReadDir("/sys/block")
	if e == nil {
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "ram") {
				continue
			}
			base := "/sys/block/" + name + "/"
			disk := model.Disk{}
			if v := read(base + "device/model"); v != "" {
				disk.Model = model.S(v, model.Detected, "sysfs")
			}
			if v, err := strconv.ParseFloat(read(base+"size"), 64); err == nil && v > 0 {
				disk.SizeGB = model.N(v*512/1e9, model.Detected, "sysfs")
			}
			switch read(base + "queue/rotational") {
			case "0":
				disk.MediaType = model.S("SSD", model.Inferred, "sysfs")
			case "1":
				disk.MediaType = model.S("HDD", model.Inferred, "sysfs")
			}
			if strings.HasPrefix(name, "nvme") {
				disk.Bus = model.S("NVMe", model.Inferred, "sysfs")
			}
			inv.Storage = append(inv.Storage, disk)
		}
	}
	status(inv, "discos", start, e)
}
func peakMemory() float64 {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) > 1 && f[0] == "VmHWM:" {
			n, _ := strconv.ParseFloat(f[1], 64)
			return n / 1024
		}
	}
	return 0
}
