package main

import (
	"fmt"
	"math"
	"quelefalta/internal/advisor"
	"quelefalta/internal/model"
	"reflect"
	"strconv"
	"strings"
)

func parsePiece(input string) (model.Candidate, error) {
	var c model.Candidate
	fields := map[string]string{"capacidad_gb": "CapacityGB", "modulos": "Modules", "tipo_memoria": "MemType", "velocidad_mts": "SpeedMTs", "formato": "FormFactor", "interfaz": "Interface", "pcie_gen": "PCIeGen", "largo_mm": "LengthMM", "ranuras": "Slots", "tdp_w": "TDPW", "fuente_min_w": "MinPSUW", "conector_energia": "PowerConn", "perfil_bajo": "LowProfile", "socket": "Socket", "vram_gb": "VRAMGB", "watts": "Watts", "alto_mm": "HeightMM", "nucleos": "Cores", "hilos": "Threads", "clase_rendimiento": "PerfClass"}
	for _, part := range strings.Split(input, ",") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 || kv[1] == "" {
			return c, fmt.Errorf("pieza inválida: %s", part)
		}
		key, v := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
		switch key {
		case "tipo":
			c.Kind = model.PartKind(v)
			continue
		case "modelo":
			c.Model = v
			continue
		case "sku":
			c.SKU = v
			continue
		}
		name, ok := fields[key]
		if !ok {
			return c, fmt.Errorf("clave de pieza desconocida: %s", key)
		}
		f := reflect.ValueOf(&c.Spec).Elem().FieldByName(name)
		switch f.Kind() {
		case reflect.String:
			f.SetString(v)
		case reflect.Bool:
			b, e := parseBool(v)
			if e != nil {
				return c, e
			}
			f.SetBool(b)
		case reflect.Int:
			n, e := strconv.Atoi(v)
			if e != nil || n < 0 {
				return c, fmt.Errorf("valor inválido para %s", key)
			}
			f.SetInt(int64(n))
		case reflect.Float64:
			n, e := strconv.ParseFloat(v, 64)
			if e != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
				return c, fmt.Errorf("valor inválido para %s", key)
			}
			f.SetFloat(n)
		}
	}
	if c.Kind == "" {
		return c, fmt.Errorf("indica el tipo de pieza")
	}
	return c, nil
}
func showMetrics(m *model.ScanMetrics) {
	if m != nil {
		fmt.Printf("Escaneo: %d ms; pico proceso: %.2f MB; pico auxiliares: %.2f MB (%d procesos, %d ms)\n", m.WallMs, m.ProcPeakMB, m.HelperPeakMB, m.HelperProcesses, m.HelperWallMs)
	}
}
func showReport(r *model.Report, hide bool) {
	priority := r.Request.Priority
	if priority == "" && len(r.Request.Profiles) > 0 {
		priority = r.Request.Profiles[0]
	}
	fmt.Printf("Uso elegido: %s; prioridad: %s; presupuesto: %s\n", profileNames(r), profileName(r, priority), advisor.CLP(r.Request.BudgetCLP))
	rec := r.Recommendation
	fmt.Printf("DECISIÓN: %s — %s\n", strings.ToUpper(decisionLabel(rec.Decision)), rec.Headline)
	fmt.Printf("Razón: %s\nConfianza: %s\nCambiaría si: %s\n", rec.Reason, rec.Confidence, rec.WouldChangeIf)
	fmt.Printf("Costo estimado: %s", advisor.CLP(rec.EstimatedCLP))
	if !rec.CostComplete {
		fmt.Print(" (incompleto: falta despacho u otro costo)")
	}
	fmt.Println()
	if rec.Primary != nil && rec.Primary.Offer != nil {
		o := rec.Primary.Offer
		price, transfer := o.BestPrice()
		method := "otros medios"
		if transfer {
			method = "transferencia"
		}
		fmt.Printf("Oferta elegida: %s — %s; %s; stock: %s; fecha: %s; precio: %s por %s\n", o.Model, o.Store, o.Condition, o.Stock, o.QueriedAt, advisor.CLP(price), method)
	}
	fmt.Println("Qué verificar antes de pagar:")
	if len(rec.Pending) == 0 {
		fmt.Println("  Sin verificaciones pendientes informadas.")
	}
	for i, p := range rec.Pending {
		fmt.Printf("  %d. %s\n", i+1, p.Question)
	}
	if r.Tier.Unclassified || r.Tier.Level == 0 {
		fmt.Println("Nivel general: sin clasificar")
	} else if hide {
		fmt.Printf("Nivel general: %s\n", r.Tier.Description)
	} else {
		fmt.Printf("Nivel general: %d — %s\n", r.Tier.Level, r.Tier.Nickname)
	}
	fmt.Println("Perfiles:")
	for _, p := range r.Profiles {
		fmt.Printf("  %s: %s; limitante: %s\n", p.Label, advisor.FitLabel(p.Fit), limitingLabel(p.Limiting))
	}
	if r.DemoData {
		fmt.Println("DATOS DE DEMOSTRACIÓN: no son precios de mercado")
	}
	if !r.PerfMeasured {
		fmt.Println("Rendimiento estimado, no medido")
	}
}

func decisionLabel(d model.Decision) string {
	switch d {
	case model.DecKeep:
		return "mantener"
	case model.DecUpgrade:
		return "mejorar"
	case model.DecReplace:
		return "cambiar de equipo"
	case model.DecWaitVerify:
		return "esperar y verificar"
	case model.DecSaveMoney:
		return "guarda la plata"
	}
	return string(d)
}

func limitingLabel(s string) string {
	switch s {
	case "ram":
		return "memoria RAM"
	case "vram":
		return "memoria de video (VRAM)"
	case "gpu":
		return "tarjeta gráfica"
	case "cpu":
		return "procesador"
	case "almacenamiento":
		return "almacenamiento"
	case "so":
		return "sistema operativo"
	case "ninguno", "":
		return "ninguno"
	}
	return s
}

func profileName(r *model.Report, id model.ProfileID) string {
	for _, p := range r.Profiles {
		if p.Profile == id && p.Label != "" {
			return p.Label
		}
	}
	return string(id)
}

func profileNames(r *model.Report) string {
	var out []string
	for _, id := range r.Request.Profiles {
		out = append(out, profileName(r, id))
	}
	return strings.Join(out, ", ")
}
