package rules

import (
	"strings"
	"testing"

	"quelefalta/internal/model"
)

func TestEvaluateCandidate_RAM_Soldada_Notebook(t *testing.T) {
	inv := loadFixture(t, "notebook-ram-soldada")

	// Intentar añadir SO-DIMM DDR4 16GB a notebook con RAM soldada LPDDR4X
	c := model.Candidate{
		Kind:  model.PartRAM,
		Model: "Crucial DDR4 3200 SO-DIMM",
		Spec: model.PartSpec{
			CapacityGB: 16,
			Modules:    1,
			MemType:    "DDR4",
			FormFactor: "SO-DIMM",
		},
	}

	res := EvaluateCandidate(inv, c)

	// Debe ser INCOMPATIBLE: factor de forma (SO-DIMM vs soldada) y soldada
	if res.Status != model.CompatIncompatible {
		t.Errorf("status=%s want incompatible", res.Status)
	}

	// Verificar checks clave
	foundFormFactor := false
	foundSoldered := false
	for _, ch := range res.Checks {
		if ch.RuleID == "ram.form_factor" && ch.Status == model.CompatIncompatible {
			foundFormFactor = true
		}
		if ch.RuleID == "ram.soldered" && ch.Status == model.CompatIncompatible {
			foundSoldered = true
		}
	}
	if !foundFormFactor {
		t.Error("falta check ram.form_factor incompatible")
	}
	if !foundSoldered {
		t.Error("falta check ram.soldered incompatible")
	}
}

func TestEvaluateCandidate_RAM_DIMM_Desktop_OK(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // desktop, 2 DIMM usadas de 2, 16GB DDR4

	// Añadir kit 2x16GB DDR4 DIMM (32GB total) -> requiere reemplazo
	c := model.Candidate{
		Kind:  model.PartRAM,
		Model: "Kingston Fury Beast DDR4 3200",
		Spec: model.PartSpec{
			CapacityGB: 32,
			Modules:    2,
			MemType:    "DDR4",
			FormFactor: "DIMM",
		},
	}

	res := EvaluateCandidate(inv, c)

	t.Logf("Checks:")
	for _, ch := range res.Checks {
		t.Logf("  %s: %s - %s", ch.RuleID, ch.Status, ch.Reason)
	}

	// Debe ser INFO-INSUFICIENTE: slots condicional (reemplazo) pero max_capacity desconocido
	// info-insuficiente > condicional en la jerarquía de peor estado
	if res.Status != model.CompatInsufficient {
		t.Errorf("status=%s want info-insuficiente (max_capacity desconocido)", res.Status)
	}

	foundSlots := false
	for _, ch := range res.Checks {
		if ch.RuleID == "ram.slots" && ch.Status == model.CompatConditional {
			foundSlots = true
			if ch.Condition == "" {
				t.Error("ram.slots condicional debe tener Condition explicando reemplazo")
			}
		}
	}
	if !foundSlots {
		t.Error("falta check ram.slots condicional por reemplazo")
	}

	// Verificar que max_capacity es info-insuficiente con pregunta
	foundMaxCap := false
	for _, ch := range res.Checks {
		if ch.RuleID == "ram.max_capacity" && ch.Status == model.CompatInsufficient {
			foundMaxCap = true
			if ch.Question == "" {
				t.Error("ram.max_capacity info-insuficiente debe tener Question")
			}
		}
	}
	if !foundMaxCap {
		t.Error("falta check ram.max_capacity info-insuficiente")
	}
}

func TestEvaluateCandidate_SSD_M2_Solo_SATA_Incompatible_NVMe(t *testing.T) {
	inv := loadFixture(t, "ssd-m2-solo-sata") // notebook, M.2 solo SATA confirmado en manual

	// NVMe en ranura solo SATA
	c := model.Candidate{
		Kind:  model.PartSSD,
		Model: "Kingston NV3 1TB",
		Spec: model.PartSpec{
			CapacityGB: 1000,
			FormFactor: "M.2 2280",
			Interface:  "NVMe",
		},
	}

	res := EvaluateCandidate(inv, c)

	if res.Status != model.CompatIncompatible {
		t.Errorf("status=%s want incompatible", res.Status)
	}

	foundInterface := false
	for _, ch := range res.Checks {
		if ch.RuleID == "ssd.interface" && ch.Status == model.CompatIncompatible {
			foundInterface = true
			if ch.Reason == "" {
				t.Error("ssd.interface incompatible debe tener Reason")
			}
		}
	}
	if !foundInterface {
		t.Error("falta check ssd.interface incompatible (NVMe en SATA-only)")
	}
}

