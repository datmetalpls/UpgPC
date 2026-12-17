package market

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"quelefalta/internal/model"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Adapter interface {
	Name() string
	Load(context.Context) ([]model.Offer, error)
}
type CSVAdapter struct {
	Path string
	Now  time.Time
}

func (a CSVAdapter) Name() string { return a.Path }
func (a CSVAdapter) Load(ctx context.Context) ([]model.Offer, error) {
	b, e := os.ReadFile(a.Path)
	if e != nil {
		return nil, e
	}
	demo := strings.HasPrefix(strings.ToUpper(filepath.Base(a.Path)), "DEMO-")
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") && (strings.Contains(strings.ToUpper(line), "DEMO")) {
			demo = true
		}
	}
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\ufeff")))
	r.Comment = '#'
	rows, e := r.ReadAll()
	if e != nil {
		return nil, e
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("CSV vacío")
	}
	indexes := map[string]int{}
	for i, h := range rows[0] {
		indexes[strings.TrimSpace(h)] = i
	}
	for _, k := range []string{"tipo", "modelo", "tienda", "condicion", "fecha_consulta"} {
		if _, ok := indexes[k]; !ok {
			return nil, fmt.Errorf("falta columna %s", k)
		}
	}
	var out []model.Offer
	now := a.Now
	if now.IsZero() {
		now = time.Now()
	}
	for n, row := range rows[1:] {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		get := func(k string) string {
			i, ok := indexes[k]
			if !ok || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		var err error
		num := func(k string) float64 {
			s := get(k)
			if s == "" {
				return 0
			}
			v, e := strconv.ParseFloat(s, 64)
			if e != nil || v < 0 {
				err = fmt.Errorf("fila %d: %s inválido", n+2, k)
			}
			return v
		}
		o := model.Offer{Kind: model.PartKind(get("tipo")), Model: get("modelo"), SKU: get("sku"), Variant: get("variante"), Store: get("tienda"), URL: get("url"), Condition: get("condicion"), PriceTransferCLP: int64(num("precio_transferencia")), PriceOtherCLP: int64(num("precio_otros_medios")), Stock: get("stock"), QueriedAt: get("fecha_consulta"), Region: get("region"), Source: "csv:" + a.Path, ID: fmt.Sprintf("%s:%d", a.Path, n+2)}
		o.Spec = model.PartSpec{CapacityGB: num("capacidad_gb"), Modules: int(num("modulos")), MemType: get("tipo_memoria"), SpeedMTs: int(num("velocidad_mts")), FormFactor: get("formato"), Interface: get("interfaz"), PCIeGen: int(num("pcie_gen")), LengthMM: int(num("largo_mm")), Slots: num("ranuras"), TDPW: int(num("tdp_w")), MinPSUW: int(num("fuente_min_w")), PowerConn: get("conector_energia"), LowProfile: strings.EqualFold(get("perfil_bajo"), "si"), Socket: get("socket"), VRAMGB: num("vram_gb"), Watts: int(num("watts")), HeightMM: int(num("alto_mm")), Cores: int(num("nucleos")), Threads: int(num("hilos")), PerfClass: int(num("clase_rendimiento"))}
		if get("despacho") != "" {
			v := int64(num("despacho"))
			o.ShippingCLP = &v
		} else {
			o.Warnings = append(o.Warnings, "despacho desconocido: el costo final está incompleto")
		}
		if o.Stock == "" {
			o.Stock = "desconocido"
		}
		if o.Stock != "disponible" {
			o.Warnings = append(o.Warnings, "sin stock confirmado")
		}
		d, e := time.Parse("2006-01-02", o.QueriedAt)
		if e != nil {
			return nil, fmt.Errorf("fila %d: fecha inválida", n+2)
		}
		o.Stale = now.Sub(d) > 14*24*time.Hour
		if o.Stale {
			o.Warnings = append(o.Warnings, "oferta antigua ("+o.QueriedAt+")")
		}
		if err != nil {
			return nil, err
		}
		if o.Kind == "" || o.Model == "" || o.Store == "" || o.Condition == "" || (o.PriceTransferCLP == 0 && o.PriceOtherCLP == 0) {
			return nil, fmt.Errorf("fila %d: faltan datos obligatorios", n+2)
		}
		if strings.Contains(strings.ToUpper(o.Store+" "+o.Model), "DEMO") {
			demo = true
		}
		out = append(out, o)
	}
	for i := range out {
		out[i].IsDemo = demo
	}
	return out, nil
}
func key(o model.Offer) string {
	id := o.SKU
	if id == "" {
		id = o.Model
	}
	norm := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
	return fmt.Sprintf("%s|%s|%s|%g|%d|%s", o.Kind, norm(id), norm(o.Variant), o.Spec.CapacityGB, o.Spec.Modules, norm(o.Condition))
}
func Dedup(offers []model.Offer) []model.Offer {
	out := append([]model.Offer(nil), offers...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := key(out[i]), key(out[j])
		if a != b {
			return a < b
		}
		x, y := out[i], out[j]
		if (x.ShippingCLP == nil) != (y.ShippingCLP == nil) {
			return x.ShippingCLP != nil
		}
		p, _ := x.BestPrice()
		q, _ := y.BestPrice()
		if x.ShippingCLP != nil {
			p += *x.ShippingCLP
			q += *y.ShippingCLP
		}
		return p < q
	})
	return out
}
func BestPerGroup(offers []model.Offer) []model.Offer {
	var out []model.Offer
	last := ""
	for _, o := range Dedup(offers) {
		k := key(o)
		if k != last {
			out = append(out, o)
			last = k
		}
	}
	return out
}
