package main

// API de la ventana gráfica, independiente de la plataforma para poder probarla.
// gui_windows.go la conecta a WebView2; las funciones devuelven estructuras JSON
// que consume gui/app.html.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"quelefalta/internal/advisor"
	"quelefalta/internal/inventory"
	"quelefalta/internal/market"
	"quelefalta/internal/model"
	"quelefalta/internal/rules"
)

type partRow struct {
	Part   string `json:"part"`
	Detail string `json:"detail"`
	Known  bool   `json:"known"`
}

// partRows: piezas en filas estructuradas (la consola las formatea en partLines).
func partRows(inv *model.Inventory) []partRow {
	var out []partRow
	m := inv.Machine
	eq := strings.TrimSpace(strings.Join([]string{machineTypeLabel(m.Type.V), m.Manufacturer.V, m.Model.V}, " "))
	out = append(out, partRow{"Equipo", orUnknown(eq), m.Type.Known() || m.Model.Known()})

	c := inv.CPU
	cpu := c.Name.V
	if c.Cores.Known() && c.Threads.Known() {
		cpu += fmt.Sprintf(" · %d núcleos / %d hilos", int(c.Cores.V), int(c.Threads.V))
	}
	out = append(out, partRow{"Procesador", orUnknown(cpu), c.Name.Known()})

	mem := inv.Memory
	ram := ""
	if mem.TotalGB.Known() {
		ram = strings.TrimSpace(gb(mem.TotalGB.V) + " " + mem.Type.V)
		if mem.SlotsTotal.Known() && mem.SlotsUsed.Known() {
			ram += fmt.Sprintf(" · %d de %d ranuras ocupadas", int(mem.SlotsUsed.V), int(mem.SlotsTotal.V))
		}
	}
	out = append(out, partRow{"Memoria RAM", orUnknown(ram), mem.TotalGB.Known()})

	var gpus []string
	gpuKnown := false
	for _, g := range inv.GPUs {
		d := g.Name.V
		switch {
		case g.DedicatedVRAMGB.Known() && g.DedicatedVRAMGB.V >= 1:
			d += " · " + gb(g.DedicatedVRAMGB.V) + " de memoria de video"
		case strings.EqualFold(g.Kind.V, "integrada"):
			d += " · integrada"
		}
		gpus = append(gpus, d)
		gpuKnown = gpuKnown || g.Name.Known()
	}
	out = append(out, partRow{"Tarjeta gráfica", orUnknown(strings.Join(gpus, " + ")), gpuKnown})

	var disks []string
	for _, d := range inv.Storage {
		s := strings.TrimSpace(strings.Join([]string{d.MediaType.V, d.Bus.V, sizeOr(d.SizeGB)}, " "))
		if d.System.V {
			s += " (sistema)"
		}
		disks = append(disks, s)
	}
	out = append(out, partRow{"Discos", orUnknown(strings.Join(disks, " · ")), len(inv.Storage) > 0})

	b := inv.Board
	board := strings.TrimSpace(b.Manufacturer.V + " " + b.Product.V)
	if b.BIOSVersion.Known() {
		board += " · BIOS " + b.BIOSVersion.V
	}
	out = append(out, partRow{"Placa madre", orUnknown(board), b.Product.Known()})

	o := inv.OS
	out = append(out, partRow{"Sistema", orUnknown(strings.TrimSpace(o.Name.V + " " + o.Version.V)), o.Name.Known()})
	if bt := inv.Battery; bt != nil && bt.Present.V {
		h := "estado desconocido"
		if bt.HealthPct.Known() {
			h = fmt.Sprintf("%d%% de su capacidad original", int(bt.HealthPct.V))
		}
		out = append(out, partRow{"Batería", h, bt.HealthPct.Known()})
	}
	return out
}

