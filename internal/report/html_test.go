package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"quelefalta/internal/model"
)

// Los 10 apodos exactos de la escala, copiados de internal/rules/tier.go (tierInfo).
var apodos = []string{"Tablón", "Balsa", "Bote a remo", "Lancha", "Velero",
	"Yate", "Crucero", "Portaaviones", "Transbordador espacial", "PC NASA"}

const urlOferta = "https://tienda.example.cl/producto/ram-16gb"

func i64(v int64) *int64 { return &v }

func sampleRubric() []model.TierLevel {
	var out []model.TierLevel
	desc := []string{
		"Sin capacidad útil para tareas actuales.",
		"Navegación básica con esperas largas.",
		"Ofimática ligera con un programa a la vez.",
		"Ofimática y videollamadas fluidas.",
		"Programación y multitarea moderada.",
		"Juegos 1080p en calidad media; IA pequeña en CPU.",
		"Juegos 1080p alto; modelos de IA de 7-8B en GPU.",
		"Juegos 1440p; edición de video 4K.",
		"Juegos 4K; IA de 13-34B con descarga parcial.",
		"Estación de trabajo: IA de 70B, render pesado.",
	}
	for i, n := range apodos {
		out = append(out, model.TierLevel{
			Level: i + 1, Nickname: n, Description: desc[i],
			Criteria:  []string{"RAM mínima según nivel", "clase de CPU del catálogo"},
			Workloads: []string{"carga de ejemplo del nivel " + n},
			Reference: []string{"equipo de calibración " + n},
		})
	}
	return out
}

func offer(id, model_ string, kind model.PartKind, transfer, other int64, ship *int64, stock string, stale bool) *model.Offer {
	return &model.Offer{
		ID: id, Kind: kind, Model: model_, Store: "Tienda Demo", Condition: "nuevo",
		PriceTransferCLP: transfer, PriceOtherCLP: other, ShippingCLP: ship, Stock: stock,
		QueriedAt: "2026-12-10", Source: "demo", IsDemo: true, Stale: stale,
	}
}

func check(rule string, st model.CompatStatus, reason string, ev ...model.Evidence) model.Check {
	c := model.Check{RuleID: rule, Status: st, Reason: reason, Evidence: ev}
	switch st {
	case model.CompatConditional:
		c.Condition = "Que la fuente tenga un conector PCIe de 8 pines libre."
	case model.CompatInsufficient:
		c.Question = "¿Cuántos watts tiene tu fuente? Mira la etiqueta lateral."
	}
	return c
}

