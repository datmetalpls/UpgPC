// Package advisor: escenarios mantener/mejorar/cambiar, ranking por presupuesto
// y decisión final. DUEÑO: Claude. La firma de Build es contrato con la CLI.
package advisor

import (
	"time"

	"quelefalta/internal/model"
	"quelefalta/internal/rules"
)

const AppVersion = "0.2.0"

// Build arma el informe completo. offers ya viene deduplicado por internal/market.
func Build(inv *model.Inventory, req model.Request, offers []model.Offer, sources []string) *model.Report {
	r := &model.Report{
		SchemaVersion: model.SchemaVersion,
		GeneratedAt:   time.Now().UTC(),
		AppVersion:    AppVersion,
		Inventory:     *inv,
		Request:       req,
		Profiles:      rules.EvaluateProfiles(inv, req),
		Tier:          rules.ClassifyTier(inv),
		Rubric:        rules.Rubric(),
		Quality:       rules.AssessQuality(inv, req),
		OS:            rules.EvaluateOS(inv),
		AI:            rules.EvaluateAI(inv, req),
		OfferSources:  sources,
		PerfMeasured:  inv.Bench != nil,
	}
	r.Recommendation = recommend(inv, req, offers, r)
	for _, o := range offers {
		if o.IsDemo {
			r.DemoData = true
		}
	}
	return r
}

// Simulate devuelve el informe del equipo con la pieza instalada (para «simular antes de comprar»).
func Simulate(inv *model.Inventory, req model.Request, c model.Candidate) (model.CompatResult, *model.Report) {
	cr := rules.EvaluateCandidate(inv, c)
	after := rules.ApplyCandidate(inv, c)
	return cr, Build(after, req, nil, nil)
}