func TestEvaluateCandidate_SSD_M2_Sin_Protocolo_InfoInsuficiente(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // desktop, sin M2Slots en manual

	// NVMe en ranura M.2 sin info de protocolos
	c := model.Candidate{
		Kind:  model.PartSSD,
		Model: "Generic NVMe",
		Spec: model.PartSpec{
			CapacityGB: 1000,
			FormFactor: "M.2 2280",
			Interface:  "NVMe",
		},
	}

	res := EvaluateCandidate(inv, c)

	// Debe ser info-insuficiente con pregunta
	if res.Status != model.CompatInsufficient {
		t.Errorf("status=%s want info-insuficiente", res.Status)
	}

	foundInterface := false
	for _, ch := range res.Checks {
		if ch.RuleID == "ssd.interface" && ch.Status == model.CompatInsufficient {
			foundInterface = true
			if ch.Question == "" {
				t.Error("ssd.interface info-insuficiente debe tener Question")
			}
		}
	}
	if !foundInterface {
		t.Error("falta check ssd.interface info-insuficiente (protocolos desconocidos)")
	}
}

func TestEvaluateCandidate_GPU_OEM_Fuente_Desconocida(t *testing.T) {
	inv := loadFixture(t, "desktop-oem-fuente-desconocida") // Dell OptiPlex SFF, fuente desconocida, OEM=true

	// RTX 3060 12GB: MinPSUW=550, PowerConn=8pin, Length=242mm, Slots=2
	c := model.Candidate{
		Kind:  model.PartGPU,
		Model: "NVIDIA GeForce RTX 3060 12GB",
		Spec: model.PartSpec{
			LengthMM:  242,
			Slots:     2,
			TDPW:      170,
			MinPSUW:   550,
			PowerConn: "8pin",
			VRAMGB:    12,
		},
	}

	res := EvaluateCandidate(inv, c)

	// Debe ser info-insuficiente (fuente desconocida)
	if res.Status != model.CompatInsufficient {
		t.Errorf("status=%s want info-insuficiente", res.Status)
	}

	foundPSU := false
	foundConn := false
	for _, ch := range res.Checks {
		if ch.RuleID == "gpu.psu_watts" && ch.Status == model.CompatInsufficient {
			foundPSU = true
			if ch.Question == "" {
				t.Error("gpu.psu_watts debe tener Question")
			}
			// Verificar que menciona 8 pines
			if !strings.Contains(ch.Question, "8 pin") && !strings.Contains(ch.Question, "8-pin") && !strings.Contains(ch.Question, "8pin") {
				t.Errorf("gpu.psu_watts Question debe mencionar conector 8 pines: %s", ch.Question)
			}
		}
		if ch.RuleID == "gpu.power_conn" && ch.Status == model.CompatInsufficient {
			foundConn = true
		}
	}
	if !foundPSU {
		t.Error("falta check gpu.psu_watts info-insuficiente")
	}
	if !foundConn {
		t.Error("falta check gpu.power_conn info-insuficiente")
	}

	// Verificar Requires: PSU (al menos uno con Watts=550)
	foundReqPSU := false
	for _, r := range res.Requires {
		if r.Kind == model.PartPSU {
			foundReqPSU = true
			t.Logf("Found Requires PSU: Watts=%d, Spec=%+v", r.Spec.Watts, r.Spec)
			if r.Spec.Watts == 550 {
				// Found the correct one
			}
		}
	}
	// Verify at least one has Watts=550
	has550 := false
	for _, r := range res.Requires {
		if r.Kind == model.PartPSU && r.Spec.Watts == 550 {
			has550 = true
			break
		}
	}
	if !has550 {
		t.Errorf("Ningún Requires PSU tiene Watts=550")
	}
	if !foundReqPSU {
		t.Error("falta Requires PSU para GPU")
	}
}

