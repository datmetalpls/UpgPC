package report

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"quelefalta/internal/model"
)

//go:embed reporte.gohtml
var reportTemplate string

var tmpl = template.Must(template.New("reporte").Funcs(funcs).Parse(reportTemplate))

// view es lo que recibe la plantilla: el Report tal cual más datos ya calculados.
type view struct {
	R               *model.Report
	HideNicknames   bool
	PriorityLabel   string
	Profiles        []profileChip
	MissingCosts    []string
	BudgetNote      string
	CostItems       []model.LineItem
	PrimaryOffer    *model.Offer
	PriceIsTransfer bool
	OtherPrice      int64
	Options         []model.Option
	Inventory       []invGroup
	Providers       []model.ProviderStatus
	Metrics         *model.ScanMetrics
	Tier            model.TierResult
	TierCells       []tierCell
}

type profileChip struct {
	ID       model.ProfileID
	Label    string
	Priority bool
}

type tierCell struct {
	Level    int
	Nickname string
	Active   bool
}

type fact struct {
	Label string
	Value string
	P     model.Provenance
	Src   string
}

type invGroup struct {
	ID    string
	Title string
	Note  string
	Rows  []fact
}

func writeHTML(w io.Writer, r *model.Report, opt Options) error {
	if r == nil {
		return fmt.Errorf("report: informe nulo")
	}
	return tmpl.Execute(w, buildView(r, opt))
}

func buildView(r *model.Report, opt Options) view {
	v := view{R: r, HideNicknames: opt.HideNicknames, Tier: r.Tier}

	v.PriorityLabel = profileLabel(r.Request.Priority, r.Profiles)
	for _, p := range r.Request.Profiles {
		v.Profiles = append(v.Profiles, profileChip{ID: p, Label: profileLabel(p, r.Profiles), Priority: p == r.Request.Priority})
	}

	rec := r.Recommendation
	if rec.Primary != nil && rec.Primary.Offer != nil {
		o := rec.Primary.Offer
		v.PrimaryOffer = o
		_, v.PriceIsTransfer = o.BestPrice()
		if v.PriceIsTransfer && o.PriceOtherCLP > 0 && o.PriceOtherCLP != o.PriceTransferCLP {
			v.OtherPrice = o.PriceOtherCLP
		}
	}
	v.MissingCosts = missingCosts(rec)
	if sc := activeScenario(rec); sc != nil && len(sc.Items) > 1 {
		v.CostItems = sc.Items
	}
	if b := r.Request.BudgetCLP; b > 0 {
		switch {
		case (rec.Decision == model.DecSaveMoney || rec.Decision == model.DecKeep) && rec.EstimatedCLP == 0:
			v.BudgetNote = "No gastas nada ahora: conservas intacto tu presupuesto de " + clp(b) + "."
		case rec.Decision == model.DecWaitVerify && rec.EstimatedCLP == 0 && !rec.CostComplete:
			v.BudgetNote = "Sin compra cotizada todavía: tu presupuesto de " + clp(b) + " queda disponible hasta completar las verificaciones."
		default:
			switch d := b - rec.EstimatedCLP; {
			case d >= 0:
				v.BudgetNote = "Cabe en tu presupuesto de " + clp(b) + ": quedan " + clp(d) + "."
			default:
				v.BudgetNote = "Excede tu presupuesto de " + clp(b) + " en " + clp(-d) + "."
			}
			if !rec.CostComplete {
				v.BudgetNote += " Ojo: el costo aún está incompleto."
			}
		}
	}

	v.Options = append([]model.Option(nil), rec.Options...)
	sort.SliceStable(v.Options, func(i, j int) bool { return v.Options[i].Rank < v.Options[j].Rank })

	for i := 1; i <= 10; i++ {
		c := tierCell{Level: i, Active: !r.Tier.Unclassified && r.Tier.Level == i}
		for _, t := range r.Rubric {
			if t.Level == i {
				c.Nickname = t.Nickname
			}
		}
		v.TierCells = append(v.TierCells, c)
	}

	v.Inventory = inventoryGroups(&r.Inventory, r.Redacted)
	v.Providers = r.Inventory.Scanner.Providers
	v.Metrics = r.Inventory.Scanner.Metrics
	return v
}

// activeScenario devuelve el escenario asociado a la recomendación principal.
func activeScenario(rec model.Recommendation) *model.Scenario {
	want := rec.Decision
	switch rec.Decision {
	case model.DecSaveMoney:
		want = model.DecKeep
	case model.DecWaitVerify:
		if rec.Primary != nil {
			want = model.DecUpgrade
		} else {
			return nil
		}
	}
	for i := range rec.Scenarios {
		if rec.Scenarios[i].Kind == want {
			return &rec.Scenarios[i]
		}
	}
	return nil
}

