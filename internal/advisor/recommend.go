package advisor

import (
	"fmt"
	"sort"
	"strings"

	"quelefalta/internal/model"
	"quelefalta/internal/rules"
)

// Piezas que se evalúan como alternativa principal. Fuente, gabinete y
// refrigeración sólo entran como dependencias de otra pieza.
var primaryKinds = map[model.PartKind]bool{
	model.PartRAM: true, model.PartSSD: true, model.PartGPU: true,
	model.PartCPU: true, model.PartPC: true,
}

func priorityOf(req model.Request) model.ProfileID {
	if req.Priority != "" {
		return req.Priority
	}
	if len(req.Profiles) > 0 {
		return req.Profiles[0]
	}
	return model.ProfOffice
}

func findProfile(ps []model.ProfileResult, id model.ProfileID) *model.ProfileResult {
	for i := range ps {
		if ps[i].Profile == id {
			return &ps[i]
		}
	}
	return nil
}

func conditionOK(req model.Request, o model.Offer) bool {
	switch req.Condition {
	case "nuevo":
		return o.Condition == "nuevo"
	case "usado":
		return o.Condition == "usado" || o.Condition == "reacondicionado"
	}
	return true
}

func candidateOf(o model.Offer) model.Candidate {
	return model.Candidate{Kind: o.Kind, Model: o.Model, SKU: o.SKU, Spec: o.Spec}
}

// costOf devuelve el costo de una oferta incluido el despacho, y qué falta.
func costOf(o model.Offer) (int64, bool, []string) {
	p, _ := o.BestPrice()
	var missing []string
	complete := p > 0
	if p == 0 {
		missing = append(missing, fmt.Sprintf("precio de %s", o.Model))
	}
	if o.ShippingCLP == nil {
		complete = false
		missing = append(missing, fmt.Sprintf("despacho de %s (%s)", o.Model, o.Store))
	} else {
		p += *o.ShippingCLP
	}
	return p, complete, missing
}

func priceNote(o model.Offer) string {
	var parts []string
	if _, transfer := o.BestPrice(); transfer {
		parts = append(parts, "precio por transferencia")
		if o.PriceOtherCLP > 0 {
			parts = append(parts, fmt.Sprintf("con otros medios %s", CLP(o.PriceOtherCLP)))
		}
	} else if o.PriceOtherCLP > 0 {
		parts = append(parts, "precio con otros medios de pago")
	}
	if o.Stock != "disponible" {
		parts = append(parts, "stock no confirmado")
	}
	if o.Stale {
		parts = append(parts, "oferta antigua ("+o.QueriedAt+")")
	}
	if o.IsDemo {
		parts = append(parts, "DATO DE DEMOSTRACIÓN")
	}
	return strings.Join(parts, "; ")
}

// CLP formatea pesos chilenos: 150000 -> "$150.000".
func CLP(v int64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%d", v)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-$" + b.String()
	}
	return "$" + b.String()
}

// dependencyItems cotiza las piezas que el candidato arrastra (fuente, placa, RAM…).
func dependencyItems(cr model.CompatResult, offers []model.Offer, req model.Request) ([]model.LineItem, []string) {
	var items []model.LineItem
	var missing []string
	for _, rq := range cr.Requires {
		if !rq.Hard {
			continue
		}
		best := cheapestMatching(rq, offers, req)
		if best == nil {
			items = append(items, model.LineItem{Description: fmt.Sprintf("%s requerida: %s", rq.Kind, rq.Reason), Kind: rq.Kind, CostKnown: false, Note: "sin oferta cargada para esta dependencia"})
			missing = append(missing, fmt.Sprintf("%s (%s)", rq.Kind, rq.Reason))
			continue
		}
		c, ok, miss := costOf(*best)
		o := *best
		items = append(items, model.LineItem{Description: fmt.Sprintf("%s — %s", o.Model, rq.Reason), Kind: rq.Kind, Offer: &o, CostCLP: c, CostKnown: ok, Note: priceNote(o)})
		missing = append(missing, miss...)
	}
	return items, missing
}

