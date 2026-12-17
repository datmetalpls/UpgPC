package main

// Asistente de doble clic: lee las piezas, hace preguntas sencillas en español
// y abre el informe HTML en el navegador. Sin servidor, sin internet, sin admin.

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"quelefalta/internal/advisor"
	"quelefalta/internal/inventory"
	"quelefalta/internal/market"
	"quelefalta/internal/model"
	"quelefalta/internal/report"
)

type wizard struct {
	in     *bufio.Reader
	out    io.Writer
	scan   func(context.Context) (*model.Inventory, error)
	open   func(path string) error
	outDir string
	now    func() time.Time
	pause  bool // esperar Enter al final (doble clic: la ventana no se cierra sola)
	tick   time.Duration
}

var wizardProfiles = []struct {
	id    model.ProfileID
	label string
}{
	{model.ProfOffice, "Ofimática y videollamadas (Word, Excel, navegador, Zoom/Meet)"},
	{model.ProfStudyDev, "Estudio y programación"},
	{model.ProfMultitask, "Muchas cosas a la vez (multitarea intensiva)"},
	{model.ProfGaming1080, "Juegos en 1080p"},
	{model.ProfGaming1440, "Juegos en 1440p"},
	{model.ProfGaming4K, "Juegos en 4K"},
	{model.ProfMedia, "Edición de video o fotos"},
	{model.ProfAIChat, "IA local: chat (tipo ChatGPT en tu PC)"},
	{model.ProfAITranscr, "IA local: transcribir audio"},
	{model.ProfAIImage, "IA local: generar imágenes"},
	{model.ProfLegacyLab, "Instrumento de laboratorio o software antiguo"},
}

func newWizard(in io.Reader, out io.Writer) *wizard {
	return &wizard{
		in: bufio.NewReader(in), out: out, scan: inventory.Scan, open: openInBrowser,
		outDir: defaultReportDir(), now: time.Now, tick: 250 * time.Millisecond,
	}
}

func (w *wizard) p(format string, a ...any) { fmt.Fprintf(w.out, format, a...) }

func (w *wizard) ask(prompt string) string {
	w.p("%s", prompt)
	line, _ := w.in.ReadString('\n')
	return strings.TrimSpace(line)
}

func (w *wizard) run() error {
	w.p("\n  ⚓  QUÉ LE FALTA A MI PC\n")
	w.p("  ¿Te conviene mantener tu computador, mejorar una pieza o cambiarlo?\n")
	w.p("  No cambia nada en tu equipo, no necesita internet ni permisos de administrador.\n\n")

	inv, err := w.readParts()
	if err != nil {
		return err
	}
	req, offers, sources := w.questions()

	w.p("\n  Analizando…\n")
	inventory.Redact(inv)
	r := advisor.Build(inv, req, market.Dedup(offers), sources)
	r.Redacted = true

	htmlPath, err := w.save(r)
	if err != nil {
		return err
	}
	w.summary(r, htmlPath)
	if err := w.open(htmlPath); err != nil {
		w.p("  No pude abrir el navegador (%v). Abre este archivo a mano:\n  %s\n", err, htmlPath)
	}
	return nil
}

// readParts escanea mostrando avance real (tiempo transcurrido) y luego lista lo encontrado.
func (w *wizard) readParts() (*model.Inventory, error) {
	done := make(chan struct{})
	finished := make(chan struct{})
	start := w.now()
	go func() {
		defer close(finished)
		frames := []string{"   ", ".  ", ".. ", "..."}
		t := time.NewTicker(w.tick)
		defer t.Stop()
		for i := 0; ; i++ {
			w.p("\r  Leyendo piezas de tu PC%s  %d s ", frames[i%len(frames)], int(time.Since(start).Seconds()))
			select {
			case <-done:
				return
			case <-t.C:
			}
		}
	}()
	inv, err := w.scan(context.Background())
	close(done)
	<-finished
	if err != nil {
		w.p("\r  No pude leer las piezas: %v\n", err)
		return nil, err
	}
	secs := time.Since(start).Seconds()
	if inv.Scanner.Metrics != nil && inv.Scanner.Metrics.WallMs > 0 {
		secs = float64(inv.Scanner.Metrics.WallMs) / 1000
	}
	w.p("\r  Leyendo piezas de tu PC... listo (%.1f s)          \n\n", secs)
	for _, line := range partLines(inv) {
		w.p("    %s\n", line)
	}
	var failed []string
	seen := map[string]bool{}
	for _, pr := range inv.Scanner.Providers {
		if l := providerLabel(pr.Name, inv); !pr.OK && l != "" && !seen[l] {
			seen[l] = true
			failed = append(failed, l)
		}
	}
	if len(failed) > 0 {
		w.p("    ?  No se pudo consultar: %s (el resto del diagnóstico sigue igual)\n", strings.Join(failed, ", "))
	}
	return inv, nil
}

