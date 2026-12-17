// Package rules: reglas explicables de compatibilidad, perfiles de uso,
// escala de 10 niveles, calidad de configuración, SO e IA local.
//
// DUEÑO: Nemotron. Las FIRMAS de este archivo son el contrato con el asesor
// (internal/advisor) y no deben cambiar. Las implementaciones pueden moverse
// a otros archivos del paquete.
//
// Principios no negociables:
//   - Nunca inventar watts, ranuras libres, RAM máxima ni espacio físico: si el
//     dato no es Known(), el check es CompatInsufficient con una Question concreta.
//   - Un dato Inferred no confirma compatibilidad: a lo sumo CompatConditional.
//   - Notebook / all-in-one: sin Manual.ModelEvidence confirmado, los
//     reemplazos internos (RAM, SSD, CPU) no pueden ser CompatConfirmed.
//   - VRAM dedicada nunca incluye SharedMemoryGB.
//   - Un conector M.2 por sí solo no confirma NVMe.
package rules

import "quelefalta/internal/model"

const RubricVersion = "2026.12-1"

// EvaluateCandidate valida una pieza concreta contra el inventario.
func EvaluateCandidate(inv *model.Inventory, c model.Candidate) model.CompatResult {
	return evaluateCandidate(inv, c)
}

// ApplyCandidate devuelve una COPIA del inventario simulando la pieza instalada
// (para «Simular antes de comprar»). Los datos resultantes usan Provenance Inferred.
func ApplyCandidate(inv *model.Inventory, c model.Candidate) *model.Inventory {
	return applyCandidate(inv, c)
}

// EvaluateProfiles evalúa cada perfil solicitado (y sólo esos), en el orden pedido.
func EvaluateProfiles(inv *model.Inventory, req model.Request) []model.ProfileResult {
	return evaluateProfiles(inv, req)
}

// ClassifyTier aplica la rúbrica versionada. Level 0 + Unclassified si faltan datos esenciales.
func ClassifyTier(inv *model.Inventory) model.TierResult { return classifyTier(inv) }

// Rubric publica los 10 niveles con descripción, criterios y cargas de ejemplo.
func Rubric() []model.TierLevel { return rubric() }

// AssessQuality evalúa equilibrio, margen de expansión y adecuación al uso.
func AssessQuality(inv *model.Inventory, req model.Request) model.QualityResult {
	return assessQuality(inv, req)
}

// EvaluateOS evalúa versiones concretas de Windows y Linux.
func EvaluateOS(inv *model.Inventory) []model.OSResult { return evaluateOS(inv) }

// EvaluateAI evalúa las tareas de IA local de los perfiles ia-* pedidos.
func EvaluateAI(inv *model.Inventory, req model.Request) []model.AIResult {
	return evaluateAI(inv, req)
}

// Rules lista los metadatos de todas las reglas (id, descripción, fuente fechada).
func Rules() []model.Rule { return ruleCatalog() }

// FitRank ordena Fit para comparar antes/después (mayor = mejor).
func FitRank(f model.Fit) int {
	switch f {
	case model.FitGood:
		return 3
	case model.FitLimited:
		return 2
	case model.FitInsufficient:
		return 1
	}
	return 0
}
