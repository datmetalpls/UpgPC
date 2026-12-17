package inventory

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"quelefalta/internal/model"
	"reflect"
	"runtime"
	"time"
)

type Provider interface {
	Name() string
	Scan(context.Context, *model.Inventory) error
}

func Scan(ctx context.Context) (*model.Inventory, error) {
	start := time.Now()
	inv := &model.Inventory{SchemaVersion: model.SchemaVersion, ScannedAt: time.Now().UTC(), Scanner: model.ScannerInfo{Version: "0.1.0", Platform: runtime.GOOS + "/" + runtime.GOARCH, Metrics: &model.ScanMetrics{}}}
	scanPlatform(ctx, inv)
	inv.Scanner.Metrics.WallMs = time.Since(start).Milliseconds()
	inv.Scanner.Metrics.ProcPeakMB = peakMemory()
	return inv, nil
}
func LoadInventory(path string) (*model.Inventory, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	var v model.Inventory
	e = json.Unmarshal(b, &v)
	return &v, e
}
func LoadFixture(name string) (*model.Inventory, error) {
	return LoadInventory(filepath.Join("testdata", "fixtures", name+".json"))
}
func LoadManual(path string) (model.Manual, error) {
	var m model.Manual
	b, e := os.ReadFile(path)
	if e != nil {
		return m, e
	}
	e = json.Unmarshal(b, &m)
	return m, e
}
func ApplyManual(inv *model.Inventory, m model.Manual) {
	dst := reflect.ValueOf(&inv.Manual).Elem()
	src := reflect.ValueOf(m)
	for i := 0; i < src.NumField(); i++ {
		v := src.Field(i)
		if v.IsZero() {
			continue
		}
		if v.Type() == reflect.TypeOf(model.Str{}) {
			x := v.Interface().(model.Str)
			if x.P == "" {
				x.P = model.UserProvided
			}
			v = reflect.ValueOf(x)
		}
		if v.Type() == reflect.TypeOf(model.Num{}) {
			x := v.Interface().(model.Num)
			if x.P == "" {
				x.P = model.UserProvided
			}
			v = reflect.ValueOf(x)
		}
		if v.Type() == reflect.TypeOf(model.Bool{}) {
			x := v.Interface().(model.Bool)
			if x.P == "" {
				x.P = model.UserProvided
			}
			v = reflect.ValueOf(x)
		}
		dst.Field(i).Set(v)
	}
}
func Redact(inv *model.Inventory) {
	inv.Machine.Serial = model.Str{}
	inv.Machine.Hostname = model.Str{}
	inv.Machine.User = model.Str{}
}
func Diff(a, b *model.Inventory) model.InventoryDiff {
	d := model.InventoryDiff{BeforeAt: a.ScannedAt, AfterAt: b.ScannedAt, PerfComparable: a.Bench != nil && b.Bench != nil && a.Bench.Version != "" && a.Bench.Version == b.Bench.Version}
	for _, x := range []struct {
		name string
		a, b any
	}{{"cpu", a.CPU, b.CPU}, {"ram", a.Memory, b.Memory}, {"gpu", a.GPUs, b.GPUs}, {"discos", a.Storage, b.Storage}, {"so", a.OS, b.OS}, {"bios", a.Firmware, b.Firmware}, {"bios_version", a.Board.BIOSVersion, b.Board.BIOSVersion}} {
		if !reflect.DeepEqual(x.a, x.b) {
			p, _ := json.Marshal(x.a)
			q, _ := json.Marshal(x.b)
			d.Changes = append(d.Changes, model.DiffChange{Field: x.name, Before: string(p), After: string(q)})
		}
	}
	return d
}
func classifyChassis(system int, types []int) string {
	for _, n := range types {
		switch n {
		case 8, 9, 10, 14, 31, 32:
			return "notebook"
		case 13:
			return "all-in-one"
		case 35, 36:
			return "mini"
		case 3, 4, 5, 6, 7, 15, 16:
			return "desktop"
		}
	}
	if system == 2 {
		return "notebook"
	}
	return ""
}
func memoryType(n int) string {
	return map[int]string{24: "DDR3", 26: "DDR4", 34: "DDR5", 30: "LPDDR4", 35: "LPDDR5"}[n]
}
func formFactor(n int) string { return map[int]string{8: "DIMM", 12: "SO-DIMM", 9: "Row of chips"}[n] }
func status(inv *model.Inventory, name string, start time.Time, err error) {
	s := model.ProviderStatus{Name: name, OK: err == nil, DurationMs: time.Since(start).Milliseconds()}
	if err != nil {
		s.Error = err.Error()
	}
	inv.Scanner.Providers = append(inv.Scanner.Providers, s)
}
func saveError(v any) string { return fmt.Sprint(v) }
