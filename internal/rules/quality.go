package rules

import (
	"fmt"
	"strings"

	"quelefalta/internal/model"
)

// assessQuality evalúa equilibrio, margen de expansión y adecuación al uso.
func assessQuality(inv *model.Inventory, req model.Request) model.QualityResult {
	balance := []string{}
	expansion := []string{}
	fitForUse := []string{}
	notRated := []string{}

	// ---------- EQUILIBRIO ----------
	// CPU vs GPU
	cpuClass := cpuPerformanceClass(inv)
	gpuClass, vram := gpuPerformanceClass(inv)

	// Usar vram para evitar variable no usada
	_ = vram

	if cpuClass >= 7 && gpuClass <= 3 {
		balance = append(balance, fmt.Sprintf("Desequilibrio: CPU clase %d (alta) con GPU clase %d (baja) → cuello de botella en gaming/IA", cpuClass, gpuClass))
	} else if gpuClass >= 7 && cpuClass <= 3 {
		balance = append(balance, fmt.Sprintf("Desequilibrio: GPU clase %d (alta) con CPU clase %d (baja) → CPU bottleneck", gpuClass, cpuClass))
	} else if absInt(cpuClass-gpuClass) <= 2 {
		balance = append(balance, fmt.Sprintf("Equilibrado: CPU clase %d, GPU clase %d", cpuClass, gpuClass))
	} else {
		balance = append(balance, fmt.Sprintf("Ligeramente desequilibrado: CPU %d vs GPU %d", cpuClass, gpuClass))
	}

	// RAM vs CPU
	ramClass := ramClass(inv.Memory.TotalGB.V)
	if cpuClass >= 6 && ramClass <= 3 {
		balance = append(balance, fmt.Sprintf("RAM insuficiente para CPU: CPU clase %d pero RAM clase %d (%.0f GB)", cpuClass, ramClass, inv.Memory.TotalGB.V))
	} else if ramClass >= 7 && cpuClass <= 3 {
		balance = append(balance, fmt.Sprintf("RAM abundante para CPU modesta: RAM clase %d vs CPU clase %d", ramClass, cpuClass))
	} else {
		balance = append(balance, fmt.Sprintf("RAM acorde a CPU: ambos clase ~%d", maxInt(cpuClass, ramClass)))
	}

	// Almacenamiento
	storageType := systemStorageType(inv)
	storageCl := storageClass(storageType)
	if cpuClass >= 5 && storageCl <= 2 {
		balance = append(balance, fmt.Sprintf("Almacenamiento frena al sistema: %s (clase %d) con CPU clase %d", storageType, storageCl, cpuClass))
	} else if storageCl >= 5 {
		balance = append(balance, fmt.Sprintf("Almacenamiento rápido (%s) acorde a CPU clase %d", storageType, cpuClass))
	}

	// ---------- MARGEN DE EXPANSIÓN ----------
	// RAM slots
	if inv.Machine.Type.V == "desktop" {
		freeSlots := inv.Memory.SlotsTotal.V - inv.Memory.SlotsUsed.V
		if inv.Memory.SlotsTotal.Known() && inv.Memory.SlotsUsed.Known() {
			if freeSlots > 0 {
				expansion = append(expansion, fmt.Sprintf("RAM: %.0f ranuras libres de %.0f totales", freeSlots, inv.Memory.SlotsTotal.V))
			} else {
				expansion = append(expansion, "RAM: sin ranuras libres (requiere reemplazo de módulos)")
			}
		} else if inv.Manual.FreeRAMSlots.Known() {
			expansion = append(expansion, fmt.Sprintf("RAM: %.0f ranuras libres (manual)", inv.Manual.FreeRAMSlots.V))
		} else {
			expansion = append(expansion, "RAM: ranuras libres desconocidas")
		}
	} else {
		expansion = append(expansion, "RAM: notebook/AIO - expansión limitada o nula (verificar manual)")
	}

	// RAM max capacity
	if inv.Manual.BoardMaxRAMGB.Known() {
		maxGB := inv.Manual.BoardMaxRAMGB.V
		current := inv.Memory.TotalGB.V
		if current < maxGB {
			expansion = append(expansion, fmt.Sprintf("RAM: margen hasta %.0f GB (actual %.0f GB, manual confirmado)", maxGB, current))
		} else {
			expansion = append(expansion, fmt.Sprintf("RAM: en máximo confirmado %.0f GB", maxGB))
		}
	} else if inv.Memory.MaxCapacityGB.Known() {
		maxGB := inv.Memory.MaxCapacityGB.V
		current := inv.Memory.TotalGB.V
		expansion = append(expansion, fmt.Sprintf("RAM: margen inferido hasta %.0f GB (actual %.0f GB, SMBIOS no confirmado)", maxGB, current))
	} else {
		expansion = append(expansion, "RAM: capacidad máxima desconocida")
	}

	// SSD slots
	m2Free := 0
	for _, slot := range inv.Manual.M2Slots {
		if slot.Free {
			m2Free++
		}
	}
	if m2Free > 0 {
		expansion = append(expansion, fmt.Sprintf("M.2: %d ranura(s) libre(s)", m2Free))
	} else if len(inv.Manual.M2Slots) > 0 {
		expansion = append(expansion, "M.2: sin ranuras libres")
	} else {
		expansion = append(expansion, "M.2: configuración desconocida")
	}

	// SATA ports
	if inv.Manual.FreeSATAPorts.Known() {
		if inv.Manual.FreeSATAPorts.V > 0 {
			expansion = append(expansion, fmt.Sprintf("SATA: %.0f puerto(s) libre(s)", inv.Manual.FreeSATAPorts.V))
		} else {
			expansion = append(expansion, "SATA: sin puertos libres")
		}
	}

	// GPU space
	if inv.Machine.Type.V == "desktop" {
		if inv.Manual.CaseGPUMaxLengthMM.Known() {
			expansion = append(expansion, fmt.Sprintf("GPU: gabinete admite hasta %.0f mm", inv.Manual.CaseGPUMaxLengthMM.V))
		}
		if inv.Manual.PSUWatts.Known() {
			expansion = append(expansion, fmt.Sprintf("Fuente: %.0fW declarados", inv.Manual.PSUWatts.V))
		} else {
			expansion = append(expansion, "Fuente: potencia desconocida (limita GPU)")
		}
	}

	// ---------- ADECUACIÓN AL USO ----------
	if len(req.Profiles) == 0 {
		fitForUse = append(fitForUse, "Sin perfiles solicitados para evaluar adecuación")
	} else {
		for _, pid := range req.Profiles {
			// Evaluación rápida por perfil
			switch pid {
			case model.ProfOffice:
				if inv.Memory.TotalGB.V >= 8 && hasSystemSSD(inv) {
					fitForUse = append(fitForUse, "Ofimática: ✓ bien equipado")
				} else {
					fitForUse = append(fitForUse, "Ofimática: ✗ necesita RAM/SSD")
				}
			case model.ProfStudyDev:
				if inv.Memory.TotalGB.V >= 16 && hasSystemSSD(inv) && inv.CPU.Threads.V >= 8 {
					fitForUse = append(fitForUse, "Programación: ✓ bien equipado")
				} else {
					fitForUse = append(fitForUse, "Programación: ▲ limitado (RAM/CPU/SSD)")
				}
			case model.ProfGaming1080, model.ProfGaming1440, model.ProfGaming4K:
				gpu := bestDedicatedGPU(inv)
				if gpu != nil && gpu.DedicatedVRAMGB.V >= 6 {
					fitForUse = append(fitForUse, fmt.Sprintf("Gaming %s: ✓ GPU dedicada %.1f GB VRAM", pid, gpu.DedicatedVRAMGB.V))
				} else {
					fitForUse = append(fitForUse, fmt.Sprintf("Gaming %s: ✗ GPU insuficiente", pid))
				}
			case model.ProfAIChat, model.ProfAIImage:
				gpu := bestDedicatedGPU(inv)
				if gpu != nil && gpu.DedicatedVRAMGB.V >= 8 {
					fitForUse = append(fitForUse, fmt.Sprintf("%s: ✓ VRAM %.1f GB", pid, gpu.DedicatedVRAMGB.V))
				} else {
					fitForUse = append(fitForUse, fmt.Sprintf("%s: ✗ VRAM insuficiente", pid))
				}
			case model.ProfLegacyLab:
				fitForUse = append(fitForUse, "Laboratorio: requiere verificación caso por caso (ver perfil)")
			}
		}
	}

	// ---------- NO VALORADO (sin mediciones) ----------
	notRated = append(notRated, "Temperaturas: sin sensores/mediciones → no valorado")
	notRated = append(notRated, "Estabilidad: sin test de carga → no valorado")
	if !inv.Manual.PSUWatts.Known() || inv.Manual.PSUWatts.V == 0 {
		notRated = append(notRated, "Calidad de fuente: modelo/eficiencia desconocidos → no valorado")
	} else {
		notRated = append(notRated, "Calidad de fuente: solo vatios declarados, sin medición de rizado/eficiencia → no valorado")
	}
	notRated = append(notRated, "Ruido: sin medición → no valorado")
	notRated = append(notRated, "Overclock/undervolt: no detectado → no valorado")

	// ---------- SCORE GLOBAL ----------
	// Un PC modesto bien armado puede ser "excelente" para ofimática
	score := "bueno"
	hasMajorImbalance := false
	for _, b := range balance {
		if strings.Contains(b, "Desequilibrio") {
			hasMajorImbalance = true
			break
		}
	}

	// Verificar si cumple bien para el perfil principal
	fitsPriority := true
	if req.Priority != "" {
		switch req.Priority {
		case model.ProfOffice:
			fitsPriority = inv.Memory.TotalGB.V >= 8 && hasSystemSSD(inv)
		case model.ProfStudyDev:
			fitsPriority = inv.Memory.TotalGB.V >= 16 && hasSystemSSD(inv) && inv.CPU.Threads.V >= 8
		case model.ProfGaming1080, model.ProfGaming1440, model.ProfGaming4K:
			gpu := bestDedicatedGPU(inv)
			fitsPriority = gpu != nil && gpu.DedicatedVRAMGB.V >= 6
		case model.ProfAIChat, model.ProfAIImage:
			gpu := bestDedicatedGPU(inv)
			fitsPriority = gpu != nil && gpu.DedicatedVRAMGB.V >= 8
		}
	}

	if !hasMajorImbalance && fitsPriority {
		score = "excelente"
	} else if hasMajorImbalance && !fitsPriority {
		score = "desequilibrado"
	} else if !fitsPriority {
		score = "desequilibrado"
	}
	// Si hay datos desconocidos críticos, bajar a "sin-datos" parcial
	if !inv.Memory.TotalGB.Known() || !inv.CPU.Cores.Known() || len(inv.Storage) == 0 {
		score = "sin-datos"
	}

	return model.QualityResult{
		Score:     score,
		Balance:   balance,
		Expansion: expansion,
		FitForUse: fitForUse,
		NotRated:  notRated,
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
