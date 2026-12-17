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
	if b := r.Request.BudgetCLP; b > 0 {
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

// missingCosts junta lo que falta para que el costo estimado sea completo.
func missingCosts(rec model.Recommendation) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !seen[strings.ToLower(s)] {
			seen[strings.ToLower(s)] = true
			out = append(out, s)
		}
	}
	if rec.Primary != nil && rec.Primary.Offer != nil && rec.Primary.Offer.ShippingCLP == nil {
		add("despacho desconocido")
	}
	for _, sc := range rec.Scenarios {
		if sc.Kind == rec.Decision {
			for _, m := range sc.MissingCosts {
				add(m)
			}
		}
	}
	if !rec.CostComplete && len(out) == 0 {
		add("faltan costos por confirmar")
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
		fs("Tipo", m.Type), fs("Fabricante", m.Manufacturer), fs("Modelo", m.Model),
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
		fs("Arquitectura", o.Arch), fs("Familia", o.Family),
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
	"clp":           clp,
	"shipping":      shipping,
	"num":           fmtNum,
	"gb":            func(v float64) string { return fmtNum(v) + " GB" },
	"decision":      decisionLabel,
	"compatLabel":   compatLabel,
	"compatIcon":    compatIcon,
	"provLabel":     func(p any) string { return provLabel(toProv(p)) },
	"provIcon":      func(p any) string { return provIcon(toProv(p)) },
	"prov":          toProv,
	"fitLabel":      fitLabel,
	"aiFitLabel":    aiFitLabel,
	"partLabel":     partLabel,
	"stockLabel":    stockLabel,
	"impactLabel":   impactLabel,
	"confLabel":     confLabel,
	"qualityLabel":  qualityLabel,
	"osCell":        osCell,
	"when":          when,
	"join":          strings.Join,
	"iconoNivel":    iconoNivel,
	"iconoDecision": iconoDecision,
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
	}
	return "Sin datos"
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
	if s == "" {
		return "sin indicar"
	}
	return s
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