func sampleReport() *model.Report {
	ram := offer("o1", "Kingston Fury 16GB (2x8) DDR4 3200", model.PartRAM, 38990, 41990, nil, "disponible", false)
	ram.URL = urlOferta
	ssd := offer("o2", "SSD NVMe 1TB <script>alert('xss')</script>", model.PartSSD, 52990, 0, i64(3990), "desconocido", true)
	gpu := offer("o3", "GeForce RTX 3060 12GB", model.PartGPU, 0, 289990, i64(0), "disponible", false)
	cpu := offer("o4", "Ryzen 5 5600", model.PartCPU, 99990, 104990, i64(4990), "sin-stock", false)

	opts := []model.Option{
		{Rank: 2, Kind: model.PartSSD, Title: "SSD NVMe 1TB", Offer: ssd, TotalCLP: 56980, TotalComplete: true, WithinBudget: true,
			Compat: model.CompatResult{Status: model.CompatConditional, Summary: "Cabe si la ranura M.2 admite NVMe.",
				Checks: []model.Check{check("ssd.protocol", model.CompatConditional, "El conector M.2 no confirma NVMe.",
					model.Evidence{Field: "manual.m2_slots[0].protocols", Value: "", Provenance: model.Unknown})}},
			FitBefore: model.FitLimited, FitAfter: model.FitLimited, Impact: "bajo", ImpactWhy: "Mejora tiempos de carga."},
		{Rank: 1, Kind: model.PartRAM, Title: "RAM 16GB DDR4", Offer: ram, TotalCLP: 38990, TotalComplete: false, WithinBudget: true,
			Compat: model.CompatResult{Status: model.CompatConfirmed, Summary: "Formato y tipo coinciden.",
				Checks: []model.Check{check("ram.form_factor", model.CompatConfirmed, "DIMM DDR4 detectado.",
					model.Evidence{Field: "memory.form_factor", Value: "DIMM", Provenance: model.Detected, Source: "cim:Win32_PhysicalMemory"},
					model.Evidence{Field: "memory.type", Value: "DDR4", Provenance: model.Inferred, Source: "SMBIOS 26"})}},
			FitBefore: model.FitLimited, FitAfter: model.FitGood, Impact: "alto", ImpactWhy: "8 GB es el cuello de botella para programar con varias apps."},
		{Rank: 3, Kind: model.PartGPU, Title: "RTX 3060 12GB", Offer: gpu, TotalCLP: 289990, TotalComplete: true, WithinBudget: false,
			Compat: model.CompatResult{Status: model.CompatInsufficient, Summary: "Falta saber la fuente.",
				Checks: []model.Check{check("gpu.psu_watts", model.CompatInsufficient, "Potencia de la fuente desconocida.",
					model.Evidence{Field: "manual.psu_watts", Value: "550", Provenance: model.UserProvided})},
				Requires: []model.Requirement{{Kind: model.PartPSU, Reason: "Fuente de 550 W", Hard: false}}},
			FitBefore: model.FitLimited, FitAfter: model.FitLimited, Impact: "nulo", ImpactWhy: "No acelera la tarea prioritaria."},
		{Rank: 4, Kind: model.PartCPU, Title: "Ryzen 5 5600", Offer: cpu, TotalCLP: 104980, TotalComplete: true, WithinBudget: true,
			Compat: model.CompatResult{Status: model.CompatIncompatible, Summary: "Socket distinto.",
				Checks: []model.Check{check("cpu.socket", model.CompatIncompatible, "La placa es LGA1200 y el CPU AM4.")}},
			FitBefore: model.FitLimited, FitAfter: model.FitLimited, Impact: "medio"},
	}

	return &model.Report{
		SchemaVersion: model.SchemaVersion,
		GeneratedAt:   time.Date(2026, 12, 17, 15, 30, 0, 0, time.UTC),
		AppVersion:    "0.1.0-prueba",
		DemoData:      true,
		PerfMeasured:  false,
		Redacted:      true,
		Request: model.Request{
			Profiles:  []model.ProfileID{model.ProfOffice, model.ProfStudyDev, model.ProfAIChat},
			Priority:  model.ProfStudyDev,
			BudgetCLP: 150000, Region: "Biobío", Condition: "cualquiera",
		},
		Inventory: model.Inventory{
			SchemaVersion: model.SchemaVersion, Fixture: "oficina-demo",
			ScannedAt: time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC),
			Scanner: model.ScannerInfo{Version: "0.1.0", Platform: "fixture",
				Providers: []model.ProviderStatus{{Name: "cim", OK: true, DurationMs: 812}, {Name: "dxgi", OK: false, Error: "acceso denegado", DurationMs: 15}},
				Metrics:   &model.ScanMetrics{WallMs: 2350, ProcPeakMB: 38.4, HelperProcesses: 1, HelperPeakMB: 61.2, HelperWallMs: 1900}},
			Machine: model.Machine{Type: model.S("desktop", model.Detected, "cim"), Manufacturer: model.S("Dell", model.Detected, "cim"),
				Model: model.S("OptiPlex 7080 <b>", model.Detected, "cim"), OEM: model.B(true, model.Inferred, "heurística")},
			CPU: model.CPU{Name: model.S("Intel Core i5-10500", model.Detected, "cim:Win32_Processor"), Cores: model.N(6, model.Detected, ""), Threads: model.N(12, model.Detected, ""), BaseMHz: model.N(3100, model.Detected, ""), Socket: model.S("LGA1200", model.Inferred, "catálogo")},
			Memory: model.Memory{TotalGB: model.N(8, model.Detected, ""), Type: model.S("DDR4", model.Detected, ""), FormFactor: model.S("DIMM", model.Detected, ""), SlotsTotal: model.N(4, model.Detected, ""), SlotsUsed: model.N(1, model.Detected, ""),
				Modules: []model.MemModule{{Slot: model.S("DIMM1", model.Detected, ""), CapacityGB: model.N(8, model.Detected, ""), SpeedMTs: model.N(2666, model.Detected, "")}}},
			GPUs: []model.GPU{{Name: model.S("Intel UHD 630", model.Detected, ""), Kind: model.S("integrada", model.Detected, ""),
				DedicatedVRAMGB: model.N(0.1, model.Detected, "dxgi"), SharedMemoryGB: model.N(3.9, model.Detected, "dxgi")}},
			Storage: []model.Disk{{Model: model.S("SATA SSD 256GB", model.Detected, ""), SizeGB: model.N(256, model.Detected, ""), MediaType: model.S("SSD", model.Detected, ""), Bus: model.S("SATA", model.Detected, ""), System: model.B(true, model.Detected, "")}},
			OS:      model.OSInfo{Name: model.S("Windows 11 Pro", model.Detected, ""), Version: model.S("24H2", model.Detected, "")},
			Manual:  model.Manual{PSUWatts: model.N(260, model.UserProvided, "etiqueta"), M2Slots: []model.M2Slot{{Name: "M2_1", Free: true, Key: "M", Prov: model.Inferred}}},
		},
		Profiles: []model.ProfileResult{
			{Profile: model.ProfOffice, Label: "Ofimática y videollamadas", Fit: model.FitGood, WorksToday: []string{"Office y Meet"}, Limiting: "ninguno", Estimated: true},
			{Profile: model.ProfStudyDev, Label: "Estudio y programación", Fit: model.FitLimited, Limiting: "ram", LimitingWhy: "8 GB se llenan con IDE + navegador.", ImpactUpgrade: model.PartRAM, ImpactWhy: "Pasar a 16 GB.", Estimated: true},
			{Profile: model.ProfAIChat, Label: "IA local: chat", Fit: model.FitInsufficient, Limiting: "vram", Estimated: true},
		},
		Tier:    model.TierResult{RubricVersion: "2026.12-1", Level: 4, Nickname: "Lancha", Description: "Ofimática y videollamadas fluidas.", Reasons: []string{"CPU de 6 núcleos", "8 GB de RAM"}, LimitedBy: "RAM", Estimated: true},
		Rubric:  sampleRubric(),
		Quality: model.QualityResult{Score: "desequilibrado", Balance: []string{"CPU sobra para 8 GB"}, NotRated: []string{"temperaturas", "estado de la fuente"}},
		OS: []model.OSResult{
			{OS: "Windows 11 24H2", Level: model.OSMeetsOfficial, Reasons: []string{"TPM 2.0 y CPU soportada"}, Source: "Microsoft, 2026-10"},
			{OS: "Ubuntu 24.04 LTS", Level: model.OSUnknown, Verify: []string{"Wi-Fi", "suspensión"}},
		},
		AI: []model.AIResult{{Task: "chat", Model: "Llama 3.1 8B Q4_K_M", NeededGB: 6.2, Fit: model.AIFitsRAMOnly, Backend: "CPU", Notes: []string{"Lento: ~2-4 tokens/s estimados"}}},
		Recommendation: model.Recommendation{
			Decision: model.DecUpgrade, Headline: "Suma 8 GB de RAM y programa sin ahogos", Reason: "La RAM limita tu uso prioritario.",
			Confidence: "media", WouldChangeIf: "la placa no admite más módulos", Primary: &opts[1],
			EstimatedCLP: 150000, CostComplete: false,
			Scenarios: []model.Scenario{
				{Kind: model.DecKeep, Title: "Dejarlo como está", TotalCLP: 0, TotalComplete: true, WithinBudget: true, Available: true, RemainingLimits: []string{"Programación con esperas"}},
				{Kind: model.DecUpgrade, Title: "RAM 16GB", Items: []model.LineItem{{Description: "RAM 16GB", Offer: ram, CostCLP: 38990, CostKnown: true}, {Description: "Despacho", CostKnown: false}},
					TotalCLP: 38990, MissingCosts: []string{"despacho desconocido"}, WithinBudget: true, Available: true, Covers: []string{"Programación fluida"}, Compat: &opts[1].Compat},
				{Kind: model.DecReplace, Title: "Equipo nuevo", Available: false, TotalCLP: 0},
			},
			Options: opts,
			Pending: []model.PendingCheck{{Question: "¿Tu placa tiene ranuras DIMM libres?", Why: "El escáner ve 4 posiciones, pero no si están soldadas.", Blocks: "comprar un kit 2x8 que no quepa"}},
		},
		OfferSources: []string{"demo: testdata/offers/DEMO-ofertas.csv"},
		Diff:         &model.InventoryDiff{Changes: []model.DiffChange{{Field: "memory.total_gb", Before: "8", After: "16"}}},
	}
}