func TestEvaluateCandidate_CPU_BIOS_Condicional(t *testing.T) {
	inv := loadFixture(t, "placa-requiere-bios") // B450, BIOS 1820, Ryzen 5 5600 requiere 3002

	c := model.Candidate{
		Kind:  model.PartCPU,
		Model: "Ryzen 5 5600", // Debe coincidir exactamente con supported_cpus y cpu_min_bios
		Spec: model.PartSpec{
			Socket:  "AM4",
			Cores:   6,
			Threads: 12,
			TDPW:    65,
		},
	}

	res := EvaluateCandidate(inv, c)

	t.Logf("Checks:")
	for _, ch := range res.Checks {
		t.Logf("  %s: %s - %s", ch.RuleID, ch.Status, ch.Reason)
	}

	// Debe ser condicional por BIOS
	if res.Status != model.CompatConditional {
		t.Errorf("status=%s want condicional", res.Status)
	}

	foundBIOS := false
	for _, ch := range res.Checks {
		if ch.RuleID == "cpu.bios" && ch.Status == model.CompatConditional {
			foundBIOS = true
			if ch.Condition == "" {
				t.Error("cpu.bios condicional debe tener Condition")
			}
			// Debe mencionar BIOS 3002 y CPU actual
			if !strings.Contains(ch.Condition, "3002") {
				t.Errorf("cpu.bios Condition debe mencionar BIOS 3002: %s", ch.Condition)
			}
			if !strings.Contains(ch.Condition, "2600") && !strings.Contains(ch.Condition, "actual") {
				t.Errorf("cpu.bios Condition debe mencionar CPU actual: %s", ch.Condition)
			}
		}
	}
	if !foundBIOS {
		t.Error("falta check cpu.bios condicional")
	}

	// Requires: placa (socket igual AM4, no requiere) pero sí RAM si cambia DDR? No, misma DDR4.
	// No debería haber Requires de placa ni RAM.
	for _, r := range res.Requires {
		if r.Kind == model.PartBoard || r.Kind == model.PartRAM {
			t.Errorf("Requires inesperado: %s", r.Kind)
		}
	}
}

func TestEvaluateCandidate_CPU_Socket_Distinto_Requiere_Placa(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // LGA1200

	// CPU AM5 (Ryzen 7000)
	c := model.Candidate{
		Kind:  model.PartCPU,
		Model: "AMD Ryzen 7 7700X",
		Spec: model.PartSpec{
			Socket:  "AM5",
			Cores:   8,
			Threads: 16,
			TDPW:    105,
			MemType: "DDR5",
		},
	}

	res := EvaluateCandidate(inv, c)

	if res.Status != model.CompatIncompatible {
		t.Errorf("status=%s want incompatible (socket)", res.Status)
	}

	// Requires: placa + RAM (cambio DDR4->DDR5)
	foundBoard := false
	foundRAM := false
	for _, r := range res.Requires {
		if r.Kind == model.PartBoard {
			foundBoard = true
		}
		if r.Kind == model.PartRAM {
			foundRAM = true
		}
	}
	if !foundBoard {
		t.Error("falta Requires PartBoard para cambio de socket")
	}
	if !foundRAM {
		t.Error("falta Requires PartRAM para cambio DDR4->DDR5")
	}
}

func TestEvaluateCandidate_GPU_Notebook_Incompatible(t *testing.T) {
	inv := loadFixture(t, "notebook-ram-soldada") // notebook

	c := model.Candidate{
		Kind:  model.PartGPU,
		Model: "RTX 4060 Mobile", // aunque sea mobile, la regla es no hay ranura PCIe desktop
		Spec: model.PartSpec{
			LengthMM:  200,
			Slots:     2,
			TDPW:      115,
			MinPSUW:   450,
			PowerConn: "8pin",
			VRAMGB:    8,
		},
	}

	res := EvaluateCandidate(inv, c)

	if res.Status != model.CompatIncompatible {
		t.Errorf("status=%s want incompatible (notebook sin PCIe desktop)", res.Status)
	}

	foundSpace := false
	for _, ch := range res.Checks {
		if ch.RuleID == "gpu.physical_space" && ch.Status == model.CompatIncompatible {
			foundSpace = true
			if !strings.Contains(ch.Reason, "PCIe") && !strings.Contains(ch.Reason, "ranura") {
				t.Errorf("gpu.physical_space Reason debe mencionar PCIe/ranura: %s", ch.Reason)
			}
		}
	}
	if !foundSpace {
		t.Error("falta check gpu.physical_space incompatible en notebook")
	}
}