func ok(known bool) string {
	if known {
		return "√"
	}
	return "?"
}

func gb(v float64) string {
	unit := "GB"
	if v >= 1000 {
		v, unit = v/1000, "TB"
	}
	if v >= 100 {
		return fmt.Sprintf("%.0f %s", v, unit)
	}
	r := math.Round(v*10) / 10
	if r == math.Trunc(r) {
		return fmt.Sprintf("%.0f %s", r, unit)
	}
	return strconv.FormatFloat(r, 'f', 1, 64) + " " + unit
}

func machineTypeLabel(t string) string {
	switch strings.ToLower(t) {
	case "desktop":
		return "PC de escritorio"
	case "notebook":
		return "Notebook"
	case "mini":
		return "Mini PC"
	case "all-in-one":
		return "Todo en uno"
	case "server":
		return "Servidor"
	}
	return t
}

// providerLabel: nombre legible de un proveedor que falló; "" si no aplica (p. ej. batería en escritorio).
func providerLabel(name string, inv *model.Inventory) string {
	switch {
	case strings.HasPrefix(name, "battery"):
		if !strings.EqualFold(inv.Machine.Type.V, "notebook") {
			return ""
		}
		return "estado de la batería"
	case name == "tpm":
		return "chip de seguridad TPM (requiere administrador)"
	case name == "secureboot":
		return "arranque seguro (Secure Boot)"
	case name == "vram":
		return "memoria de video"
	}
	return name
}

func partLines(inv *model.Inventory) []string {
	var out []string
	m := inv.Machine
	eq := strings.TrimSpace(strings.Join([]string{machineTypeLabel(m.Type.V), m.Manufacturer.V, m.Model.V}, " "))
	if eq == "" {
		eq = "desconocido"
	}
	out = append(out, fmt.Sprintf("%s  Equipo:          %s", ok(m.Type.Known() || m.Model.Known()), eq))

	c := inv.CPU
	cpu := c.Name.V
	if c.Cores.Known() && c.Threads.Known() {
		cpu += fmt.Sprintf(" (%d núcleos / %d hilos)", int(c.Cores.V), int(c.Threads.V))
	}
	out = append(out, fmt.Sprintf("%s  Procesador:      %s", ok(c.Name.Known()), orUnknown(cpu)))

	mem := inv.Memory
	ram := ""
	if mem.TotalGB.Known() {
		ram = gb(mem.TotalGB.V) + " " + mem.Type.V
		if mem.SlotsTotal.Known() && mem.SlotsUsed.Known() {
			ram += fmt.Sprintf(" (%d de %d ranuras ocupadas)", int(mem.SlotsUsed.V), int(mem.SlotsTotal.V))
		}
	}
	out = append(out, fmt.Sprintf("%s  Memoria RAM:     %s", ok(mem.TotalGB.Known()), orUnknown(strings.TrimSpace(ram))))

	if len(inv.GPUs) == 0 {
		out = append(out, "?  Tarjeta gráfica: desconocida")
	}
	for _, g := range inv.GPUs {
		d := g.Name.V
		switch {
		case g.DedicatedVRAMGB.Known() && g.DedicatedVRAMGB.V >= 1:
			d += " (" + gb(g.DedicatedVRAMGB.V) + " de memoria de video)"
		case strings.EqualFold(g.Kind.V, "integrada"):
			d += " (integrada, usa memoria del sistema)"
		}
		out = append(out, fmt.Sprintf("%s  Tarjeta gráfica: %s", ok(g.Name.Known()), orUnknown(d)))
	}

	for i, d := range inv.Storage {
		label := "Disco:           "
		if i > 0 {
			label = "                 "
		}
		desc := strings.TrimSpace(fmt.Sprintf("%s %s %s %s", d.Model.V, sizeOr(d.SizeGB), d.MediaType.V, d.Bus.V))
		if d.System.V {
			desc += " (sistema)"
		}
		out = append(out, fmt.Sprintf("%s  %s%s", ok(d.Model.Known()), label, desc))
	}
	if len(inv.Storage) == 0 {
		out = append(out, "?  Disco:           desconocido")
	}

	b := inv.Board
	out = append(out, fmt.Sprintf("%s  Placa madre:     %s", ok(b.Product.Known()), orUnknown(strings.TrimSpace(b.Manufacturer.V+" "+b.Product.V))))
	o := inv.OS
	out = append(out, fmt.Sprintf("%s  Sistema:         %s", ok(o.Name.Known()), orUnknown(strings.TrimSpace(o.Name.V+" "+o.Version.V))))
	if bt := inv.Battery; bt != nil && bt.Present.V {
		h := "estado desconocido"
		if bt.HealthPct.Known() {
			h = fmt.Sprintf("%d%% de su capacidad original", int(bt.HealthPct.V))
		}
		out = append(out, fmt.Sprintf("%s  Batería:         %s", ok(bt.HealthPct.Known()), h))
	}
	return out
}