func render(t *testing.T, r *model.Report, opt Options) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteHTML(&buf, r, opt); err != nil {
		t.Fatalf("WriteHTML: %v", err)
	}
	return buf.String()
}

func TestCLP(t *testing.T) {
	for in, want := range map[int64]string{0: "$0", 999: "$999", 1000: "$1.000", 150000: "$150.000", 1234567: "$1.234.567", -5000: "-$5.000"} {
		if got := clp(in); got != want {
			t.Errorf("clp(%d) = %q, want %q", in, got, want)
		}
	}
	if got := fmtNum(3.9); got != "3,9" {
		t.Errorf("fmtNum(3.9) = %q", got)
	}
}

func TestSinReferenciasExternas(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	for _, bad := range []string{"@import", "url(http", "url(//", `src="http`, `src="//`} {
		if strings.Contains(strings.ToLower(h), bad) {
			t.Errorf("el HTML contiene una referencia externa: %q", bad)
		}
	}
	re := regexp.MustCompile(`(?i)href="((?:https?:)?//[^"]*)"`)
	for _, m := range re.FindAllStringSubmatch(h, -1) {
		if m[1] != urlOferta {
			t.Errorf("href externo no permitido (sólo URLs de ofertas): %s", m[1])
		}
	}
	if !strings.Contains(h, `href="`+urlOferta+`"`) {
		t.Error("falta el enlace a la URL de la oferta")
	}
	if strings.Contains(h, "<link") {
		t.Error("el HTML no debe usar <link>")
	}
}

