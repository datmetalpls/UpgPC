package rules

// STUB TEMPORAL del arquitecto para que el resto compile. Nemotron lo reemplaza
// por la implementación real y BORRA este archivo.

import "quelefalta/internal/model"

func evaluateCandidate(inv *model.Inventory, c model.Candidate) model.CompatResult {
	return model.CompatResult{Candidate: c, Status: model.CompatInsufficient, Summary: "reglas no implementadas"}
}
func applyCandidate(inv *model.Inventory, c model.Candidate) *model.Inventory        { cp := *inv; return &cp }
func evaluateProfiles(inv *model.Inventory, req model.Request) []model.ProfileResult { return nil }
func classifyTier(inv *model.Inventory) model.TierResult {
	return model.TierResult{RubricVersion: RubricVersion, Unclassified: true}
}
func rubric() []model.TierLevel { return nil }
func assessQuality(inv *model.Inventory, req model.Request) model.QualityResult {
	return model.QualityResult{Score: "sin-datos"}
}
func evaluateOS(inv *model.Inventory) []model.OSResult                    { return nil }
func evaluateAI(inv *model.Inventory, req model.Request) []model.AIResult { return nil }
func ruleCatalog() []model.Rule                                           { return nil }