func sizeOr(n model.Num) string {
	if n.Known() {
		return gb(n.V)
	}
	return ""
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "desconocido"
	}
	return s
}

func (w *wizard) questions() (model.Request, []model.Offer, []string) {
	req := model.Request{Condition: "cualquiera"}

	w.p("\n  1) ¿Para qué usas (o quieres usar) tu PC?\n")
	for i, pr := range wizardProfiles {
		w.p("     %2d. %s\n", i+1, pr.label)
	}
	for {
		nums := parseNumbers(w.ask("     Escribe uno o varios números separados por coma (ej: 1,2,8): "), len(wizardProfiles))
		if len(nums) > 0 {
			for _, n := range nums {
				req.Profiles = append(req.Profiles, wizardProfiles[n-1].id)
			}
			break
		}
		w.p("     No entendí. Usa números de la lista, por ejemplo: 1,2\n")
	}

	req.Priority = req.Profiles[0]
	if len(req.Profiles) > 1 {
		w.p("\n  2) ¿Cuál de esos usos es el más importante para ti?\n")
		for i, id := range req.Profiles {
			w.p("     %d. %s\n", i+1, labelOf(id))
		}
		if n := parseNumbers(w.ask("     Número (Enter = el primero): "), len(req.Profiles)); len(n) > 0 {
			req.Priority = req.Profiles[n[0]-1]
		}
	}

	w.p("\n  3) ¿Cuánto quieres gastar como máximo?\n")
	for {
		ans := w.ask("     Monto en pesos (ej: 150000 o 150.000; Enter = sin tope): ")
		if ans == "" {
			break
		}
		if v, okv := parseCLP(ans); okv {
			req.BudgetCLP = v
			break
		}
		w.p("     No entendí el monto. Escribe sólo números, por ejemplo 150000.\n")
	}

	w.p("\n  4) ¿Aceptas piezas usadas?\n     1. Sólo nuevas\n     2. Nuevas o usadas\n")
	if a := w.ask("     Número (Enter = nuevas o usadas): "); a == "1" {
		req.Condition = "nuevo"
	}

	req.Region = w.ask("\n  5) ¿En qué región o comuna estás? (para el despacho; Enter = omitir): ")

	for _, id := range req.Profiles {
		if id == model.ProfLegacyLab {
			if a := strings.ToLower(w.ask("\n     ¿El equipo controla un instrumento o software que NO puede dejar de funcionar? (s/N): ")); strings.HasPrefix(a, "s") {
				req.ContinuityPriority = true
			}
		}
	}

	w.p("\n  6) ¿Tienes una cotización con precios en un archivo CSV?\n")
	w.p("     Arrastra el archivo a esta ventana y presiona Enter, o sólo Enter para seguir sin precios.\n")
	var offers []model.Offer
	var sources []string
	for tries := 0; tries < 3; tries++ {
		path := strings.Trim(w.ask("     Archivo: "), `"' `)
		if path == "" {
			break
		}
		o, err := (market.CSVAdapter{Path: path}).Load(context.Background())
		if err != nil {
			w.p("     No pude leer ese archivo (%v). Intenta de nuevo o presiona Enter.\n", err)
			continue
		}
		offers, sources = o, []string{path}
		w.p("     √  %d ofertas cargadas", len(o))
		if len(o) > 0 && o[0].IsDemo {
			w.p(" (DATOS DE DEMOSTRACIÓN: no son precios de mercado)")
		}
		w.p("\n")
		break
	}
	if len(offers) == 0 {
		w.p("     Sin cotización: te diré qué pieza conviene cotizar, sin precios.\n")
	}
	return req, offers, sources
}