func TestPrimeraPantallaAntesDelInventario(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	inv := strings.Index(h, `id="inventario"`)
	if inv < 0 {
		t.Fatal("falta la sección de inventario")
	}
	prev := -1
	for _, id := range []string{"uso-elegido", "recomendacion", "costo", "verificar"} {
		i := strings.Index(h, `id="`+id+`"`)
		if i < 0 || i > inv {
			t.Errorf("%s debe aparecer antes del inventario (pos %d, inventario %d)", id, i, inv)
		}
		if i <= prev {
			t.Errorf("%s fuera de orden", id)
		}
		prev = i
	}
	for _, want := range []string{"Mejora una pieza", "Suma 8 GB de RAM", "Confianza", "la placa no admite más módulos",
		"$150.000", "Costo incompleto: despacho desconocido", "Precio por transferencia", "(con otros medios: $41.990)",
		"¿Tu placa tiene ranuras DIMM libres?", "★ prioritario", "Estudio y programación"} {
		if i := strings.Index(h, want); i < 0 || i > inv {
			t.Errorf("la primera pantalla no muestra %q antes del inventario", want)
		}
	}
}

func TestBannersYAvisos(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	for _, want := range []string{
		"Datos de demostración: estos precios no son de mercado",
		"Rendimiento estimado, no medido en este equipo",
		"no un escaneo real",
		"Se omitieron el número de serie",
		"Consulta antigua", "sin stock", "stock sin confirmar",
	} {
		if !strings.Contains(h, want) {
			t.Errorf("falta %q", want)
		}
	}
	r := sampleReport()
	r.DemoData, r.PerfMeasured = false, true
	h = render(t, r, Options{})
	if strings.Contains(h, "estos precios no son de mercado") || strings.Contains(h, "Rendimiento estimado, no medido") {
		t.Error("banners presentes sin corresponder")
	}
}

func TestEscapado(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	if strings.Contains(h, "<script>alert") {
		t.Fatal("el modelo de la oferta se insertó sin escapar")
	}
	if !strings.Contains(h, "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;") {
		t.Error("no se encontró el texto escapado del modelo de la oferta")
	}
	if strings.Contains(h, "OptiPlex 7080 <b>") {
		t.Error("dato de inventario sin escapar")
	}
	if n := strings.Count(h, "<script"); n != 1 {
		t.Errorf("se esperaba un único <script> (el propio), hay %d", n)
	}
}