// guiApp guarda el estado de una sesión de la ventana.
type guiApp struct {
	mu         sync.Mutex
	scan       func(context.Context) (*model.Inventory, error)
	inv        *model.Inventory
	offers     []model.Offer
	sources    []string
	lastReq    model.Request
	reportPath string
	outDir     string
	now        func() time.Time
}

func newGUIApp() *guiApp {
	return &guiApp{scan: inventory.Scan, outDir: defaultReportDir(), now: time.Now}
}

type scanResult struct {
	Parts   []partRow `json:"parts"`
	Failed  []string  `json:"failed"`
	Seconds float64   `json:"seconds"`
	Summary string    `json:"summary"`
	Error   string    `json:"error,omitempty"`
}

func (a *guiApp) doScan() scanResult {
	start := a.now()
	inv, err := a.scan(context.Background())
	if err != nil {
		return scanResult{Error: err.Error()}
	}
	inventory.Redact(inv)
	a.mu.Lock()
	a.inv = inv
	a.mu.Unlock()
	r := scanResult{Parts: partRows(inv), Seconds: time.Since(start).Seconds()}
	if inv.Scanner.Metrics != nil && inv.Scanner.Metrics.WallMs > 0 {
		r.Seconds = float64(inv.Scanner.Metrics.WallMs) / 1000
	}
	seen := map[string]bool{}
	for _, p := range inv.Scanner.Providers {
		if l := providerLabel(p.Name, inv); !p.OK && l != "" && !seen[l] {
			seen[l] = true
			r.Failed = append(r.Failed, l)
		}
	}
	r.Summary = shortPC(inv)
	return r
}

var coreSuffix = regexp.MustCompile(`\s+\d+-Core$`)

// shortPC resume el equipo en una línea para la barra lateral.
func shortPC(inv *model.Inventory) string {
	var parts []string
	name := strings.NewReplacer("(R)", "", "(TM)", "").Replace(inv.CPU.Name.V)
	for _, cut := range []string{" with ", " @", " CPU", " Processor"} {
		if i := strings.Index(name, cut); i > 0 {
			name = name[:i]
		}
	}
	name = coreSuffix.ReplaceAllString(strings.Join(strings.Fields(name), " "), "")
	if name != "" {
		parts = append(parts, name)
	}
	if inv.Memory.TotalGB.Known() {
		parts = append(parts, strings.TrimSpace(gb(inv.Memory.TotalGB.V)+" "+inv.Memory.Type.V))
	}
	for _, g := range inv.GPUs {
		if g.DedicatedVRAMGB.Known() && g.DedicatedVRAMGB.V >= 1 {
			parts = append(parts, strings.TrimPrefix(strings.TrimPrefix(g.Name.V, "NVIDIA "), "AMD ")+" "+gb(g.DedicatedVRAMGB.V))
		}
	}
	return strings.Join(parts, " · ")
}

type offersResult struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
	Demo  bool   `json:"demo"`
	Error string `json:"error,omitempty"`
}

// loadOffers recibe el contenido de un CSV soltado en la ventana (el navegador no
// entrega la ruta). Se guarda en una carpeta temporal con su nombre original,
// para que la regla «DEMO-*» siga funcionando, y se lee con el adaptador CSV.
func (a *guiApp) loadOffers(name, text string) offersResult {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if base == "." || base == "/" || base == "" {
		base = "cotizacion.csv"
	}
	dir, err := os.MkdirTemp("", "qlf-ofertas-")
	if err != nil {
		return offersResult{Name: base, Error: err.Error()}
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, base)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		return offersResult{Name: base, Error: err.Error()}
	}
	offers, err := (market.CSVAdapter{Path: path}).Load(context.Background())
	if err != nil {
		return offersResult{Name: base, Error: "No pude leer el archivo: " + err.Error()}
	}
	if len(offers) == 0 {
		return offersResult{Name: base, Error: "El archivo no tiene ofertas válidas."}
	}
	a.mu.Lock()
	a.offers, a.sources = offers, []string{base}
	a.mu.Unlock()
	return offersResult{Name: base, Count: len(offers), Demo: offers[0].IsDemo}
}