// scenarioRecommended indica si una tarjeta de escenario corresponde al camino recomendado.
func scenarioRecommended(rec model.Recommendation, sc model.Scenario) bool {
	if sc.Kind == rec.Decision {
		return true
	}
	return rec.Decision == model.DecSaveMoney && sc.Kind == model.DecKeep
}

// missingCosts junta lo que falta para que el costo estimado sea completo.
func missingCosts(rec model.Recommendation) []string {
	var out []string
	seen := map[string]bool{}
	hasShipping := false
	add := func(s string) {
		s = strings.TrimSpace(humanText(s))
		low := strings.ToLower(s)
		if s != "" && !seen[low] {
			seen[low] = true
			if strings.Contains(low, "despacho") {
				hasShipping = true
			}
			out = append(out, s)
		}
	}
	if sc := activeScenario(rec); sc != nil {
		for _, m := range sc.MissingCosts {
			add(m)
		}
	}
	if rec.Primary != nil && rec.Primary.Offer != nil && rec.Primary.Offer.ShippingCLP == nil && !hasShipping {
		add("despacho desconocido")
	}
	if !rec.CostComplete && len(out) == 0 {
		if rec.Decision == model.DecWaitVerify && rec.Primary == nil {
			add("depende de las verificaciones pendientes")
		} else {
			add("faltan costos por confirmar")
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Inventario estilo CPU-Z
// ---------------------------------------------------------------------------

func fs(label string, s model.Str) fact {
	f := fact{Label: label, P: prov(s.P), Src: s.Src}
	if s.Known() {
		f.Value = s.V
	} else {
		f.P = model.Unknown
	}
	return f
}

func fsMapped(label string, s model.Str, fn func(string) string) fact {
	f := fs(label, s)
	if f.Value != "" {
		f.Value = fn(f.Value)
	}
	return f
}

func fn(label string, n model.Num, unit string) fact {
	f := fact{Label: label, P: prov(n.P), Src: n.Src}
	if n.Known() {
		f.Value = fmtNum(n.V)
		if unit != "" {
			f.Value += " " + unit
		}
	} else {
		f.P = model.Unknown
	}
	return f
}

func fb(label string, b model.Bool) fact {
	f := fact{Label: label, P: prov(b.P), Src: b.Src}
	if b.Known() {
		f.Value = "no"
		if b.V {
			f.Value = "sí"
		}
	} else {
		f.P = model.Unknown
	}
	return f
}

// toProv acepta model.Provenance o string (la leyenda usa literales).
func toProv(p any) model.Provenance {
	switch x := p.(type) {
	case model.Provenance:
		return prov(x)
	case string:
		return prov(model.Provenance(x))
	}
	return model.Unknown
}

func prov(p model.Provenance) model.Provenance {
	if p == "" {
		return model.Unknown
	}
	return p
}

func inventoryGroups(inv *model.Inventory, redacted bool) []invGroup {
	var gs []invGroup
	m := inv.Machine
	eq := invGroup{ID: "inv-equipo", Title: "Equipo", Rows: []fact{
		fsMapped("Tipo", m.Type, machineTypeLabel), fs("Fabricante", m.Manufacturer), fs("Modelo", m.Model),
		fs("SKU", m.SKU), fs("Familia", m.Family), fb("Equipo de marca (OEM)", m.OEM),
	}}
	if redacted {
		eq.Note = "Se omitieron el número de serie, el nombre del equipo y el usuario."
	} else {
		for _, f := range []fact{fs("Número de serie", m.Serial), fs("Nombre del equipo", m.Hostname), fs("Usuario", m.User)} {
			if f.Value != "" {
				eq.Rows = append(eq.Rows, f)
			}
		}
	}
	gs = append(gs, eq)

	c := inv.CPU
	gs = append(gs, invGroup{ID: "inv-cpu", Title: "Procesador", Rows: []fact{
		fs("Nombre", c.Name), fs("Fabricante", c.Vendor), fn("Núcleos", c.Cores, ""),
		fn("Hilos", c.Threads, ""), fn("Frecuencia base", c.BaseMHz, "MHz"), fs("Socket", c.Socket),
		fs("Arquitectura", c.Arch), fb("NPU", c.HasNPU),
	}})

	b := inv.Board
	gs = append(gs, invGroup{ID: "inv-placa", Title: "Placa madre y BIOS", Rows: []fact{
		fs("Fabricante", b.Manufacturer), fs("Modelo", b.Product), fs("Revisión", b.Revision),
		fs("Chipset", b.Chipset), fs("BIOS: fabricante", b.BIOSVendor), fs("BIOS: versión", b.BIOSVersion),
		fs("BIOS: fecha", b.BIOSDate),
	}})

	fw := inv.Firmware
	gs = append(gs, invGroup{ID: "inv-firmware", Title: "Firmware y seguridad", Rows: []fact{
		fs("Modo de arranque", fw.BootMode), fb("Arranque seguro", fw.SecureBoot),
		fb("TPM presente", fw.TPMPresent), fs("Versión TPM", fw.TPMVersion),
	}})

	mem := inv.Memory
	gs = append(gs, invGroup{ID: "inv-memoria", Title: "Memoria RAM", Rows: []fact{
		fn("Total", mem.TotalGB, "GB"), fs("Tipo", mem.Type), fs("Formato", mem.FormFactor),
		fn("Ranuras totales", mem.SlotsTotal, ""), fn("Ranuras usadas", mem.SlotsUsed, ""),
		fn("Capacidad máxima (SMBIOS)", mem.MaxCapacityGB, "GB"),
	}})
	for i, mo := range mem.Modules {
		name := mo.Slot.V
		if name == "" {
			name = strconv.Itoa(i + 1)
		}
		gs = append(gs, invGroup{ID: fmt.Sprintf("inv-modulo-%d", i+1), Title: "Módulo " + name, Rows: []fact{
			fs("Ranura", mo.Slot), fn("Capacidad", mo.CapacityGB, "GB"), fn("Velocidad", mo.SpeedMTs, "MT/s"),
			fs("Tipo", mo.Type), fs("Formato", mo.FormFactor), fs("Fabricante", mo.Manufacturer),
			fs("Número de parte", mo.PartNumber), fb("Soldado", mo.Soldered),
		}})
	}

	for i, g := range inv.GPUs {
		title := "Gráfica"
		if len(inv.GPUs) > 1 {
			title = fmt.Sprintf("Gráfica %d", i+1)
		}
		gs = append(gs, invGroup{ID: fmt.Sprintf("inv-gpu-%d", i+1), Title: title,
			Note: "La VRAM dedicada y la memoria compartida se muestran por separado y nunca se suman.",
			Rows: []fact{
				fs("Nombre", g.Name), fs("Fabricante", g.Vendor), fs("Tipo", g.Kind),
				fn("VRAM dedicada", g.DedicatedVRAMGB, "GB"),
				fn("Memoria compartida (RAM del sistema, no es VRAM)", g.SharedMemoryGB, "GB"),
				fs("Driver", g.Driver),
			}})
	}

	for i, d := range inv.Storage {
		gs = append(gs, invGroup{ID: fmt.Sprintf("inv-disco-%d", i+1), Title: fmt.Sprintf("Disco %d", i+1), Rows: []fact{
			fs("Modelo", d.Model), fn("Capacidad", d.SizeGB, "GB"), fs("Tipo", d.MediaType),
			fs("Bus", d.Bus), fs("Formato", d.FormFactor), fb("Contiene el sistema", d.System),
		}})
	}

	o := inv.OS
	gs = append(gs, invGroup{ID: "inv-so", Title: "Sistema operativo", Rows: []fact{
		fs("Nombre", o.Name), fs("Versión", o.Version), fs("Compilación", o.Build),
		fs("Arquitectura", o.Arch), fsMapped("Familia", o.Family, osFamilyLabel),
	}})

	if bt := inv.Battery; bt != nil {
		gs = append(gs, invGroup{ID: "inv-bateria", Title: "Batería", Rows: []fact{
			fb("Presente", bt.Present), fn("Capacidad de diseño", bt.DesignWh, "Wh"),
			fn("Carga completa actual", bt.FullWh, "Wh"), fn("Salud", bt.HealthPct, "%"), fs("Estado", bt.Status),
		}})
	}

	mn := inv.Manual
	man := invGroup{ID: "inv-manual", Title: "Datos de inspección física",
		Note: "El escáner no puede ver estos datos: se completan a mano (quelefalta manual).",
		Rows: []fact{
			fs("Fuente: modelo", mn.PSUModel), fn("Fuente: potencia", mn.PSUWatts, "W"),
			fb("Fuente propietaria (OEM)", mn.PSUProprietary), fn("Conectores PCIe 8 pines libres", mn.PCIe8Pin, ""),
			fn("Conectores PCIe 6 pines libres", mn.PCIe6Pin, ""), fb("Conector 12VHPWR", mn.Has12VHPWR),
			fn("Largo máximo de GPU", mn.CaseGPUMaxLengthMM, "mm"), fn("Grosor máximo de GPU", mn.CaseGPUMaxSlots, "ranuras"),
			fb("Sólo perfil bajo", mn.LowProfileOnly), fn("Altura máxima de disipador", mn.CoolerMaxHeightMM, "mm"),
			fn("TDP del disipador", mn.CoolerTDPW, "W"), fn("Ranuras RAM libres", mn.FreeRAMSlots, ""),
			fn("RAM máxima de la placa", mn.BoardMaxRAMGB, "GB"), fn("Puertos SATA libres", mn.FreeSATAPorts, ""),
			fs("Evidencia del modelo exacto", mn.ModelEvidence),
		}}
	for _, s := range mn.M2Slots {
		val := fmt.Sprintf("llave %s, %s", orDash(s.Key), strings.Join(s.Protocols, "/"))
		if len(s.Protocols) == 0 {
			val = fmt.Sprintf("llave %s, protocolo desconocido", orDash(s.Key))
		}
		if s.MaxLength > 0 {
			val += fmt.Sprintf(", hasta %d", s.MaxLength)
		}
		if s.PCIeGen > 0 {
			val += fmt.Sprintf(", PCIe %d.0", s.PCIeGen)
		}
		if s.Free {
			val += ", libre"
		} else {
			val += ", ocupada"
		}
		man.Rows = append(man.Rows, fact{Label: "Ranura M.2 " + s.Name, Value: val, P: prov(s.Prov)})
	}
	gs = append(gs, man)
	return gs
}

func orDash(s string) string {
	if s == "" {
		return "?"
	}
	return s
}

// ---------------------------------------------------------------------------
// Funciones de la plantilla
// ---------------------------------------------------------------------------

var funcs = template.FuncMap{
	"clp":                 clp,
	"shipping":            shipping,
	"num":                 fmtNum,
	"gb":                  func(v float64) string { return fmtNum(v) + " GB" },
	"decision":            decisionLabel,
	"decisionCue":         decisionCue,
	"cleanHeadline":       cleanHeadline,
	"cleanWouldChangeIf":  cleanWouldChangeIf,
	"scenarioRecommended": scenarioRecommended,
	"sameOfferTitle":      sameOfferTitle,
	"compatLabel":         compatLabel,
	"compatIcon":          compatIcon,
	"provLabel":           func(p any) string { return provLabel(toProv(p)) },
	"provIcon":            func(p any) string { return provIcon(toProv(p)) },
	"prov":                toProv,
	"fitLabel":            fitLabel,
	"fitIcon":             fitIcon,
	"aiFitLabel":          aiFitLabel,
	"aiFitIcon":           aiFitIcon,
	"aiTaskLabel":         aiTaskLabel,
	"partLabel":           partLabel,
	"resourceLabel":       resourceLabel,
	"ruleLabel":           ruleLabel,
	"fieldLabel":          fieldLabel,
	"depKindLabel":        depKindLabel,
	"conditionLabel":      conditionLabel,
	"humanText":           humanText,
	"stockLabel":          stockLabel,
	"impactLabel":         impactLabel,
	"confLabel":           confLabel,
	"qualityLabel":        qualityLabel,
	"osCell":              osCell,
	"when":                when,
	"join":                strings.Join,
	"iconoNivel":          iconoNivel,
	"iconoDecision":       iconoDecision,
	"ms": func(v int64) string {
		if v >= 1000 {
			return fmtNum(math.Round(float64(v)/100)/10) + " s"
		}
		return strconv.FormatInt(v, 10) + " ms"
	},
	"mb": func(v float64) string { return fmtNum(math.Round(v*10)/10) + " MB" },
}

// clp formatea pesos chilenos: 150000 -> "$150.000".
func clp(v int64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := strconv.FormatInt(v, 10)
	s = groupThousands(s)
	if neg {
		return "-$" + s
	}
	return "$" + s
}

func groupThousands(s string) string {
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
	}
	for i := pre; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// fmtNum usa coma decimal y punto de miles (es-CL).
func fmtNum(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		n := int64(v)
		if n < 0 {
			return "-" + groupThousands(strconv.FormatInt(-n, 10))
		}
		return groupThousands(strconv.FormatInt(n, 10))
	}
	s := strconv.FormatFloat(v, 'f', 1, 64)
	ip, dp, _ := strings.Cut(s, ".")
	neg := strings.HasPrefix(ip, "-")
	ip = strings.TrimPrefix(ip, "-")
	out := groupThousands(ip) + "," + dp
	if neg {
		out = "-" + out
	}
	return out
}

func shipping(p *int64) string {
	if p == nil {
		return "despacho desconocido"
	}
	if *p == 0 {
		return "despacho sin costo"
	}
	return clp(*p) + " de despacho"
}

func when(t time.Time) string {
	if t.IsZero() {
		return "fecha desconocida"
	}
	return t.Format("2006-01-02 15:04")
}

func decisionLabel(d model.Decision) string {
	switch d {
	case model.DecKeep:
		return "Mantén tu PC"
	case model.DecUpgrade:
		return "Mejora una pieza"
	case model.DecReplace:
		return "Cambia de equipo"
	case model.DecWaitVerify:
		return "Espera y verifica"
	case model.DecSaveMoney:
		return "Guarda la plata"
	}
	if d == "" {
		return "Sin recomendación"
	}
	return string(d)
}

func compatLabel(s model.CompatStatus) string {
	switch s {
	case model.CompatConfirmed:
		return "Compatible"
	case model.CompatConditional:
		return "Condicional"
	case model.CompatIncompatible:
		return "Incompatible"
	case model.CompatInsufficient:
		return "Falta información"
	}
	return "Sin evaluar"
}

func compatIcon(s model.CompatStatus) string {
	switch s {
	case model.CompatConfirmed:
		return "✓"
	case model.CompatConditional:
		return "◐"
	case model.CompatIncompatible:
		return "✕"
	}
	return "?"
}

func provLabel(p model.Provenance) string {
	switch p {
	case model.Detected:
		return "detectado"
	case model.Inferred:
		return "inferido"
	case model.UserProvided:
		return "usuario"
	}
	return "desconocido"
}

func provIcon(p model.Provenance) string {
	switch p {
	case model.Detected:
		return "●"
	case model.Inferred:
		return "≈"
	case model.UserProvided:
		return "✎"
	}
	return "?"
}

func fitLabel(f model.Fit) string {
	switch f {
	case model.FitGood:
		return "Cumple"
	case model.FitLimited:
		return "Cumple con límites"
	case model.FitInsufficient:
		return "No cumple"
	case model.Fit(model.AIFitsVRAM):
		return "Cabe en VRAM"
	case model.Fit(model.AIOffload):
		return "Descarga parcial a RAM"
	case model.Fit(model.AIFitsRAMOnly):
		return "Sólo CPU y RAM"
	case model.Fit(model.AINoFit):
		return "No cabe"
	}
	return "Sin datos"
}

func fitIcon(f model.Fit) string {
	switch f {
	case model.FitGood, model.Fit(model.AIFitsVRAM):
		return "✓"
	case model.FitLimited, model.Fit(model.AIOffload), model.Fit(model.AIFitsRAMOnly):
		return "◐"
	case model.FitInsufficient, model.Fit(model.AINoFit):
		return "✕"
	}
	return "?"
}

func aiFitLabel(f model.AIFit) string {
	switch f {
	case model.AIFitsVRAM:
		return "Cabe en VRAM"
	case model.AIOffload:
		return "Descarga parcial a RAM"
	case model.AIFitsRAMOnly:
		return "Sólo CPU y RAM"
	case model.AINoFit:
		return "No cabe"
	}
	return "Sin datos"
}

func aiFitIcon(f model.AIFit) string {
	switch f {
	case model.AIFitsVRAM:
		return "✓"
	case model.AIOffload, model.AIFitsRAMOnly:
		return "◐"
	case model.AINoFit:
		return "✕"
	}
	return "?"
}

func aiTaskLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ia-chat", "chat":
		return "Chat (LLM)"
	case "ia-transcripcion", "transcripcion":
		return "Transcripción de audio"
	case "ia-imagenes", "imagenes":
		return "Generación de imágenes"
	case "":
		return "IA local"
	}
	return s
}