func TestCuatroEstadosDeCompatibilidad(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	for _, want := range []string{"c-compatible", "c-condicional", "c-incompatible", "c-info-insuficiente",
		"> Compatible<", "> Condicional<", "> Incompatible<", "> Falta información<"} {
		if !strings.Contains(h, want) {
			t.Errorf("falta %q", want)
		}
	}
	// Ordenadas por rank aunque vengan desordenadas.
	if strings.Index(h, `id="comp-1"`) > strings.Index(h, `id="comp-2"`) {
		t.Error("las opciones no están ordenadas por rank")
	}
	for _, p := range []string{"p-detectado", "p-inferido", "p-usuario", "p-desconocido"} {
		if !strings.Contains(h, p) {
			t.Errorf("falta procedencia %s", p)
		}
	}
}

func TestVRAMSeparada(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	if !strings.Contains(h, "<th scope=\"row\">VRAM dedicada</th><td>0,1 GB</td>") {
		t.Error("fila de VRAM dedicada ausente o mal formateada")
	}
	if !strings.Contains(h, "Memoria compartida (RAM del sistema, no es VRAM)</th><td>3,9 GB</td>") {
		t.Error("fila de memoria compartida ausente")
	}
	if strings.Contains(h, "4 GB") {
		t.Error("parece que se sumó VRAM dedicada y compartida")
	}
}

func TestEscalaYRubrica(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	rub := h[strings.Index(h, `id="rubrica"`):]
	for _, n := range apodos {
		if !strings.Contains(rub, ">"+n+"<") {
			t.Errorf("falta el apodo exacto %q en la rúbrica", n)
		}
	}
	if !strings.Contains(h, `aria-current="true"><span class="cara" aria-hidden="true"></span><span class="n">4</span>`) {
		t.Error("el nivel 4 no está marcado como actual")
	}
	if strings.Contains(h, "Sin clasificar") {
		t.Error("no debería decir «Sin clasificar»")
	}

	r := sampleReport()
	r.Tier = model.TierResult{RubricVersion: "2026.12-1", Unclassified: true, Missing: []string{"cantidad de RAM"}}
	h = render(t, r, Options{})
	if !strings.Contains(h, "Sin clasificar") || !strings.Contains(h, `class="escala inactiva"`) {
		t.Error("falta «Sin clasificar» fuera de la escala")
	}
	if strings.Contains(h, `aria-current="true"`) {
		t.Error("un equipo sin clasificar no debe marcar nivel en la escala")
	}
}

func TestOcultarApodos(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	if !strings.Contains(h, `<body class="" data-ocultar-apodos="false">`) {
		t.Error("por defecto los apodos deben verse")
	}
	h = render(t, sampleReport(), Options{HideNicknames: true})
	if !strings.Contains(h, `<body class="sin-apodos" data-ocultar-apodos="true">`) {
		t.Error("HideNicknames debe ocultar los apodos sin depender de JS")
	}
	if !strings.Contains(h, "localStorage") {
		t.Error("el interruptor debe persistir en localStorage")
	}
}

func TestInformeVacioNoFalla(t *testing.T) {
	h := render(t, &model.Report{}, Options{})
	for _, want := range []string{"Sin recomendación", "$0", "No hay opciones de compra"} {
		if !strings.Contains(h, want) {
			t.Errorf("falta %q en informe vacío", want)
		}
	}
	if err := WriteHTML(&bytes.Buffer{}, nil, Options{}); err == nil {
		t.Error("un informe nulo debe dar error")
	}
}