func (a *guiApp) clearOffers() {
	a.mu.Lock()
	a.offers, a.sources = nil, nil
	a.mu.Unlock()
}

type guiRequest struct {
	Profiles   []string `json:"profiles"`
	Priority   string   `json:"priority"`
	Budget     string   `json:"budget"`
	Used       bool     `json:"used"`
	Region     string   `json:"region"`
	Continuity bool     `json:"continuity"`
}

type scenarioCard struct {
	Name      string `json:"name"`
	Cost      string `json:"cost"`
	Note      string `json:"note"`
	Highlight bool   `json:"highlight"`
}

type evalResult struct {
	Decision       string         `json:"decision"`
	Title          string         `json:"title"`
	Subtitle       string         `json:"subtitle"`
	Reason         string         `json:"reason"`
	Confidence     string         `json:"confidence"`
	Compat         string         `json:"compat"`
	Cost           string         `json:"cost"`
	CostNote       string         `json:"costNote"`
	OfferLine      string         `json:"offerLine"`
	CostIncomplete string         `json:"costIncomplete"`
	WouldChange    string         `json:"wouldChange"`
	Pending        []string       `json:"pending"`
	Scenarios      []scenarioCard `json:"scenarios"`
	Tier           string         `json:"tier"`
	Demo           bool           `json:"demo"`
	Asked          []string       `json:"asked"`
	ReportPath     string         `json:"reportPath"`
	Error          string         `json:"error,omitempty"`
}

var decisionTitles = map[model.Decision]string{
	model.DecUpgrade:    "Mejora una pieza",
	model.DecKeep:       "Mantén tu PC",
	model.DecReplace:    "Cambia de equipo",
	model.DecWaitVerify: "Espera y verifica",
	model.DecSaveMoney:  "Guarda la plata",
}

func compatLabel(s model.CompatStatus) string {
	switch s {
	case model.CompatConfirmed:
		return "compatible"
	case model.CompatConditional:
		return "compatible si se cumple una condición"
	case model.CompatIncompatible:
		return "incompatible"
	case model.CompatInsufficient:
		return "falta información"
	}
	return ""
}

func (a *guiApp) buildRequest(g guiRequest) (model.Request, error) {
	req := model.Request{Condition: "nuevo", Region: strings.TrimSpace(g.Region), ContinuityPriority: g.Continuity}
	if g.Used {
		req.Condition = "cualquiera"
	}
	valid := map[model.ProfileID]bool{}
	for _, p := range wizardProfiles {
		valid[p.id] = true
	}
	for _, p := range g.Profiles {
		if !valid[model.ProfileID(p)] {
			return req, fmt.Errorf("No conozco el uso «%s».", p)
		}
		req.Profiles = append(req.Profiles, model.ProfileID(p))
	}
	if len(req.Profiles) == 0 {
		return req, fmt.Errorf("Elige al menos un uso.")
	}
	req.Priority = model.ProfileID(g.Priority)
	found := false
	for _, p := range req.Profiles {
		found = found || p == req.Priority
	}
	if !found {
		req.Priority = req.Profiles[0]
	}
	if b := strings.TrimSpace(g.Budget); b != "" {
		v, ok := parseCLP(b)
		if !ok {
			return req, fmt.Errorf("No entendí el monto «%s». Escribe sólo números, por ejemplo 150000.", b)
		}
		req.BudgetCLP = v
	}
	return req, nil
}