func decisionCue(d model.Decision) string {
	switch d {
	case model.DecKeep:
		return "Tu equipo sigue vigente"
	case model.DecUpgrade:
		return "Mejora puntual recomendada"
	case model.DecReplace:
		return "Conviene renovar el equipo"
	case model.DecWaitVerify:
		return "Alto: confirma antes de gastar"
	case model.DecSaveMoney:
		return "No necesitas comprar ahora"
	}
	return ""
}

func capitalizeFirst(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

func cleanHeadline(d model.Decision, h string) string {
	h = strings.TrimSpace(humanText(h))
	if h == "" {
		return ""
	}
	prefixes := map[model.Decision][]string{
		model.DecUpgrade:    {"Mejorar: ", "Mejora una pieza: "},
		model.DecSaveMoney:  {"Guarda la plata: "},
		model.DecWaitVerify: {"Esperar y verificar: ", "Espera y verifica: "},
		model.DecKeep:       {"Mantener: ", "Mantén tu PC: "},
		model.DecReplace:    {"Cambiar: ", "Cambia de equipo: "},
	}
	for _, p := range prefixes[d] {
		if len(h) > len(p) && strings.EqualFold(h[:len(p)], p) {
			return capitalizeFirst(h[len(p):])
		}
	}
	return h
}

func cleanWouldChangeIf(s string) string {
	s = strings.TrimSpace(humanText(s))
	if s == "" {
		return ""
	}
	const p = "cambiaría si "
	if len(s) > len(p) && strings.EqualFold(s[:len(p)], p) {
		return capitalizeFirst(s[len(p):])
	}
	return s
}

// sameOfferTitle evita repetir el mismo nombre de modelo en Pieza y en Oferta.
func sameOfferTitle(title string, o *model.Offer) bool {
	if o == nil || strings.TrimSpace(title) == "" {
		return false
	}
	t := strings.ToLower(strings.TrimSpace(title))
	m := strings.ToLower(strings.TrimSpace(o.Model))
	return m != "" && (t == m || strings.HasPrefix(t, m))
}

func resourceLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ram":
		return "Memoria RAM"
	case "gpu":
		return "Tarjeta de video (GPU)"
	case "vram":
		return "Memoria de video (VRAM)"
	case "cpu":
		return "Procesador (CPU)"
	case "almacenamiento", "storage", "ssd", "hdd", "disco":
		return "Almacenamiento"
	case "psu", "fuente":
		return "Fuente de poder"
	case "continuidad":
		return "Continuidad operativa"
	case "ninguno":
		return "Ninguno"
	case "placa":
		return "Placa madre"
	case "gabinete":
		return "Gabinete"
	case "equipo":
		return "Equipo completo"
	case "cooler":
		return "Disipador"
	case "":
		return "Sin datos"
	}
	return capitalizeFirst(humanText(s))
}

func machineTypeLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "desktop":
		return "Computador de escritorio"
	case "notebook":
		return "Notebook"
	case "all-in-one":
		return "Todo en uno (All-in-One)"
	case "mini":
		return "Mini PC"
	case "server":
		return "Servidor"
	case "desconocido":
		return "Desconocido"
	}
	return s
}

func osFamilyLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	}
	return s
}

func depKindLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "so":
		return "sistema operativo"
	case "driver":
		return "controlador (driver)"
	case "puerto":
		return "puerto físico"
	case "licencia":
		return "licencia"
	case "software":
		return "software"
	}
	return s
}

func conditionLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "cualquiera":
		return "Nuevo o usado"
	case "nuevo":
		return "Nuevo"
	case "usado":
		return "Usado"
	case "reacondicionado":
		return "Reacondicionado"
	}
	return s
}

var ruleLabels = map[string]string{
	"ram.form_factor":    "Formato de memoria RAM",
	"ram.generation":     "Generación de memoria RAM",
	"ram.slots":          "Ranuras de memoria RAM",
	"ram.soldered":       "RAM soldada o removible",
	"ram.max_capacity":   "Capacidad máxima de RAM",
	"ssd.form_factor":    "Formato del disco SSD",
	"ssd.interface":      "Protocolo del disco SSD",
	"ssd.protocol":       "Protocolo del disco SSD",
	"ssd.physical_space": "Espacio físico para el disco",
	"gpu.physical_space": "Espacio físico para la tarjeta de video",
	"gpu.thickness":      "Grosor de la tarjeta de video",
	"gpu.low_profile":    "Compatibilidad de perfil bajo",
	"gpu.psu_watts":      "Potencia de la fuente de poder",
	"gpu.power_conn":     "Conectores de energía de la fuente",
	"gpu.pcie_slot":      "Ranura PCIe para tarjeta de video",
	"cpu.socket":         "Socket del procesador",
	"cpu.supported":      "Soporte de procesador en placa madre",
	"cpu.bios":           "Versión de BIOS requerida",
	"cpu.tdp_cooling":    "Consumo eléctrico (TDP) y disipación",
	"psu.form_factor":    "Formato de la fuente de poder",
	"pc.full_replace":    "Cambio de equipo completo",
}