func TestIlustraciones(t *testing.T) {
	for l := 1; l <= 10; l++ {
		if iconoNivel(l) == "" {
			t.Errorf("falta ilustración del nivel %d", l)
		}
	}
	for _, d := range []model.Decision{model.DecKeep, model.DecUpgrade, model.DecReplace, model.DecWaitVerify, model.DecSaveMoney} {
		if iconoDecision(d) == "" {
			t.Errorf("falta ilustración de la decisión %s", d)
		}
	}
	for _, s := range append(func() (o []string) {
		for _, v := range nivelSVG {
			o = append(o, v)
		}
		for _, v := range decisionSVG {
			o = append(o, v)
		}
		return
	}(), svgOpen) {
		if strings.Contains(s, "http") || strings.Contains(s, "href") || strings.Contains(s, "<image") {
			t.Errorf("ilustración con referencia externa: %.60s", s)
		}
	}
	h := render(t, sampleReport(), Options{})
	if !strings.Contains(h, `<span class="ico-decision"><svg class="ico"`) || strings.Count(h, `class="apodo ico-nivel"`) != 10 {
		t.Error("las ilustraciones no aparecen en el informe")
	}
}

// cssSinMedia devuelve el CSS del informe sin los bloques @media.
func cssSinMedia(t *testing.T, h string) string {
	t.Helper()
	i, j := strings.Index(h, "<style>"), strings.Index(h, "</style>")
	if i < 0 || j < i {
		t.Fatal("no hay <style>")
	}
	css := h[i:j]
	var b strings.Builder
	for {
		k := strings.Index(css, "@media")
		if k < 0 {
			b.WriteString(css)
			break
		}
		b.WriteString(css[:k])
		depth, n := 0, k
		for ; n < len(css); n++ {
			if css[n] == '{' {
				depth++
			} else if css[n] == '}' {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		css = css[n+1:]
	}
	return b.String()
}

// En pantallas de 320 px nada debe exigir más ancho que la pantalla.
func TestCSSMovilSinAnchosFijos(t *testing.T) {
	css := cssSinMedia(t, render(t, sampleReport(), Options{}))
	re := regexp.MustCompile(`(?:^|[;{\s])(?:min-width|width|flex-basis)\s*:\s*(\d+)px|minmax\(\s*(\d+)px`)
	for _, m := range re.FindAllStringSubmatch(css, -1) {
		v := m[1] + m[2]
		if n, _ := strconv.Atoi(v); n > 320 {
			t.Errorf("ancho fijo de %spx fuera de @media: %q", v, m[0])
		}
	}
	// Una pista «1fr» suelta no baja de su contenido mínimo: usar minmax(0,1fr) o min(…,100%).
	for _, m := range regexp.MustCompile(`grid-template-columns:[^;}]*`).FindAllString(css, -1) {
		if regexp.MustCompile(`(^|[\s:])1fr`).MatchString(m) {
			t.Errorf("pista 1fr sin minmax(0,…): %q", m)
		}
	}
	if !strings.Contains(css, "overflow-wrap:anywhere") {
		t.Error("falta overflow-wrap:anywhere para textos largos")
	}
	if !strings.Contains(render(t, sampleReport(), Options{}), `name="viewport" content="width=device-width, initial-scale=1"`) {
		t.Error("falta meta viewport")
	}
}

// visibleText quita <style>, <script> y etiquetas HTML para revisar el texto que lee el usuario.
func visibleText(h string) string {
	h = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`).ReplaceAllString(h, " ")
	h = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`).ReplaceAllString(h, " ")
	h = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(h, " ")
	return strings.Join(strings.Fields(h), " ")
}

func TestSinIdentificadoresCrudos(t *testing.T) {
	r := sampleReport()
	r.Profiles[2].Fit = model.Fit(model.AIOffload)
	r.AI = []model.AIResult{{
		Task: "ia-chat", Model: "Llama 3.1 8B", NeededGB: 5.4, Fit: model.AIOffload, Backend: "CUDA",
		Notes: []string{"Measured=false: estimación sin benchmark"},
	}}
	r.Quality.FitForUse = []string{"ia-chat: ✗ VRAM insuficiente", "Gaming gaming-1080p: ✗ GPU insuficiente"}
	r.Recommendation.Reason = "Recurso limitante hoy: ram (8 GB)."
	r.Recommendation.WouldChangeIf = "Cambiaría si cargas una cotización de gpu compatible."
	r.Tier.LimitedBy = "ram"

	txt := visibleText(render(t, r, Options{}))
	for _, raw := range []string{
		"cumple-con-limites", "info-insuficiente", "descarga-parcial-a-ram",
		"cabe-en-vram", "solo-cpu-ram", "no-cumple", "sin-datos",
		"guarda-la-plata", "esperar-y-verificar", "sin-stock",
		"ia-chat", "gaming-1080p", "Measured=false",
		"ram.form_factor", "memory.form_factor", "manual.psu_watts", "gpu.psu_watts",
	} {
		if strings.Contains(txt, raw) {
			t.Errorf("el texto visible contiene el identificador crudo %q", raw)
		}
	}
	for _, bare := range []string{`\bram\b`, `\bgpu\b`, `\bvram\b`, `\bpsu\b`} {
		if regexp.MustCompile(bare).MatchString(txt) {
			t.Errorf("el texto visible contiene un recurso crudo en minúscula (%s)", bare)
		}
	}
	for _, want := range []string{
		"Descarga parcial a RAM", "Chat (LLM)", "Memoria RAM", "Memoria de video (VRAM)",
		"Formato de memoria RAM", "Formato de RAM del equipo", "Computador de escritorio",
		"Juegos 1080p:", "IA local (chat):", "Estimación:",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta la etiqueta humana %q en el texto visible", want)
		}
	}
}