func (a *guiApp) evaluate(g guiRequest) evalResult {
	a.mu.Lock()
	inv, offers, sources := a.inv, a.offers, a.sources
	a.mu.Unlock()
	if inv == nil {
		return evalResult{Error: "Todavía no termino de leer las piezas."}
	}
	req, err := a.buildRequest(g)
	if err != nil {
		return evalResult{Error: err.Error()}
	}
	a.mu.Lock()
	a.lastReq = req
	a.mu.Unlock()

	r := advisor.Build(inv, req, market.Dedup(offers), sources)
	r.Redacted = true
	w := &wizard{outDir: a.outDir, now: a.now}
	path, err := w.save(r)
	if err != nil {
		return evalResult{Error: "No pude guardar el informe: " + err.Error()}
	}
	a.mu.Lock()
	a.reportPath = path
	a.mu.Unlock()

	rec := r.Recommendation
	res := evalResult{
		Decision: string(rec.Decision), Title: decisionTitles[rec.Decision], Reason: rec.Reason,
		Confidence: rec.Confidence, WouldChange: rec.WouldChangeIf, Demo: r.DemoData, ReportPath: path,
		Pending: []string{},
	}
	if res.Title == "" {
		res.Title = rec.Headline
	}
	if rec.Primary != nil {
		res.Subtitle = "Compra primero: " + rec.Primary.Title
		res.Compat = compatLabel(rec.Primary.Compat.Status)
		res.Cost = advisor.CLP(rec.EstimatedCLP)
		if o := rec.Primary.Offer; o != nil {
			if _, transfer := o.BestPrice(); transfer {
				res.CostNote = "por transferencia"
				if o.PriceOtherCLP > 0 {
					res.CostNote += " · " + advisor.CLP(o.PriceOtherCLP) + " con otros medios"
				}
			} else {
				res.CostNote = "precio con otros medios de pago"
			}
			stock := map[string]string{"disponible": "en stock", "sin-stock": "sin stock", "desconocido": "stock sin confirmar"}[o.Stock]
			if stock == "" {
				stock = "stock sin confirmar"
			}
			res.OfferLine = strings.Join([]string{o.Store, o.Condition, stock, "consultada " + o.QueriedAt}, " · ")
		}
		if !rec.CostComplete {
			res.CostIncomplete = "Falta el despacho u otro costo: el total está incompleto"
		}
	} else {
		res.Subtitle = stripTitle(rec.Headline, res.Title)
		switch rec.Decision {
		case model.DecSaveMoney, model.DecKeep:
			res.Cost, res.CostNote = "$0", "No necesitas gastar en esto ahora"
		default:
			res.Cost, res.CostNote = "—", "Carga una cotización para calcular el costo"
		}
	}
	for _, p := range rec.Pending {
		res.Pending = append(res.Pending, p.Question)
	}
	for _, s := range rec.Scenarios {
		card := scenarioCard{Highlight: s.Kind == rec.Decision || (rec.Decision == model.DecSaveMoney && s.Kind == model.DecKeep)}
		switch s.Kind {
		case model.DecKeep:
			card.Name, card.Cost = "Mantener", "$0"
			card.Note = "Cumple lo que pides"
			if len(s.RemainingLimits) > 0 {
				card.Note = s.RemainingLimits[0]
			}
		case model.DecUpgrade:
			card.Name = "Mejorar"
		case model.DecReplace:
			card.Name = "Cambiar"
		}
		if s.Kind != model.DecKeep {
			card.Cost = "—"
			if s.Available {
				card.Cost = advisor.CLP(s.TotalCLP)
				if len(s.Covers) > 0 {
					card.Note = s.Covers[0]
				}
			} else {
				card.Note = "Sin opciones cargadas"
				if s.Kind == model.DecReplace {
					card.Note = "Sin cotización de equipo nuevo"
				}
			}
		}
		res.Scenarios = append(res.Scenarios, card)
	}
	if t := r.Tier; t.Unclassified || t.Level == 0 {
		res.Tier = "Sin clasificar"
	} else {
		res.Tier = fmt.Sprintf("Nivel %d de 10 · %s", t.Level, t.Nickname)
	}
	for _, p := range r.Profiles {
		mark := ""
		if p.Profile == req.Priority {
			mark = "★ "
		}
		label := guiLabels[p.Profile]
		if label == "" {
			label = p.Label
		}
		res.Asked = append(res.Asked, mark+label)
	}
	if req.BudgetCLP > 0 {
		res.Asked = append(res.Asked, "Hasta "+advisor.CLP(req.BudgetCLP))
	}
	if req.Region != "" {
		res.Asked = append(res.Asked, req.Region)
	}
	return res
}