func ruleLabel(id string) string {
	k := strings.TrimSpace(id)
	if lbl, ok := ruleLabels[k]; ok {
		return lbl
	}
	if k == "" {
		return "Verificación"
	}
	cleaned := strings.NewReplacer(".", " — ", "_", " ").Replace(k)
	return capitalizeFirst(cleaned)
}

var fieldLabels = map[string]string{
	"machine.type":                  "Tipo de equipo",
	"cpu.name":                      "Procesador",
	"cpu.socket":                    "Socket del procesador",
	"cpu.cores":                     "Núcleos del procesador",
	"cpu.threads":                   "Hilos del procesador",
	"board.bios_version":            "Versión de BIOS",
	"memory.total_gb":               "RAM total del equipo",
	"memory.type":                   "Generación de RAM del equipo",
	"memory.form_factor":            "Formato de RAM del equipo",
	"memory.slots_total":            "Ranuras de RAM totales",
	"memory.slots_used":             "Ranuras de RAM usadas",
	"memory.max_capacity_gb":        "RAM máxima informada por SMBIOS",
	"gpu.name":                      "Tarjeta de video",
	"gpu.dedicated_vram_gb":         "VRAM dedicada",
	"storage.system_is_ssd":         "Disco del sistema es SSD",
	"os.name":                       "Sistema operativo",
	"manual.psu_watts":              "Potencia de la fuente (manual)",
	"manual.psu_proprietary":        "Fuente propietaria OEM (manual)",
	"manual.pcie_8pin":              "Conectores PCIe 8 pines (manual)",
	"manual.pcie_6pin":              "Conectores PCIe 6 pines (manual)",
	"manual.has_12vhpwr":            "Conector 12VHPWR (manual)",
	"manual.case_gpu_max_length_mm": "Largo máximo de GPU en gabinete (manual)",
	"manual.case_gpu_max_slots":     "Grosor máximo de GPU en gabinete (manual)",
	"manual.low_profile_only":       "Gabinete sólo perfil bajo (manual)",
	"manual.cooler_tdp_w":           "Capacidad de disipador (manual)",
	"manual.board_max_ram_gb":       "RAM máxima según manual de la placa",
	"manual.free_ram_slots":         "Ranuras de RAM libres (manual)",
	"manual.free_sata_ports":        "Puertos SATA libres (manual)",
	"manual.m2_slots.protocols":     "Protocolos de ranura M.2 (manual)",
	"manual.m2_slots.max_length":    "Largo máximo de ranura M.2 (manual)",
	"manual.supported_cpus":         "Procesadores soportados por la placa (manual)",
	"manual.cpu_min_bios":           "BIOS mínima requerida por procesador (manual)",
	"candidate.spec.form_factor":    "Formato de la pieza evaluada",
	"candidate.spec.mem_type":       "Generación de RAM de la pieza",
	"candidate.spec.modules":        "Módulos del kit evaluado",
	"candidate.spec.interface":      "Protocolo de la pieza evaluada",
	"candidate.spec.length_mm":      "Largo de la tarjeta de video",
	"candidate.spec.slots":          "Grosor de la tarjeta de video",
	"candidate.spec.min_psu_w":      "Potencia mínima recomendada de fuente",
	"candidate.spec.power_conn":     "Conector de energía requerido",
	"candidate.spec.socket":         "Socket del procesador evaluado",
	"candidate.spec.tdp_w":          "Consumo (TDP) del procesador evaluado",
}