func cheapestMatching(rq model.Requirement, offers []model.Offer, req model.Request) *model.Offer {
	var best *model.Offer
	var bestC int64
	for i := range offers {
		o := offers[i]
		if o.Kind != rq.Kind || !conditionOK(req, o) || o.Stock == "sin-stock" {
			continue
		}
		if rq.Spec.Watts > 0 && o.Spec.Watts < rq.Spec.Watts {
			continue
		}
		if rq.Spec.Socket != "" && !strings.EqualFold(o.Spec.Socket, rq.Spec.Socket) {
			continue
		}
		if rq.Spec.MemType != "" && !strings.EqualFold(o.Spec.MemType, rq.Spec.MemType) {
			continue
		}
		if rq.Spec.FormFactor != "" && o.Spec.FormFactor != "" && !strings.EqualFold(o.Spec.FormFactor, rq.Spec.FormFactor) {
			continue
		}
		c, _, _ := costOf(o)
		if c == 0 {
			continue
		}
		if best == nil || c < bestC {
			best, bestC = &offers[i], c
		}
	}
	return best
}

type evaluated struct {
	opt     model.Option
	items   []model.LineItem
	missing []string
	after   []model.ProfileResult
	gainAny []string // otros perfiles que mejoran
}

func evaluateOffer(inv *model.Inventory, req model.Request, o model.Offer, offers []model.Offer, before []model.ProfileResult, prio model.ProfileID) evaluated {
	cand := candidateOf(o)
	cr := rules.EvaluateCandidate(inv, cand)
	cost, complete, missing := costOf(o)
	oc := o
	items := []model.LineItem{{Description: o.Model + variantSuffix(o), Kind: o.Kind, Offer: &oc, CostCLP: cost, CostKnown: complete, Note: priceNote(o)}}
	depItems, depMissing := dependencyItems(cr, offers, req)
	for _, it := range depItems {
		items = append(items, it)
		cost += it.CostCLP
		if !it.CostKnown {
			complete = false
		}
	}
	missing = append(missing, depMissing...)
	if req.LaborCLP > 0 && o.Kind != model.PartPC {
		items = append(items, model.LineItem{Description: "Mano de obra de instalación", CostCLP: req.LaborCLP, CostKnown: true})
		cost += req.LaborCLP
	}
	if o.Kind == model.PartPC && req.MigrationCLP > 0 {
		items = append(items, model.LineItem{Description: "Migración de datos y programas", CostCLP: req.MigrationCLP, CostKnown: true})
		cost += req.MigrationCLP
	}
	if req.ExtraCLP > 0 {
		items = append(items, model.LineItem{Description: "Otros costos declarados", CostCLP: req.ExtraCLP, CostKnown: true})
		cost += req.ExtraCLP
	}

	afterInv := rules.ApplyCandidate(inv, cand)
	after := rules.EvaluateProfiles(afterInv, req)

	fb, fa := model.FitUnknown, model.FitUnknown
	if p := findProfile(before, prio); p != nil {
		fb = p.Fit
	}
	if p := findProfile(after, prio); p != nil {
		fa = p.Fit
	}
	impact, why := impactOf(fb, fa, findProfile(before, prio), findProfile(after, prio), o.Kind)
	var gains []string
	for _, b := range before {
		if a := findProfile(after, b.Profile); a != nil && rules.FitRank(a.Fit) > rules.FitRank(b.Fit) {
			gains = append(gains, fmt.Sprintf("%s: %s → %s", b.Label, FitLabel(b.Fit), FitLabel(a.Fit)))
		}
	}
	if impact == "nulo" && len(gains) > 0 {
		impact, why = "bajo", "no cambia la tarea prioritaria; mejora "+strings.Join(gains, ", ")
	}
	if cr.Status == model.CompatIncompatible {
		impact, why = "nulo", "incompatible con este equipo: "+cr.Summary
	}
	return evaluated{
		opt: model.Option{
			Kind: o.Kind, Title: o.Model + variantSuffix(o), Offer: &oc,
			TotalCLP: cost, TotalComplete: complete,
			WithinBudget: req.BudgetCLP <= 0 || cost <= req.BudgetCLP,
			Compat:       cr, FitBefore: fb, FitAfter: fa, Impact: impact, ImpactWhy: why,
		},
		items: items, missing: missing, after: after, gainAny: gains,
	}
}

func variantSuffix(o model.Offer) string {
	if o.Variant != "" && !strings.Contains(o.Model, o.Variant) {
		return " " + o.Variant
	}
	return ""
}