type simRow struct {
	Label  string `json:"label"`
	Before string `json:"before"`
	After  string `json:"after"`
	Better bool   `json:"better"`
}

type simResult struct {
	Compat    string   `json:"compat"`
	Status    string   `json:"status"`
	Rows      []simRow `json:"rows"`
	Problems  []string `json:"problems"`
	Questions []string `json:"questions"`
	Error     string   `json:"error,omitempty"`
}

// simulate recibe la pieza como «clave=valor,…» (mismas claves que el CSV).
func (a *guiApp) simulate(piece string) simResult {
	a.mu.Lock()
	inv, req := a.inv, a.lastReq
	a.mu.Unlock()
	if inv == nil || len(req.Profiles) == 0 {
		return simResult{Error: "Primero completa el diagnóstico."}
	}
	c, err := parsePiece(piece)
	if err != nil {
		return simResult{Error: err.Error()}
	}
	compat, after := advisor.Simulate(inv, req, c)
	before := advisor.Build(inv, req, nil, nil)
	res := simResult{Compat: compatLabel(compat.Status), Status: string(compat.Status), Problems: []string{}, Questions: []string{}}
	for i, p := range before.Profiles {
		if i < len(after.Profiles) {
			fa := after.Profiles[i].Fit
			label := guiLabels[p.Profile]
			if label == "" {
				label = p.Label
			}
			res.Rows = append(res.Rows, simRow{label, advisor.FitLabel(p.Fit), advisor.FitLabel(fa), rules.FitRank(fa) > rules.FitRank(p.Fit)})
		}
	}
	for _, ch := range compat.Checks {
		if ch.Status == model.CompatIncompatible && ch.Reason != "" {
			res.Problems = append(res.Problems, ch.Reason)
		}
		if ch.Question != "" && (ch.Status == model.CompatInsufficient || ch.Status == model.CompatConditional) {
			res.Questions = append(res.Questions, ch.Question)
		}
	}
	return res
}

func (a *guiApp) lastReport() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.reportPath
}

// guiLabels: nombres cortos para los botones de la ventana (la consola usa los largos).
var guiLabels = map[model.ProfileID]string{
	model.ProfOffice:     "Ofimática y videollamadas",
	model.ProfStudyDev:   "Estudio y programación",
	model.ProfMultitask:  "Multitarea intensiva",
	model.ProfGaming1080: "Juegos en 1080p",
	model.ProfGaming1440: "Juegos en 1440p",
	model.ProfGaming4K:   "Juegos en 4K",
	model.ProfMedia:      "Edición de video o fotos",
	model.ProfAIChat:     "IA local: chat",
	model.ProfAITranscr:  "IA local: transcribir audio",
	model.ProfAIImage:    "IA local: generar imágenes",
	model.ProfLegacyLab:  "Laboratorio o software antiguo",
}

func profilesForGUI() []map[string]string {
	var out []map[string]string
	for _, p := range wizardProfiles {
		label := guiLabels[p.id]
		if label == "" {
			label = p.label
		}
		out = append(out, map[string]string{"id": string(p.id), "label": label})
	}
	return out
}

// stripTitle quita del titular un prefijo que repite el título («Guarda la plata: …»).
func stripTitle(headline, title string) string {
	if i := strings.Index(headline, ": "); i > 0 && strings.EqualFold(headline[:i], title) {
		rest := []rune(headline[i+2:])
		if len(rest) > 0 {
			rest[0] = []rune(strings.ToUpper(string(rest[0])))[0]
		}
		return string(rest)
	}
	return headline
}