func fieldLabel(path string) string {
	k := strings.TrimSpace(path)
	if lbl, ok := fieldLabels[k]; ok {
		return lbl
	}
	if strings.HasPrefix(k, "manual.m2_slots[") {
		if strings.HasSuffix(k, ".protocols") {
			return "Protocolos de ranura M.2 (manual)"
		}
		if strings.HasSuffix(k, ".max_length") {
			return "Largo máximo de ranura M.2 (manual)"
		}
		return "Ranura M.2 (manual)"
	}
	if strings.HasPrefix(k, "memory.modules[") {
		if strings.HasSuffix(k, ".form_factor") {
			return "Formato del módulo de RAM"
		}
		return "Módulo de RAM"
	}
	if strings.HasPrefix(k, "manual.cpu_min_bios.") {
		return "BIOS mínima para " + strings.TrimPrefix(k, "manual.cpu_min_bios.") + " (manual)"
	}
	if strings.HasPrefix(k, "dependency.") {
		return "Dependencia: " + strings.TrimPrefix(k, "dependency.")
	}
	if k == "" {
		return "Dato"
	}
	cleaned := strings.NewReplacer(".", " — ", "_", " ").Replace(k)
	return capitalizeFirst(cleaned)
}

var humanReplacer = strings.NewReplacer(
	"Gaming gaming-1080p:", "Juegos 1080p:",
	"Gaming gaming-1440p:", "Juegos 1440p:",
	"Gaming gaming-4k:", "Juegos 4K:",
	"gaming-1080p", "Juegos 1080p",
	"gaming-1440p", "Juegos 1440p",
	"gaming-4k", "Juegos 4K",
	"ia-chat:", "IA local (chat):",
	"ia-transcripcion:", "IA local (transcripción):",
	"ia-imagenes:", "IA local (imágenes):",
	"Measured=false:", "Estimación:",
	"cumple-con-limites", "cumple con límites",
	"info-insuficiente", "falta información",
	"descarga-parcial-a-ram", "descarga parcial a RAM",
	"cabe-en-vram", "cabe en VRAM",
	"solo-cpu-ram", "sólo CPU y RAM",
	"no-cumple", "no cumple",
	"sin-datos", "sin datos",
	"guarda-la-plata", "guarda la plata",
	"esperar-y-verificar", "esperar y verificar",
	"Recurso limitante hoy: ram", "Recurso limitante hoy: memoria RAM",
	"Recurso limitante hoy: gpu", "Recurso limitante hoy: tarjeta de video",
	"Recurso limitante hoy: vram", "Recurso limitante hoy: memoria de video (VRAM)",
	"Recurso limitante hoy: cpu", "Recurso limitante hoy: procesador",
	"Recurso limitante: ram", "Recurso limitante: memoria RAM",
	"Recurso limitante: gpu", "Recurso limitante: tarjeta de video",
	"Recurso limitante: vram", "Recurso limitante: memoria de video (VRAM)",
	"Recurso limitante: cpu", "Recurso limitante: procesador",
	"cotización de ram ", "cotización de memoria RAM ",
	"cotización de gpu ", "cotización de tarjeta de video ",
	"cotización de ssd ", "cotización de disco SSD ",
	"cotización de cpu ", "cotización de procesador ",
	"cotización de psu ", "cotización de fuente de poder ",
	"psu requerida:", "Fuente de poder requerida:",
	"psu (", "fuente de poder (",
	"(ver pregunta de fuente en gpu.psu_watts)", "(ver pregunta sobre la fuente de poder)",
	"en gpu.psu_watts", "sobre la fuente de poder",
)