// FitLabel: texto legible de un Fit.
func FitLabel(f model.Fit) string {
	switch f {
	case model.FitGood:
		return "cumple"
	case model.FitLimited:
		return "cumple con límites"
	case model.FitInsufficient:
		return "no cumple"
	}
	return "sin datos"
}

func impactOf(fb, fa model.Fit, pb, pa *model.ProfileResult, kind model.PartKind) (string, string) {
	d := rules.FitRank(fa) - rules.FitRank(fb)
	switch {
	case fb == model.FitUnknown || fa == model.FitUnknown:
		return "nulo", "no hay datos suficientes para estimar el efecto en la tarea prioritaria"
	case d >= 2 || (d == 1 && fa == model.FitGood):
		return "alto", fmt.Sprintf("la tarea prioritaria pasa de «%s» a «%s»", FitLabel(fb), FitLabel(fa))
	case d == 1:
		return "medio", fmt.Sprintf("la tarea prioritaria pasa de «%s» a «%s»", FitLabel(fb), FitLabel(fa))
	}
	if pb != nil && pa != nil && pb.Limiting != pa.Limiting && pb.Limiting != "ninguno" && string(kind) == pb.Limiting {
		return "bajo", fmt.Sprintf("alivia el recurso limitante (%s) pero la tarea sigue en «%s»", ResourceLabel(pb.Limiting), FitLabel(fa))
	}
	return "nulo", fmt.Sprintf("la tarea prioritaria sigue en «%s»", FitLabel(fa))
}

var impactRank = map[string]int{"alto": 3, "medio": 2, "bajo": 1, "nulo": 0}
var compatRank = map[model.CompatStatus]int{
	model.CompatConfirmed: 3, model.CompatConditional: 2, model.CompatInsufficient: 1, model.CompatIncompatible: 0,
}

