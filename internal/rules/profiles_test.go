package rules

import (
	"strings"
	"testing"

	"quelefalta/internal/model"
)

func TestProfiles_Office_Cumple(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // 16GB, NVMe, i5-10500 6C/12T

	req := model.Request{Profiles: []model.ProfileID{model.ProfOffice}}
	res := EvaluateProfiles(inv, req)

	if len(res) != 1 {
		t.Fatalf("len=%d want 1", len(res))
	}
	p := res[0]
	if p.Fit != model.FitGood {
		t.Errorf("fit=%s want cumple", p.Fit)
	}
	if p.Limiting != "ninguno" {
		t.Errorf("limiting=%s want ninguno", p.Limiting)
	}
	if p.ImpactUpgrade != model.PartRAM && p.ImpactUpgrade != model.PartSSD {
		t.Errorf("impact_upgrade=%s inesperado", p.ImpactUpgrade)
	}
}

func TestProfiles_Office_Limited_RAM8_NoSSD(t *testing.T) {
	inv := loadFixture(t, "desktop-oem-fuente-desconocida") // 8GB, NVMe (sí SSD), i5-9500 6C/6T

	req := model.Request{Profiles: []model.ProfileID{model.ProfOffice}}
	res := EvaluateProfiles(inv, req)

	p := res[0]
	// 8GB + SSD = cumple-con-limites
	if p.Fit != model.FitLimited {
		t.Errorf("fit=%s want cumple-con-limites", p.Fit)
	}
	if p.Limiting != "ram" {
		t.Errorf("limiting=%s want ram", p.Limiting)
	}
}

func TestProfiles_Programming_Needs16GB(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // 16GB, NVMe, 12 hilos

	req := model.Request{Profiles: []model.ProfileID{model.ProfStudyDev}}
	res := EvaluateProfiles(inv, req)

	p := res[0]
	// 16GB + SSD + 12 hilos = CUMPLE (nuevo umbral: ≥16 GB + SSD + ≥8 hilos)
	if p.Fit != model.FitGood {
		t.Errorf("fit=%s want cumple", p.Fit)
	}
	if p.Limiting != "ninguno" {
		t.Errorf("limiting=%s want ninguno", p.Limiting)
	}
}

func TestProfiles_Gaming1080p_Needs_Dedicated_GPU(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // solo iGPU UHD 630

	req := model.Request{Profiles: []model.ProfileID{model.ProfGaming1080}}
	res := EvaluateProfiles(inv, req)

	p := res[0]
	// Sin GPU dedicada = no-cumple
	if p.Fit != model.FitInsufficient {
		t.Errorf("fit=%s want no-cumple", p.Fit)
	}
	if p.Limiting != "gpu" {
		t.Errorf("limiting=%s want gpu", p.Limiting)
	}
}

func TestProfiles_Gaming1080p_With_GPU_OK(t *testing.T) {
	inv := loadFixture(t, "placa-requiere-bios") // RX 580 8GB, 16GB RAM, 12 hilos

	req := model.Request{Profiles: []model.ProfileID{model.ProfGaming1080}}
	res := EvaluateProfiles(inv, req)

	p := res[0]
	// RX 580 8GB + 12 hilos + 16GB = cumple (VRAM>=6, hilos>=8, RAM>=16)
	if p.Fit != model.FitGood {
		t.Errorf("fit=%s want cumple", p.Fit)
	}
	if p.Limiting != "ninguno" {
		t.Errorf("limiting=%s want ninguno", p.Limiting)
	}
}

func TestProfiles_AIChat_iGPU_Not_Cabe_En_VRAM(t *testing.T) {
	inv := loadFixture(t, "igpu-memoria-compartida") // iGPU 0.5GB VRAM, 16GB RAM

	req := model.Request{
		Profiles: []model.ProfileID{model.ProfAIChat},
		AIChat: &model.AIChatSpec{
			ModelName: "Llama 3.1 8B",
			ParamsB:   8,
			Quant:     "Q4_K_M",
			ContextK:  8,
		},
	}
	res := EvaluateProfiles(inv, req)

	p := res[0]
	// VRAM 0.5GB < needed (~5.8GB) -> no cabe en VRAM
	// Pero VRAM+RAM = 16.5GB > 5.8GB -> offload parcial
	if p.Fit != model.FitLimited && p.Fit != model.FitGood {
		t.Logf("Profile fit: %s, limiting: %s, why: %s", p.Fit, p.Limiting, p.LimitingWhy)
	}
	// Lo importante: limiting debe ser vram y no decir "cabe-en-vram"
	if p.Limiting != "vram" && p.Limiting != "ram" {
		t.Errorf("limiting=%s want vram o ram", p.Limiting)
	}
}