// humanText traduce identificadores internos crudos que puedan venir embebidos en textos del asesor o reglas.
func humanText(s string) string {
	if s == "" {
		return ""
	}
	return humanReplacer.Replace(s)
}

func partLabel(k model.PartKind) string {
	switch k {
	case model.PartRAM:
		return "RAM"
	case model.PartSSD:
		return "SSD"
	case model.PartGPU:
		return "Tarjeta de video"
	case model.PartCPU:
		return "Procesador"
	case model.PartPSU:
		return "Fuente de poder"
	case model.PartCooler:
		return "Disipador"
	case model.PartBoard:
		return "Placa madre"
	case model.PartCase:
		return "Gabinete"
	case model.PartPC:
		return "Equipo completo"
	}
	return string(k)
}

func stockLabel(s string) string {
	switch s {
	case "disponible":
		return "con stock"
	case "sin-stock":
		return "sin stock"
	}
	return "stock sin confirmar"
}

func impactLabel(s string) string {
	switch s {
	case "alto":
		return "Impacto alto"
	case "medio":
		return "Impacto medio"
	case "bajo":
		return "Impacto bajo"
	case "nulo":
		return "Sin impacto"
	}
	return "Impacto sin estimar"
}

func confLabel(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "alta":
		return "Alta"
	case "media":
		return "Media"
	case "baja":
		return "Baja"
	case "":
		return "Sin indicar"
	}
	return capitalizeFirst(s)
}

