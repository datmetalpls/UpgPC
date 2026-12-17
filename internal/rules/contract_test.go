package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"quelefalta/internal/model"
)

var allProfiles = []model.ProfileID{
	model.ProfOffice, model.ProfStudyDev, model.ProfMultitask, model.ProfGaming1080,
	model.ProfGaming1440, model.ProfGaming4K, model.ProfMedia, model.ProfAIChat,
	model.ProfAITranscr, model.ProfAIImage, model.ProfLegacyLab,
}

// Contrato: cada perfil devuelve un Fit válido, etiqueta y recurso limitante;
// la escala respeta 0..10 y las reglas nunca devuelven estados fuera del enum.
func TestContratoPerfilesYEscala(t *testing.T) {
	validFit := map[model.Fit]bool{model.FitGood: true, model.FitLimited: true, model.FitInsufficient: true, model.FitUnknown: true}
	files, _ := filepath.Glob(filepath.Join("..", "..", "testdata", "fixtures", "*.json"))
	if len(files) < 8 {
		t.Fatalf("se esperaban ≥ 8 fixtures, hay %d", len(files))
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		if _, err := os.Stat(f); err != nil {
			t.Fatal(err)
		}
		inv := loadFixture(t, name)
		res := EvaluateProfiles(inv, model.Request{Profiles: allProfiles})
		if len(res) != len(allProfiles) {
			t.Errorf("%s: %d perfiles, want %d", name, len(res), len(allProfiles))
		}
		for _, p := range res {
			if !validFit[p.Fit] {
				t.Errorf("%s/%s: Fit inválido %q", name, p.Profile, p.Fit)
			}
			if p.Label == "" {
				t.Errorf("%s/%s: sin etiqueta", name, p.Profile)
			}
			if !p.Estimated && inv.Bench == nil {
				t.Errorf("%s/%s: sin benchmark debe marcarse estimado", name, p.Profile)
			}
		}
		tier := ClassifyTier(inv)
		if tier.Level < 0 || tier.Level > 10 || (tier.Unclassified != (tier.Level == 0)) {
			t.Errorf("%s: nivel inválido %+v", name, tier)
		}
	}
}