func TestGuardaLaPlataYEsperarYVerificar(t *testing.T) {
	// Caso «guarda la plata» ($0)
	rSave := sampleReport()
	rSave.Recommendation = model.Recommendation{
		Decision:      model.DecSaveMoney,
		Headline:      "Guarda la plata: tu PC ya cumple para Ofimática y videollamadas",
		Reason:        "La tarea prioritaria ya funciona bien.",
		Confidence:    "media",
		WouldChangeIf: "Si cambia el uso prioritario.",
		EstimatedCLP:  0,
		CostComplete:  true,
		Scenarios: []model.Scenario{
			{Kind: model.DecKeep, Title: "Mantener el PC como está", TotalCLP: 0, TotalComplete: true, WithinBudget: true, Available: true},
			{Kind: model.DecUpgrade, Title: "Mejorar una pieza", Available: false},
			{Kind: model.DecReplace, Title: "Cambiar de equipo", Available: false},
		},
	}
	hSave := render(t, rSave, Options{})
	for _, want := range []string{
		`rec-guarda-la-plata`, "Guarda la plata", "No necesitas comprar ahora",
		"Tu PC ya cumple para Ofimática y videollamadas",
		"Sin gasto recomendado por ahora.",
		"conservas intacto tu presupuesto de $150.000",
		"el recomendado (guarda la plata)",
		"Sin cotización disponible",
	} {
		if !strings.Contains(hSave, want) {
			t.Errorf("guarda-la-plata: falta %q", want)
		}
	}
	if strings.Contains(hSave, "Guarda la plata: tu PC") {
		t.Error("guarda-la-plata: el titular repite el prefijo de la decisión")
	}

	// Caso «esperar y verificar» con oferta + fuente arrastrada
	gpuOffer := offer("g1", "NVIDIA GeForce RTX 3060 12GB", model.PartGPU, 289990, 309990, i64(5990), "disponible", false)
	rWait := sampleReport()
	rWait.Request.BudgetCLP = 400000
	rWait.Recommendation = model.Recommendation{
		Decision:      model.DecWaitVerify,
		Headline:      "Esperar y verificar antes de comprar NVIDIA GeForce RTX 3060 12GB",
		Reason:        "Falta confirmar compatibilidad física y de fuente.",
		Confidence:    "baja",
		WouldChangeIf: "Cambiaría si la fuente no tiene conector de 8 pines.",
		Primary: &model.Option{
			Rank: 1, Kind: model.PartGPU, Title: "NVIDIA GeForce RTX 3060 12GB", Offer: gpuOffer,
			TotalCLP: 354960, TotalComplete: false, WithinBudget: true,
			Compat: model.CompatResult{Status: model.CompatInsufficient},
		},
		EstimatedCLP: 354960,
		CostComplete: false,
		Scenarios: []model.Scenario{
			{Kind: model.DecKeep, Title: "Mantener", Available: true, TotalComplete: true, WithinBudget: true},
			{
				Kind: model.DecUpgrade, Title: "Mejorar con RTX 3060", Available: true, TotalCLP: 354960, TotalComplete: false, WithinBudget: true,
				MissingCosts: []string{"psu (GPU requiere conector 8pin)"},
				Items: []model.LineItem{
					{Description: "NVIDIA GeForce RTX 3060 12GB", CostCLP: 295980, CostKnown: true},
					{Description: "Fuente 650W", CostCLP: 58980, CostKnown: true},
				},
			},
		},
	}
	hWait := render(t, rWait, Options{})
	for _, want := range []string{
		`rec-esperar-y-verificar`, "Espera y verifica", "Alto: confirma antes de gastar",
		"$354.960", "fuente de poder (GPU requiere conector 8pin)",
		"NVIDIA GeForce RTX 3060 12GB: <strong>$295.980</strong>",
		"Fuente 650W: <strong>$58.980</strong>",
	} {
		if !strings.Contains(hWait, want) {
			t.Errorf("esperar-y-verificar (con oferta): falta %q", want)
		}
	}

	// Caso «esperar y verificar» sin oferta (continuidad operativa)
	rLab := sampleReport()
	rLab.Request.BudgetCLP = 300000
	rLab.Recommendation = model.Recommendation{
		Decision:     model.DecWaitVerify,
		Headline:     "Esperar y verificar: la continuidad operativa es prioritaria",
		EstimatedCLP: 0,
		CostComplete: false,
	}
	hLab := render(t, rLab, Options{})
	for _, want := range []string{
		"La continuidad operativa es prioritaria",
		"Aún sin compra recomendada",
		"depende de las verificaciones pendientes",
		"Sin compra cotizada todavía",
	} {
		if !strings.Contains(hLab, want) {
			t.Errorf("esperar-y-verificar (continuidad): falta %q", want)
		}
	}
	if strings.Contains(hLab, "quedan $300.000") {
		t.Error("esperar-y-verificar sin compra no debe afirmar «quedan $300.000»")
	}
}