func qualityLabel(s string) string {
	switch s {
	case "excelente":
		return "Excelente"
	case "bueno":
		return "Buena"
	case "desequilibrado":
		return "Desequilibrada"
	}
	return "Sin datos suficientes"
}

// osCell resuelve, para un nivel de SO (1=oficial, 2=drivers, 3=probado), "si" | "no" | "pendiente" | "sin-datos".
func osCell(l model.OSLevel, step int) string {
	reached := map[model.OSLevel]int{model.OSMeetsOfficial: 1, model.OSDriversOK: 2, model.OSTestedHere: 3}
	switch l {
	case model.OSNotMet:
		if step == 1 {
			return "no"
		}
		return "pendiente"
	case model.OSUnknown, "":
		return "sin-datos"
	}
	if reached[l] >= step {
		return "si"
	}
	return "pendiente"
}

func profileLabel(id model.ProfileID, results []model.ProfileResult) string {
	for _, p := range results {
		if p.Profile == id && p.Label != "" {
			return p.Label
		}
	}
	switch id {
	case model.ProfOffice:
		return "Ofimática y videollamadas"
	case model.ProfStudyDev:
		return "Estudio y programación"
	case model.ProfMultitask:
		return "Multitarea"
	case model.ProfGaming1080:
		return "Juegos 1080p"
	case model.ProfGaming1440:
		return "Juegos 1440p"
	case model.ProfGaming4K:
		return "Juegos 4K"
	case model.ProfMedia:
		return "Edición audiovisual"
	case model.ProfAIChat:
		return "IA local: chat"
	case model.ProfAITranscr:
		return "IA local: transcripción"
	case model.ProfAIImage:
		return "IA local: imágenes"
	case model.ProfLegacyLab:
		return "Laboratorio / software legado"
	case "":
		return "sin prioridad indicada"
	}
	return string(id)
}