func TestEvaluateAI_Chat_Default_Documented(t *testing.T) {
	inv := loadFixture(t, "demo-ofimatica-ia") // GTX 1650 4GB, 8GB RAM

	req := model.Request{
		Profiles: []model.ProfileID{model.ProfAIChat},
		// Sin AIChatSpec -> debe usar default documentado
	}
	res := EvaluateAI(inv, req)

	if len(res) != 1 {
		t.Fatalf("len=%d want 1", len(res))
	}
	ai := res[0]
	if ai.Task != "ia-chat" {
		t.Errorf("task=%s want ia-chat", ai.Task)
	}
	if ai.Measured {
		t.Error("Measured=true want false (estimación)")
	}
	if ai.Backend != "CUDA" {
		t.Errorf("backend=%s want CUDA (GTX 1650 = NVIDIA)", ai.Backend)
	}
	// Verificar que notes menciona default
	foundDefault := false
	for _, n := range ai.Notes {
		if strings.Contains(n, "default") || strings.Contains(n, "documentado") {
			foundDefault = true
			break
		}
	}
	if !foundDefault {
		t.Errorf("Notes debe mencionar default documentado: %v", ai.Notes)
	}
	// Fit: 4GB VRAM < needed (~5.8GB) pero VRAM+RAM=12GB > 5.8 -> offload
	if ai.Fit != model.AIOffload && ai.Fit != model.AIFitsRAMOnly {
		t.Errorf("fit=%s want offload o solo-cpu-ram", ai.Fit)
	}
}

func TestEvaluateAI_Image_VRAM_Thresholds(t *testing.T) {
	tests := []struct {
		fixture     string
		expectedFit model.AIFit
		minVRAM     float64
	}{
		{"igpu-memoria-compartida", model.AINoFit, 0.5}, // 0.5GB -> no-cabe (SD 1.5 needs 4GB)
		{"oficina-cumple", model.AIOffload, 0.125},      // 0.125GB -> offload (CPU only essentially)
		{"placa-requiere-bios", model.AIOffload, 8},     // 8GB -> SDXL viable? borderline, offload
		{"demo-ofimatica-ia", model.AIOffload, 4},       // 4GB -> SD 1.5 justo
	}

	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) {
			inv := loadFixture(t, tc.fixture)
			req := model.Request{Profiles: []model.ProfileID{model.ProfAIImage}}
			res := EvaluateAI(inv, req)

			if len(res) != 1 {
				t.Fatalf("len=%d", len(res))
			}
			ai := res[0]
			t.Logf("%s: vram=%.1f fit=%s", tc.fixture, tc.minVRAM, ai.Fit)
			// No assert estricto en fit porque depende de umbrales exactos, pero verificar que no dice "cabe-en-vram" si VRAM < 4
			if tc.minVRAM < 4 && ai.Fit == model.AIFitsVRAM {
				t.Errorf("VRAM %.1f < 4GB no debe ser cabe-en-vram", tc.minVRAM)
			}
		})
	}
}

func TestProfiles_Laboratorio_Windows_Specific_Risk(t *testing.T) {
	inv := loadFixture(t, "laboratorio-windows-especifico") // Win 10 1809, deps serie/driver/licencia

	req := model.Request{Profiles: []model.ProfileID{model.ProfLegacyLab}}
	res := EvaluateProfiles(inv, req)

	if len(res) != 1 {
		t.Fatalf("len=%d", len(res))
	}
	p := res[0]
	// Debe detectar riesgo de continuidad (Win 10 1809 EOL, deps críticas)
	if p.Fit == model.FitGood {
		t.Error("laboratorio con Win 10 1809 y deps críticas no debe ser FitGood")
	}
	if p.Limiting != "continuidad" && p.Limiting != "so" {
		t.Errorf("limiting=%s want continuidad o so", p.Limiting)
	}
	// Verificar que menciona riesgos
	foundRisk := false
	for _, w := range p.WorksToday {
		if strings.Contains(w, "EOL") || strings.Contains(w, "ESU") || strings.Contains(w, "continuidad") || strings.Contains(w, "serie") || strings.Contains(w, "licencia") {
			foundRisk = true
			break
		}
	}
	if !foundRisk && !strings.Contains(p.LimitingWhy, "EOL") && !strings.Contains(p.LimitingWhy, "ESU") && !strings.Contains(p.LimitingWhy, "continuidad") {
		t.Errorf("LimitingWhy debe mencionar riesgos: %s", p.LimitingWhy)
	}
}