func TestEscenarioParcialYDespachoSinDuplicar(t *testing.T) {
	r := sampleReport()
	r.Recommendation.Scenarios[1].Items = []model.LineItem{
		{Description: "Kingston Fury 16GB", Offer: r.Recommendation.Primary.Offer, CostCLP: 29990, CostKnown: false},
	}
	r.Recommendation.Scenarios[1].MissingCosts = []string{"despacho de Kingston Fury 16GB (Tienda Demo B)"}
	h := render(t, r, Options{})

	if !strings.Contains(h, `<strong>$29.990</strong> <span class="incompleto">parcial</span>`) {
		t.Error("un ítem con precio parcial debe mostrar su monto y etiqueta «parcial», no «costo desconocido»")
	}
	if strings.Contains(h, "despacho desconocido, despacho de Kingston") {
		t.Error("no se debe duplicar «despacho desconocido» si ya existe el detalle específico de despacho")
	}
	// El escenario «cambiar» tiene Available=false: no debe mostrar «✕ No cabe en el presupuesto»
	escCambiar := h[strings.Index(h, `id="esc-cambiar"`):strings.Index(h, `id="opciones"`)]
	if strings.Contains(escCambiar, "No cabe en el presupuesto") {
		t.Error("un escenario sin ofertas disponibles no debe marcar «No cabe en el presupuesto»")
	}
	if !strings.Contains(escCambiar, "Sin cotización disponible") {
		t.Error("falta «Sin cotización disponible» en escenario no disponible")
	}
}

// TestRenderJSON renderiza un informe JSON real (QLF_REPORT_JSON) a QLF_REPORT_HTML.
// Se omite si no están definidas: sirve para revisar el diseño sin la CLI.
func TestRenderJSON(t *testing.T) {
	in, out := os.Getenv("QLF_REPORT_JSON"), os.Getenv("QLF_REPORT_HTML")
	if in == "" || out == "" {
		t.Skip("define QLF_REPORT_JSON y QLF_REPORT_HTML")
	}
	b, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	var r model.Report
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte(render(t, &r, Options{})), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestMuestra escribe out/muestra-reporte.html en la raíz del repositorio.
func TestMuestra(t *testing.T) {
	h := render(t, sampleReport(), Options{})
	dir := filepath.Join("..", "..", "out")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "muestra-reporte.html")
	if err := os.WriteFile(p, []byte(h), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("muestra escrita en %s (%d bytes)", p, len(h))
}