func TestApplyCandidate_RAM(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // 16GB (2x8) DDR4, 2 slots usados de 2

	c := model.Candidate{
		Kind:  model.PartRAM,
		Model: "Kingston 32GB 2x16",
		Spec: model.PartSpec{
			CapacityGB: 32,
			Modules:    2,
			MemType:    "DDR4",
			FormFactor: "DIMM",
		},
	}

	newInv := ApplyCandidate(inv, c)

	// Total debe ser 32GB (reemplazo)
	if newInv.Memory.TotalGB.V != 32 {
		t.Errorf("TotalGB=%.0f want 32 (reemplazo)", newInv.Memory.TotalGB.V)
	}

	// Módulos: 2 nuevos
	if len(newInv.Memory.Modules) != 2 {
		t.Errorf("modules=%d want 2", len(newInv.Memory.Modules))
	}

	// Provenance inferida
	if newInv.Memory.TotalGB.P != model.Inferred {
		t.Errorf("TotalGB provenance=%s want inferido", newInv.Memory.TotalGB.P)
	}
}

func TestApplyCandidate_SSD(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple")

	c := model.Candidate{
		Kind:  model.PartSSD,
		Model: "Samsung 990 Pro 2TB",
		Spec: model.PartSpec{
			CapacityGB: 2000,
			FormFactor: "M.2 2280",
			Interface:  "NVMe",
		},
	}

	newInv := ApplyCandidate(inv, c)

	// Debe tener 2 discos (original + nuevo)
	if len(newInv.Storage) != 2 {
		t.Errorf("storage count=%d want 2", len(newInv.Storage))
	}

	newDisk := newInv.Storage[1]
	if newDisk.SizeGB.V != 2000 {
		t.Errorf("new disk size=%.0f want 2000", newDisk.SizeGB.V)
	}
	if newDisk.Bus.V != "NVMe" {
		t.Errorf("new disk bus=%s want NVMe", newDisk.Bus.V)
	}
}

func TestApplyCandidate_GPU(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // solo iGPU UHD 630

	c := model.Candidate{
		Kind:  model.PartGPU,
		Model: "RTX 4070 12GB",
		Spec: model.PartSpec{
			VRAMGB:    12,
			TDPW:      200,
			MinPSUW:   650,
			PowerConn: "12VHPWR",
		},
	}

	newInv := ApplyCandidate(inv, c)

	// Debe tener 2 GPUs (iGPU + nueva dedicada)
	if len(newInv.GPUs) != 2 {
		t.Errorf("GPUs count=%d want 2", len(newInv.GPUs))
	}

	// Buscar la dedicada
	var dedicated *model.GPU
	for i := range newInv.GPUs {
		if newInv.GPUs[i].Kind.V == "dedicada" {
			dedicated = &newInv.GPUs[i]
			break
		}
	}
	if dedicated == nil {
		t.Fatal("no se encontró GPU dedicada en resultado")
	}
	if dedicated.DedicatedVRAMGB.V != 12 {
		t.Errorf("dedicated VRAM=%.1f want 12", dedicated.DedicatedVRAMGB.V)
	}
	if dedicated.Name.V != "RTX 4070 12GB" {
		t.Errorf("dedicated name=%s want RTX 4070 12GB", dedicated.Name.V)
	}
}

func TestApplyCandidate_CPU(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple") // i5-10500

	c := model.Candidate{
		Kind:  model.PartCPU,
		Model: "i7-10700",
		Spec: model.PartSpec{
			Cores:   8,
			Threads: 16,
			Socket:  "LGA1200",
		},
	}

	newInv := ApplyCandidate(inv, c)

	if newInv.CPU.Name.V != "i7-10700" {
		t.Errorf("CPU name=%s want i7-10700", newInv.CPU.Name.V)
	}
	if newInv.CPU.Cores.V != 8 {
		t.Errorf("CPU cores=%.0f want 8", newInv.CPU.Cores.V)
	}
	if newInv.CPU.Threads.V != 16 {
		t.Errorf("CPU threads=%.0f want 16", newInv.CPU.Threads.V)
	}
	if newInv.CPU.Socket.V != "LGA1200" {
		t.Errorf("CPU socket=%s want LGA1200", newInv.CPU.Socket.V)
	}
}

// Una oferta sin formato no es «incompatible»: falta información y se pregunta.
func TestRAMFormFactorSinDatoEnOferta(t *testing.T) {
	inv := &model.Inventory{}
	inv.Memory.FormFactor = model.Str{V: "DIMM", P: model.Detected}
	checks := checkRAMFormFactor(inv, model.Candidate{Kind: model.PartRAM, Spec: model.PartSpec{CapacityGB: 32}})
	if len(checks) != 1 || checks[0].Status != model.CompatInsufficient || checks[0].Question == "" {
		t.Fatalf("%+v", checks)
	}
}