func labelOf(id model.ProfileID) string {
	for _, pr := range wizardProfiles {
		if pr.id == id {
			return pr.label
		}
	}
	return string(id)
}

func parseNumbers(s string, max int) []int {
	var out []int
	seen := map[int]bool{}
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' || r == 'y' }) {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < 1 || n > max || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

var reDigits = regexp.MustCompile(`[0-9]+`)

// parseCLP acepta «150000», «150.000», «$150.000», «150 mil», «150k».
func parseCLP(s string) (int64, bool) {
	l := strings.ToLower(strings.TrimSpace(s))
	mult := int64(1)
	if strings.HasSuffix(l, "mil") || strings.HasSuffix(l, "k") {
		mult = 1000
	}
	digits := strings.Join(reDigits.FindAllString(strings.Split(l, ",")[0], -1), "")
	if digits == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	return v * mult, true
}

func defaultReportDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, "Documents", "QueLeFaltaAMiPC")
	}
	return filepath.Join(os.TempDir(), "QueLeFaltaAMiPC")
}

func (w *wizard) save(r *model.Report) (string, error) {
	dir := w.outDir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		dir = filepath.Join(os.TempDir(), "QueLeFaltaAMiPC")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	base := filepath.Join(dir, "informe-"+w.now().Format("2006-01-02_1504"))
	f, err := os.Create(base + ".html")
	if err != nil {
		return "", err
	}
	if err := report.WriteHTML(f, r, report.Options{}); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	_ = writeJSON(base+".json", r)
	return base + ".html", nil
}

func (w *wizard) summary(r *model.Report, htmlPath string) {
	rec := r.Recommendation
	w.p("\n  ═══════════════════════════════════════════════════════════\n")
	w.p("  RESULTADO: %s\n", strings.ToUpper(decisionLabel(rec.Decision)))
	w.p("  %s\n", rec.Headline)
	if rec.EstimatedCLP > 0 {
		w.p("  Costo estimado: %s", advisor.CLP(rec.EstimatedCLP))
		if !rec.CostComplete {
			w.p(" (incompleto: falta despacho u otro costo)")
		}
		w.p("\n")
	}
	if n := len(rec.Pending); n > 0 {
		w.p("  Antes de comprar, verifica:\n")
		for i, pc := range rec.Pending {
			if i == 3 {
				w.p("   … y %d más en el informe.\n", n-3)
				break
			}
			w.p("   • %s\n", pc.Question)
		}
	}
	if r.DemoData {
		w.p("  OJO: se usaron precios de demostración, no de mercado.\n")
	}
	w.p("  ═══════════════════════════════════════════════════════════\n\n")
	w.p("  Abriendo el informe completo en tu navegador…\n  %s\n", htmlPath)
}