func recommend(inv *model.Inventory, req model.Request, offers []model.Offer, r *model.Report) model.Recommendation {
	prio := priorityOf(req)
	before := r.Profiles
	pb := findProfile(before, prio)
	prioLabel := string(prio)
	if pb != nil && pb.Label != "" {
		prioLabel = pb.Label
	}

	// 1. Evaluar cada oferta candidata, quedándose con la más barata por modelo+variante+condición.
	bestByKey := map[string]evaluated{}
	for _, o := range offers {
		if !primaryKinds[o.Kind] || !conditionOK(req, o) {
			continue
		}
		ev := evaluateOffer(inv, req, o, offers, before, prio)
		key := strings.ToLower(string(o.Kind) + "|" + firstNonEmpty(o.SKU, o.Model) + "|" + o.Variant + "|" + o.Condition)
		if cur, ok := bestByKey[key]; !ok || better(ev, cur) {
			bestByKey[key] = ev
		}
	}
	evs := make([]evaluated, 0, len(bestByKey))
	for _, ev := range bestByKey {
		evs = append(evs, ev)
	}
	sort.SliceStable(evs, func(i, j int) bool { return less(evs[i], evs[j]) })
	opts := []model.Option{}
	for i := range evs {
		evs[i].opt.Rank = i + 1
		opts = append(opts, evs[i].opt)
	}

	rec := model.Recommendation{Options: opts}

	// 2. Escenarios.
	keep := keepScenario(before, req)
	var up *evaluated
	for i := range evs {
		e := &evs[i]
		if e.opt.Kind == model.PartPC || e.opt.Compat.Status == model.CompatIncompatible || impactRank[e.opt.Impact] == 0 || stockOut(e.opt.Offer) {
			continue
		}
		up = e
		break
	}
	var repl *evaluated
	for i := range evs {
		e := &evs[i]
		if e.opt.Kind == model.PartPC && e.opt.Compat.Status != model.CompatIncompatible && !stockOut(e.opt.Offer) {
			repl = e
			break
		}
	}
	rec.Scenarios = []model.Scenario{keep, upgradeScenario(up, req), replaceScenario(repl, req)}

	// 3. Decisión.
	continuity := req.ContinuityPriority && len(inv.Deps) > 0
	switch {
	case pb == nil || pb.Fit == model.FitUnknown:
		rec.Decision = model.DecWaitVerify
		rec.Headline = "Esperar y verificar: faltan datos para evaluar " + prioLabel
		rec.Reason = "El inventario no tiene los datos esenciales para saber si el equipo cumple la tarea prioritaria."
		rec.Confidence = "baja"
		rec.WouldChangeIf = "Completar los datos faltantes (ver «Qué falta verificar»)."
	case up != nil && up.opt.WithinBudget && impactRank[up.opt.Impact] >= 2 && !(continuity && riskyForContinuity(up.opt.Kind)):
		rec.Primary = &up.opt
		rec.EstimatedCLP, rec.CostComplete = up.opt.TotalCLP, up.opt.TotalComplete
		switch up.opt.Compat.Status {
		case model.CompatInsufficient:
			rec.Decision = model.DecWaitVerify
			rec.Headline = fmt.Sprintf("Esperar y verificar antes de comprar %s", up.opt.Title)
			rec.Reason = fmt.Sprintf("Sería el cambio con más impacto en %s (%s), pero falta información para confirmar que es compatible.", prioLabel, up.opt.ImpactWhy)
			rec.Confidence = "baja"
		default:
			rec.Decision = model.DecUpgrade
			rec.Headline = fmt.Sprintf("Mejorar: compra primero %s", up.opt.Title)
			rec.Reason = fmt.Sprintf("Es el cambio mínimo útil para %s: %s. Recurso limitante hoy: %s.", prioLabel, up.opt.ImpactWhy, limitingText(pb))
			rec.Confidence = confidence(up)
		}
		rec.WouldChangeIf = wouldChange(up, evs, prioLabel)
	case repl != nil && repl.opt.WithinBudget && impactRank[repl.opt.Impact] >= 2 && !continuity:
		rec.Primary = &repl.opt
		rec.Decision = model.DecReplace
		rec.EstimatedCLP, rec.CostComplete = repl.opt.TotalCLP, repl.opt.TotalComplete
		rec.Headline = "Cambiar de equipo: " + repl.opt.Title
		rec.Reason = fmt.Sprintf("Ninguna pieza individual mejora de forma útil %s dentro del presupuesto; el equipo nuevo sí (%s).", prioLabel, repl.opt.ImpactWhy)
		rec.Confidence = confidence(repl)
		rec.WouldChangeIf = "Si aparece una pieza compatible que resuelva el recurso limitante por menos dinero."
	case len(evs) == 0 && pb.Fit != model.FitGood && !continuity:
		// Sin cotizaciones no se puede decir «las opciones no mejoran»: no hay opciones.
		rec.Decision = model.DecWaitVerify
		what := PartLabel(pb.ImpactUpgrade)
		rec.Headline = "Antes de comprar, cotiza " + what
		rec.Reason = fmt.Sprintf("Para %s hoy limita %s. Sin cotizaciones cargadas no puedo calcular el costo ni confirmar la compatibilidad de un modelo concreto.", prioLabel, limitingText(pb))
		if pb.ImpactWhy != "" {
			rec.Reason += " " + pb.ImpactWhy + "."
		}
		rec.Confidence = "baja"
		rec.WouldChangeIf = "Al cargar ofertas concretas (CSV) se calcula el costo total y se valida la compatibilidad de cada modelo."
	case continuity && pb.Fit != model.FitGood:
		rec.Decision = model.DecWaitVerify
		rec.Headline = "Esperar y verificar: la continuidad operativa es prioritaria"
		rec.Reason = "El equipo tiene dependencias críticas (" + depsText(inv) + "). Cualquier cambio de plataforma o sistema debe validarse primero con el proveedor del software o instrumento."
		rec.Confidence = "media"
		rec.WouldChangeIf = "Si el proveedor certifica el software y drivers en el hardware/SO nuevo, o si se puede replicar el equipo para probar."
	case pb.Fit == model.FitGood:
		rec.Decision = model.DecSaveMoney
		rec.Headline = "Guarda la plata: tu PC ya cumple para " + prioLabel
		rec.Reason = "La tarea prioritaria ya funciona bien con el equipo actual" + extraUseful(evs) + "."
		rec.Confidence = "alta"
		if inv.Bench == nil {
			rec.Confidence = "media"
			rec.Reason += " (rendimiento estimado, no medido)"
		}
		rec.WouldChangeIf = "Si cambia el uso (otro perfil prioritario) o el equipo empieza a quedarse corto en la práctica."
	default:
		rec.Decision = model.DecSaveMoney
		rec.Headline = "Guarda la plata: las opciones disponibles no mejoran de forma útil " + prioLabel
		rec.Reason = fmt.Sprintf("Ninguna oferta cargada que quepa en %s mejora la tarea prioritaria. Recurso limitante: %s.", CLP(req.BudgetCLP), limitingText(pb))
		rec.Confidence = "media"
		rec.WouldChangeIf = wouldChangeSave(pb, evs, req)
	}
	if rec.Decision == model.DecKeep || rec.Decision == model.DecSaveMoney {
		rec.CostComplete = true
	}

	// 4. Datos demo / antiguos bajan la confianza del costo.
	if rec.Primary != nil && rec.Primary.Offer != nil && (rec.Primary.Offer.IsDemo || rec.Primary.Offer.Stale) && rec.Confidence == "alta" {
		rec.Confidence = "media"
	}

	rec.Pending = pending(inv, rec, up, req)
	return rec
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func stockOut(o *model.Offer) bool { return o != nil && o.Stock == "sin-stock" }

func reliable(o *model.Offer) bool { return o != nil && o.Stock == "disponible" && !o.Stale }

func better(a, b evaluated) bool {
	if a.opt.TotalComplete != b.opt.TotalComplete {
		return a.opt.TotalComplete
	}
	return a.opt.TotalCLP < b.opt.TotalCLP
}

// less: orden de «Tengo $X, ¿qué cambio primero?».
func less(a, b evaluated) bool {
	ai, bi := a.opt.Compat.Status == model.CompatIncompatible, b.opt.Compat.Status == model.CompatIncompatible
	if ai != bi {
		return !ai
	}
	if so, sb := stockOut(a.opt.Offer), stockOut(b.opt.Offer); so != sb {
		return !so
	}
	if a.opt.WithinBudget != b.opt.WithinBudget {
		return a.opt.WithinBudget
	}
	if impactRank[a.opt.Impact] != impactRank[b.opt.Impact] {
		return impactRank[a.opt.Impact] > impactRank[b.opt.Impact]
	}
	// Con igual impacto: oferta confiable (stock confirmado y vigente) antes que barata.
	if ra, rb := reliable(a.opt.Offer), reliable(b.opt.Offer); ra != rb {
		return ra
	}
	// Luego la que mejora más usos secundarios (p. ej. IA local ocasional).
	if len(a.gainAny) != len(b.gainAny) {
		return len(a.gainAny) > len(b.gainAny)
	}
	if compatRank[a.opt.Compat.Status] != compatRank[b.opt.Compat.Status] {
		return compatRank[a.opt.Compat.Status] > compatRank[b.opt.Compat.Status]
	}
	return a.opt.TotalCLP < b.opt.TotalCLP
}

func riskyForContinuity(k model.PartKind) bool {
	return k == model.PartCPU || k == model.PartPC || k == model.PartBoard || k == model.PartGPU
}

func confidence(e *evaluated) string {
	switch {
	case e.opt.Compat.Status == model.CompatConfirmed && e.opt.TotalComplete:
		return "alta"
	case e.opt.Compat.Status == model.CompatInsufficient:
		return "baja"
	}
	return "media"
}

func limitingText(p *model.ProfileResult) string {
	if p == nil || p.Limiting == "" {
		return "sin determinar"
	}
	if p.LimitingWhy != "" {
		return ResourceLabel(p.Limiting) + " (" + p.LimitingWhy + ")"
	}
	return ResourceLabel(p.Limiting)
}

func depsText(inv *model.Inventory) string {
	var s []string
	for _, d := range inv.Deps {
		s = append(s, d.Name+": "+d.Requirement)
	}
	return strings.Join(s, "; ")
}

func extraUseful(evs []evaluated) string {
	for _, e := range evs {
		if e.opt.WithinBudget && impactRank[e.opt.Impact] > 0 && e.opt.Compat.Status != model.CompatIncompatible {
			return "; las ofertas cargadas sólo mejorarían usos secundarios (p. ej. " + e.opt.Title + ": " + e.opt.ImpactWhy + ")"
		}
	}
	return ""
}

func wouldChange(up *evaluated, evs []evaluated, prioLabel string) string {
	var parts []string
	n := 0
	for _, c := range up.opt.Compat.Checks {
		if c.Status == model.CompatConditional || c.Status == model.CompatInsufficient {
			n++
		}
	}
	if n > 0 {
		if n == 1 {
			parts = append(parts, "si la verificación pendiente sale negativa (ver «Qué falta verificar»)")
		} else {
			parts = append(parts, fmt.Sprintf("si alguna de las %d verificaciones pendientes sale negativa (ver «Qué falta verificar»)", n))
		}
	}
	if !up.opt.TotalComplete {
		parts = append(parts, "si el costo final (despacho u otros) deja la compra fuera del presupuesto")
	}
	if up.opt.Offer != nil && up.opt.Offer.IsDemo {
		parts = append(parts, "si los precios reales difieren de los de demostración")
	}
	if len(parts) == 0 {
		return "Si aparece una opción de mayor impacto en " + prioLabel + " dentro del presupuesto."
	}
	return "Cambiaría " + strings.Join(parts, "; ") + "."
}

func wouldChangeSave(pb *model.ProfileResult, evs []evaluated, req model.Request) string {
	if pb != nil && pb.ImpactUpgrade != "" {
		for _, e := range evs {
			if e.opt.Kind == pb.ImpactUpgrade && !e.opt.WithinBudget && impactRank[e.opt.Impact] >= 2 {
				return fmt.Sprintf("Si el presupuesto sube a %s (%s) o aparece una oferta más barata de %s.", CLP(e.opt.TotalCLP), e.opt.Title, pb.ImpactUpgrade)
			}
		}
		return fmt.Sprintf("Si cargas una cotización de %s compatible que quepa en %s.", pb.ImpactUpgrade, CLP(req.BudgetCLP))
	}
	return "Si cargas cotizaciones de las piezas que limitan la tarea prioritaria."
}

func keepScenario(before []model.ProfileResult, req model.Request) model.Scenario {
	s := model.Scenario{Kind: model.DecKeep, Title: "Mantener el PC como está", TotalComplete: true, WithinBudget: true, Available: true}
	for _, p := range before {
		switch p.Fit {
		case model.FitGood:
			s.Covers = append(s.Covers, p.Label+": cumple")
		case model.FitLimited:
			s.Covers = append(s.Covers, p.Label+": cumple con límites")
			s.RemainingLimits = append(s.RemainingLimits, fmt.Sprintf("%s: limitado por %s", p.Label, firstNonEmpty(p.LimitingWhy, ResourceLabel(p.Limiting))))
		case model.FitInsufficient:
			s.RemainingLimits = append(s.RemainingLimits, fmt.Sprintf("%s: no cumple (%s)", p.Label, firstNonEmpty(p.LimitingWhy, p.Limiting)))
		default:
			s.RemainingLimits = append(s.RemainingLimits, p.Label+": sin datos suficientes")
		}
	}
	return s
}

func upgradeScenario(up *evaluated, req model.Request) model.Scenario {
	s := model.Scenario{Kind: model.DecUpgrade, Title: "Mejorar una pieza"}
	if up == nil {
		s.Note = "Ninguna oferta cargada mejora la tarea prioritaria de forma compatible."
		return s
	}
	s.Available = true
	s.Title = "Mejorar: " + up.opt.Title
	s.Items = up.items
	s.TotalCLP, s.TotalComplete, s.MissingCosts = up.opt.TotalCLP, up.opt.TotalComplete, up.missing
	s.WithinBudget = up.opt.WithinBudget
	cr := up.opt.Compat
	s.Compat = &cr
	s.Covers = append(s.Covers, up.opt.ImpactWhy)
	s.Covers = append(s.Covers, up.gainAny...)
	for _, p := range up.after {
		if p.Fit != model.FitGood {
			s.RemainingLimits = append(s.RemainingLimits, fmt.Sprintf("%s: %s (%s)", p.Label, FitLabel(p.Fit), firstNonEmpty(p.LimitingWhy, p.Limiting)))
		}
	}
	return s
}

func replaceScenario(r *evaluated, req model.Request) model.Scenario {
	s := model.Scenario{Kind: model.DecReplace, Title: "Cambiar de equipo o plataforma"}
	if r == nil {
		s.Note = "No hay cotizaciones de equipo completo cargadas: agrega una fila tipo «equipo» al CSV para comparar con costo completo."
		return s
	}
	s.Available = true
	s.Title = "Cambiar a: " + r.opt.Title
	s.Items = r.items
	s.TotalCLP, s.TotalComplete, s.MissingCosts = r.opt.TotalCLP, r.opt.TotalComplete, r.missing
	s.WithinBudget = r.opt.WithinBudget
	cr := r.opt.Compat
	s.Compat = &cr
	s.Covers = append(s.Covers, r.opt.ImpactWhy)
	s.Covers = append(s.Covers, r.gainAny...)
	return s
}

func pending(inv *model.Inventory, rec model.Recommendation, up *evaluated, req model.Request) []model.PendingCheck {
	out := []model.PendingCheck{}
	seen := map[string]bool{}
	add := func(q, why, blocks string) {
		if q == "" || seen[q] {
			return
		}
		seen[q] = true
		out = append(out, model.PendingCheck{Question: q, Why: why, Blocks: blocks})
	}
	if rec.Primary == nil && len(rec.Options) == 0 && rec.Decision == model.DecWaitVerify && !req.ContinuityPriority {
		add("Consigue una cotización (modelo exacto, tienda, precio y despacho) y cárgala como CSV.", "Sin ofertas no se puede calcular el costo ni validar la compatibilidad de un modelo concreto.", "cualquier compra")
	}
	if rec.Primary != nil {
		title := rec.Primary.Title
		for _, c := range rec.Primary.Compat.Checks {
			switch c.Status {
			case model.CompatInsufficient:
				add(firstNonEmpty(c.Question, c.Reason), c.Reason, title)
			case model.CompatConditional:
				add(firstNonEmpty(c.Question, "Confirma: "+c.Condition), c.Reason, title)
			}
		}
		if o := rec.Primary.Offer; o != nil {
			if o.ShippingCLP == nil {
				add(fmt.Sprintf("¿Cuánto cuesta el despacho de %s a %s?", o.Store, firstNonEmpty(req.Region, "tu comuna")), "Sin despacho el costo final está incompleto.", title)
			}
			if o.Stock != "disponible" {
				add(fmt.Sprintf("Confirma stock de %s en %s.", o.Model, o.Store), "El stock informado no está confirmado.", title)
			}
			if o.Stale {
				add(fmt.Sprintf("Vuelve a consultar el precio de %s (consulta del %s).", o.Model, o.QueriedAt), "La oferta es antigua.", title)
			}
			if o.IsDemo {
				add("Reemplaza los precios de demostración por una cotización real (CSV) antes de decidir.", "Los precios mostrados son de demostración, no de mercado.", title)
			}
			if _, transfer := o.BestPrice(); transfer && o.PriceOtherCLP > 0 {
				add(fmt.Sprintf("¿Pagarás por transferencia? Con otros medios %s cuesta %s.", o.Model, CLP(o.PriceOtherCLP)), "El precio mostrado es por transferencia.", title)
			}
		}
		for _, rq := range rec.Primary.Compat.Requires {
			if !rq.Hard {
				add(fmt.Sprintf("Verifica si necesitas %s: %s", rq.Kind, rq.Reason), "Podría ser necesaria una pieza adicional.", title)
			}
		}
	}
	if req.ContinuityPriority {
		for _, d := range inv.Deps {
			add(fmt.Sprintf("Confirma con el proveedor que «%s» sigue funcionando tras el cambio (%s).", d.Name, d.Requirement), "Continuidad operativa marcada como prioridad.", "cualquier cambio de hardware o sistema")
		}
		if len(inv.Deps) > 0 {
			add("Haz una imagen completa del disco antes de tocar el equipo.", "Permite volver atrás si algo deja de funcionar.", "")
		}
	}
	return out
}

// ResourceLabel: nombre legible del recurso limitante.
func ResourceLabel(s string) string {
	switch s {
	case "ram":
		return "memoria RAM"
	case "vram":
		return "memoria de video (VRAM)"
	case "gpu":
		return "tarjeta gráfica"
	case "cpu":
		return "procesador"
	case "so":
		return "sistema operativo"
	case "", "ninguno":
		return "ninguno"
	}
	return s
}

// PartLabel: nombre legible de un tipo de pieza.
func PartLabel(k model.PartKind) string {
	switch k {
	case model.PartRAM:
		return "memoria RAM"
	case model.PartSSD:
		return "un SSD"
	case model.PartGPU:
		return "una tarjeta gráfica"
	case model.PartCPU:
		return "un procesador"
	case model.PartPSU:
		return "una fuente de poder"
	case model.PartPC:
		return "un equipo nuevo"
	case "":
		return "la pieza que limita"
	}
	return string(k)
}
