package rules

import (
	"testing"

	"quelefalta/internal/model"
)

func TestTierCalibration(t *testing.T) {
	tests := []struct {
		fixture string
		level   int
		nick    string
		limited string
	}{
		{"notebook-ram-soldada", 3, "Bote a remo", "ram"},
		{"desktop-oem-fuente-desconocida", 3, "Bote a remo", "cpu"},
		{"placa-requiere-bios", 3, "Bote a remo", "cpu"},
		{"ssd-m2-solo-sata", 3, "Bote a remo", "ram"},
		{"igpu-memoria-compartida", 5, "Velero", "ram"},
		{"oficina-cumple", 5, "Velero", "cpu"},
		{"laboratorio-windows-especifico", 2, "Balsa", "almacenamiento"},
		{"demo-ofimatica-ia", 3, "Bote a remo", "ram"},
	}

	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) {
			inv := loadFixture(t, tc.fixture)
			res := ClassifyTier(inv)

			t.Logf("%s: level=%d, limited_by=%s", tc.fixture, res.Level, res.LimitedBy)
			for _, r := range res.Reasons {
				t.Logf("  %s", r)
			}

			if res.Level != tc.level {
				t.Errorf("level=%d want %d", res.Level, tc.level)
			}
			if res.Nickname != tc.nick {
				t.Errorf("nickname=%q want %q", res.Nickname, tc.nick)
			}
			if res.LimitedBy != tc.limited {
				t.Errorf("limited_by=%q want %q", res.LimitedBy, tc.limited)
			}
			if res.RubricVersion != RubricVersion {
				t.Errorf("rubric_version=%s want %s", res.RubricVersion, RubricVersion)
			}
		})
	}
}

func TestTier_Unclassified_MissingData(t *testing.T) {
	// CPU sin nombre
	inv := &model.Inventory{
		CPU: model.CPU{
			Name:    model.Str{},
			Cores:   model.Num{},
			Threads: model.Num{},
		},
		Memory: model.Memory{
			TotalGB: model.Num{V: 16, P: model.Detected},
		},
		Storage: []model.Disk{{SizeGB: model.Num{V: 512, P: model.Detected}, System: model.Bool{V: true, P: model.Detected}}},
	}
	res := ClassifyTier(inv)
	if res.Level != 0 {
		t.Errorf("level=%d want 0 (unclassified)", res.Level)
	}
	if !res.Unclassified {
		t.Error("Unclassified=false want true")
	}
	if len(res.Missing) == 0 {
		t.Error("Missing vacío want datos faltantes")
	}
}

func TestRubric_Complete(t *testing.T) {
	rub := Rubric()
	if len(rub) != 10 {
		t.Errorf("rubric len=%d want 10", len(rub))
	}
	for i, level := range rub {
		expectedLevel := i + 1
		if level.Level != expectedLevel {
			t.Errorf("level[%d]=%d want %d", i, level.Level, expectedLevel)
		}
		// Verificar apodos exactos
		expectedNicknames := []string{"Tablón", "Balsa", "Bote a remo", "Lancha", "Velero", "Yate", "Crucero", "Portaaviones", "Transbordador espacial", "PC NASA"}
		if level.Nickname != expectedNicknames[i] {
			t.Errorf("nickname[%d]=%q want %q", i, level.Nickname, expectedNicknames[i])
		}
		if level.Description == "" {
			t.Errorf("level %d: description vacía", level.Level)
		}
		if len(level.Criteria) == 0 {
			t.Errorf("level %d: criteria vacío", level.Level)
		}
		if len(level.Workloads) == 0 {
			t.Errorf("level %d: workloads vacío", level.Level)
		}
		if len(level.Reference) == 0 {
			t.Errorf("level %d: reference vacío", level.Level)
		}
	}
}
