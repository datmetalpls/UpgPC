package rules

import (
	"fmt"
	"regexp"
	"strings"

	"quelefalta/internal/model"
)

// ---------- RAM CHECKS ----------

func checkRAMFormFactor(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check
	currentFF := inv.Memory.FormFactor.V
	candidateFF := c.Spec.FormFactor

	ev := []model.Evidence{{
		Field:      "memory.form_factor",
		Value:      currentFF,
		Provenance: inv.Memory.FormFactor.P,
		Source:     inv.Memory.FormFactor.Src,
	}, {
		Field:      "candidate.spec.form_factor",
		Value:      candidateFF,
		Provenance: model.UserProvided,
		Source:     "oferta/especificación",
	}}

	if !inv.Memory.FormFactor.Known() {
		checks = append(checks, model.Check{
			RuleID:   "ram.form_factor",
			Status:   model.CompatInsufficient,
			Reason:   "No se pudo detectar el factor de forma de la RAM actual",
			Question: "¿Tu equipo usa DIMM (escritorio) o SO-DIMM (notebook)?",
			Evidence: ev,
		})
		return checks
	}
	// Sin formato en la oferta no se puede afirmar que sea incompatible.
	if candidateFF == "" {
		checks = append(checks, model.Check{
			RuleID:   "ram.form_factor",
			Status:   model.CompatInsufficient,
			Reason:   "La oferta no indica si el módulo es DIMM o SO-DIMM",
			Question: fmt.Sprintf("¿El módulo que miras es %s, como el de tu equipo?", currentFF),
			Evidence: ev,
		})
		return checks
	}

	// Notebook/AIO sin ModelEvidence: no confirmar
	if (inv.Machine.Type.V == "notebook" || inv.Machine.Type.V == "all-in-one") && !inv.Manual.ModelEvidence.Known() {
		if currentFF != candidateFF {
			checks = append(checks, model.Check{
				RuleID:   "ram.form_factor",
				Status:   model.CompatIncompatible,
				Reason:   fmt.Sprintf("Factor de forma incompatible: actual %s vs candidato %s", currentFF, candidateFF),
				Evidence: ev,
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "ram.form_factor",
				Status:   model.CompatInsufficient,
				Reason:   "Mismo factor de forma, pero sin confirmar modelo exacto del notebook/AIO",
				Question: "¿Cuál es el modelo/SKU exacto del equipo (para validar ranuras y límite)?",
				Evidence: ev,
			})
		}
		return checks
	}

	if currentFF != candidateFF {
		checks = append(checks, model.Check{
			RuleID:   "ram.form_factor",
			Status:   model.CompatIncompatible,
			Reason:   fmt.Sprintf("Factor de forma incompatible: actual %s vs candidato %s", currentFF, candidateFF),
			Evidence: ev,
		})
	} else {
		checks = append(checks, model.Check{
			RuleID:   "ram.form_factor",
			Status:   model.CompatConfirmed,
			Reason:   fmt.Sprintf("Factor de forma compatible: %s", currentFF),
			Evidence: ev,
		})
	}
	return checks
}

func checkRAMGeneration(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check
	currentType := inv.Memory.Type.V
	candidateType := c.Spec.MemType

	ev := []model.Evidence{{
		Field:      "memory.type",
		Value:      currentType,
		Provenance: inv.Memory.Type.P,
		Source:     inv.Memory.Type.Src,
	}, {
		Field:      "candidate.spec.mem_type",
		Value:      candidateType,
		Provenance: model.UserProvided,
		Source:     "oferta/especificación",
	}}

	if !inv.Memory.Type.Known() {
		checks = append(checks, model.Check{
			RuleID:   "ram.generation",
			Status:   model.CompatInsufficient,
			Reason:   "No se pudo detectar la generación de RAM actual",
			Question: "¿Es DDR3, DDR4 o DDR5?",
			Evidence: ev,
		})
		return checks
	}

	if currentType != candidateType {
		checks = append(checks, model.Check{
			RuleID:   "ram.generation",
			Status:   model.CompatIncompatible,
			Reason:   fmt.Sprintf("Generación incompatible: actual %s vs candidato %s", currentType, candidateType),
			Evidence: ev,
		})
	} else {
		checks = append(checks, model.Check{
			RuleID:   "ram.generation",
			Status:   model.CompatConfirmed,
			Reason:   fmt.Sprintf("Generación compatible: %s", currentType),
			Evidence: ev,
		})
	}
	return checks
}

func checkRAMSlots(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	slotsTotal := inv.Memory.SlotsTotal.V
	slotsUsed := inv.Memory.SlotsUsed.V
	freeSlots := slotsTotal - slotsUsed
	candidateModules := float64(c.Spec.Modules)

	ev := []model.Evidence{{
		Field:      "memory.slots_total",
		Value:      fmt.Sprintf("%.0f", slotsTotal),
		Provenance: inv.Memory.SlotsTotal.P,
		Source:     inv.Memory.SlotsTotal.Src,
	}, {
		Field:      "memory.slots_used",
		Value:      fmt.Sprintf("%.0f", slotsUsed),
		Provenance: inv.Memory.SlotsUsed.P,
		Source:     inv.Memory.SlotsUsed.Src,
	}, {
		Field:      "candidate.spec.modules",
		Value:      fmt.Sprintf("%.0f", candidateModules),
		Provenance: model.UserProvided,
		Source:     "oferta/especificación",
	}}

	// Si no se conoce el total de ranuras
	if !inv.Memory.SlotsTotal.Known() || !inv.Memory.SlotsUsed.Known() {
		// En notebook sin ModelEvidence, no podemos confirmar ranuras libres
		if inv.Machine.Type.V == "notebook" || inv.Machine.Type.V == "all-in-one" {
			if !inv.Manual.ModelEvidence.Known() {
				checks = append(checks, model.Check{
					RuleID:   "ram.slots",
					Status:   model.CompatInsufficient,
					Reason:   "No se pueden confirmar ranuras libres en notebook/AIO sin manual de servicio",
					Question: "¿Cuál es el modelo/SKU exacto del equipo?",
					Evidence: ev,
				})
				return checks
			}
		}
		// En desktop, si Manual.FreeRAMSlots está dado, usarlo
		if inv.Manual.FreeRAMSlots.Known() {
			freeSlots = inv.Manual.FreeRAMSlots.V
		} else {
			checks = append(checks, model.Check{
				RuleID:   "ram.slots",
				Status:   model.CompatInsufficient,
				Reason:   "No se pudo detectar ranuras totales/usadas",
				Question: "¿Cuántas ranuras de RAM tiene tu placa y cuántas están ocupadas?",
				Evidence: ev,
			})
			return checks
		}
	}

	// Verificar si hay ranuras libres suficientes
	if candidateModules > freeSlots {
		if candidateModules <= slotsTotal {
			// Cabe reemplazando módulos (aunque no haya ranuras libres)
			modulesToReplace := int(candidateModules - freeSlots)
			checks = append(checks, model.Check{
				RuleID:    "ram.slots",
				Status:    model.CompatConditional,
				Reason:    fmt.Sprintf("El kit tiene %.0f módulos pero solo hay %.0f ranuras libres; se asume reemplazo de %d módulo(s) existente(s)", candidateModules, freeSlots, modulesToReplace),
				Condition: fmt.Sprintf("Reemplazar %d módulo(s) actual(es)", modulesToReplace),
				Question:  fmt.Sprintf("Tu kit trae %.0f módulos y tienes %.0f ranura(s) libre(s): tendrás que retirar %d módulo(s) actual(es). ¿Te parece bien quedarte con %.0f GB en %.0f módulos?", candidateModules, freeSlots, modulesToReplace, c.Spec.CapacityGB, candidateModules),
				Evidence:  ev,
			})
		} else {
			// Más módulos que ranuras totales = incompatible
			checks = append(checks, model.Check{
				RuleID:   "ram.slots",
				Status:   model.CompatIncompatible,
				Reason:   fmt.Sprintf("El kit tiene %.0f módulos pero la placa solo tiene %.0f ranuras totales", candidateModules, slotsTotal),
				Evidence: ev,
			})
		}
	} else {
		checks = append(checks, model.Check{
			RuleID:   "ram.slots",
			Status:   model.CompatConfirmed,
			Reason:   fmt.Sprintf("Ranuras suficientes: %.0f libres de %.0f totales", freeSlots, slotsTotal),
			Evidence: ev,
		})
	}
	return checks
}

func checkRAMSoldered(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	// Verificar si la RAM actual es soldada (LPDDR o FormFactor=Row of chips/soldada)
	isSoldered := false
	solderedReason := ""
	for _, m := range inv.Memory.Modules {
		if m.Soldered.Known() && m.Soldered.V {
			isSoldered = true
			solderedReason = fmt.Sprintf("Módulo en %s está soldado", m.Slot.V)
			break
		}
		if strings.Contains(strings.ToLower(m.FormFactor.V), "row of chips") ||
			strings.Contains(strings.ToLower(m.FormFactor.V), "soldada") {
			isSoldered = true
			solderedReason = fmt.Sprintf("Módulo en %s es tipo soldado (Row of chips)", m.Slot.V)
			break
		}
	}
	// También por tipo LPDDR
	if strings.HasPrefix(inv.Memory.Type.V, "LPDDR") {
		isSoldered = true
		if solderedReason == "" {
			solderedReason = fmt.Sprintf("Tipo de memoria %s implica soldada", inv.Memory.Type.V)
		}
	}

	ev := []model.Evidence{{
		Field:      "memory.type",
		Value:      inv.Memory.Type.V,
		Provenance: inv.Memory.Type.P,
		Source:     inv.Memory.Type.Src,
	}, {
		Field:      "memory.form_factor",
		Value:      inv.Memory.FormFactor.V,
		Provenance: inv.Memory.FormFactor.P,
		Source:     inv.Memory.FormFactor.Src,
	}}

	if isSoldered {
		// Verificar si hay ranuras libres además de la soldada (mixta)
		freeSlots := inv.Memory.SlotsTotal.V - inv.Memory.SlotsUsed.V
		if freeSlots > 0 && inv.Memory.SlotsTotal.Known() && inv.Memory.SlotsUsed.Known() {
			checks = append(checks, model.Check{
				RuleID:    "ram.soldered",
				Status:    model.CompatConditional,
				Reason:    fmt.Sprintf("RAM parcialmente soldada (%s), pero hay %.0f ranura(s) libre(s) para expansión", solderedReason, freeSlots),
				Condition: "Solo se puede ampliar en la(s) ranura(s) libre(s); la parte soldada no es reemplazable",
				Evidence:  ev,
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "ram.soldered",
				Status:   model.CompatIncompatible,
				Reason:   fmt.Sprintf("RAM completamente soldada (%s): no se puede añadir ni reemplazar módulos", solderedReason),
				Evidence: ev,
			})
		}
	} else {
		checks = append(checks, model.Check{
			RuleID:   "ram.soldered",
			Status:   model.CompatConfirmed,
			Reason:   "RAM no soldada: módulos reemplazables/expandibles",
			Evidence: ev,
		})
	}
	return checks
}

func checkRAMMaxCapacity(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check
	newTotal := inv.Memory.TotalGB.V + c.Spec.CapacityGB

	// Si hay reemplazo, recalcular
	freeSlots := inv.Memory.SlotsTotal.V - inv.Memory.SlotsUsed.V
	if float64(c.Spec.Modules) > freeSlots && freeSlots > 0 {
		newTotal = c.Spec.CapacityGB
	}

	ev := []model.Evidence{{
		Field:      "memory.total_gb",
		Value:      fmt.Sprintf("%.0f GB → %.0f GB (proyectado)", inv.Memory.TotalGB.V, newTotal),
		Provenance: inv.Memory.TotalGB.P,
		Source:     inv.Memory.TotalGB.Src,
	}}

	// Prioridad: Manual.BoardMaxRAMGB (confirmado por usuario) > SMBIOS MaxCapacity (inferido)
	if inv.Manual.BoardMaxRAMGB.Known() {
		maxGB := inv.Manual.BoardMaxRAMGB.V
		ev = append(ev, model.Evidence{
			Field:      "manual.board_max_ram_gb",
			Value:      fmt.Sprintf("%.0f GB", maxGB),
			Provenance: inv.Manual.BoardMaxRAMGB.P,
			Source:     inv.Manual.BoardMaxRAMGB.Src,
		})
		if newTotal > maxGB {
			checks = append(checks, model.Check{
				RuleID:   "ram.max_capacity",
				Status:   model.CompatIncompatible,
				Reason:   fmt.Sprintf("Capacidad proyectada %.0f GB supera el máximo confirmado del manual: %.0f GB", newTotal, maxGB),
				Evidence: ev,
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "ram.max_capacity",
				Status:   model.CompatConfirmed,
				Reason:   fmt.Sprintf("Capacidad proyectada %.0f GB dentro del límite confirmado %.0f GB", newTotal, maxGB),
				Evidence: ev,
			})
		}
		return checks
	}

	if inv.Memory.MaxCapacityGB.Known() {
		maxGB := inv.Memory.MaxCapacityGB.V
		ev = append(ev, model.Evidence{
			Field:      "memory.max_capacity_gb",
			Value:      fmt.Sprintf("%.0f GB (SMBIOS, inferido)", maxGB),
			Provenance: inv.Memory.MaxCapacityGB.P,
			Source:     inv.Memory.MaxCapacityGB.Src,
		})
		if newTotal > maxGB {
			checks = append(checks, model.Check{
				RuleID:    "ram.max_capacity",
				Status:    model.CompatConditional,
				Reason:    fmt.Sprintf("Capacidad proyectada %.0f GB supera el máximo SMBIOS %.0f GB (dato inferido, no confirmado)", newTotal, maxGB),
				Condition: "Confirmar en el manual de la placa base el límite real",
				Question:  "¿Cuál es la capacidad máxima de RAM según el manual de tu placa base?",
				Evidence:  ev,
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:    "ram.max_capacity",
				Status:    model.CompatConditional,
				Reason:    fmt.Sprintf("Capacidad proyectada %.0f GB dentro del máximo SMBIOS %.0f GB (dato inferido)", newTotal, maxGB),
				Condition: "Confirmar en el manual de la placa base el límite real",
				Question:  "¿Cuál es la capacidad máxima de RAM según el manual de tu placa base?",
				Evidence:  ev,
			})
		}
		return checks
	}

	// Sin datos de capacidad máxima
	checks = append(checks, model.Check{
		RuleID:   "ram.max_capacity",
		Status:   model.CompatInsufficient,
		Reason:   "No se conoce la capacidad máxima de RAM de la placa base",
		Question: "¿Cuál es la capacidad máxima de RAM según el manual de tu placa base?",
		Evidence: ev,
	})
	return checks
}

// ---------- SSD CHECKS ----------

func checkSSDFormFactor(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check
	candidateFF := c.Spec.FormFactor

	ev := []model.Evidence{{
		Field:      "candidate.spec.form_factor",
		Value:      candidateFF,
		Provenance: model.UserProvided,
		Source:     "oferta/especificación",
	}}

	// Verificar si hay espacio físico según tipo de máquina
	if inv.Machine.Type.V == "notebook" || inv.Machine.Type.V == "all-in-one" {
		if !inv.Manual.ModelEvidence.Known() {
			checks = append(checks, model.Check{
				RuleID:   "ssd.form_factor",
				Status:   model.CompatInsufficient,
				Reason:   "No se puede confirmar factor de forma compatible en notebook/AIO sin manual de servicio",
				Question: "¿Cuál es el modelo/SKU exacto del equipo?",
				Evidence: ev,
			})
			return checks
		}
	}

	// Para M.2, verificar largo
	if strings.HasPrefix(candidateFF, "M.2") && c.Spec.LengthMM > 0 {
		maxLen := 0
		if len(inv.Manual.M2Slots) > 0 {
			for _, slot := range inv.Manual.M2Slots {
				if slot.MaxLength > maxLen {
					maxLen = slot.MaxLength
				}
			}
		}
		if maxLen > 0 && c.Spec.LengthMM > maxLen {
			checks = append(checks, model.Check{
				RuleID:   "ssd.form_factor",
				Status:   model.CompatIncompatible,
				Reason:   fmt.Sprintf("SSD M.2 %d mm supera el largo máximo soportado: %d mm", c.Spec.LengthMM, maxLen),
				Evidence: append(ev, model.Evidence{Field: "manual.m2_slots.max_length", Value: fmt.Sprintf("%d mm", maxLen), Provenance: model.UserProvided, Source: "manual"}),
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "ssd.form_factor",
				Status:   model.CompatConfirmed,
				Reason:   fmt.Sprintf("Factor de forma M.2 %d mm compatible", c.Spec.LengthMM),
				Evidence: ev,
			})
		}
		return checks
	}

	// 2.5" requiere bahía y puerto SATA libre
	if candidateFF == "2.5\"" || candidateFF == "2.5" {
		freeSATA := inv.Manual.FreeSATAPorts.V
		if !inv.Manual.FreeSATAPorts.Known() {
			checks = append(checks, model.Check{
				RuleID:   "ssd.form_factor",
				Status:   model.CompatInsufficient,
				Reason:   "No se conoce si hay puertos SATA libres para disco 2.5\"",
				Question: "¿Cuántos puertos SATA libres tiene tu placa/base?",
				Evidence: ev,
			})
		} else if freeSATA <= 0 {
			checks = append(checks, model.Check{
				RuleID:   "ssd.form_factor",
				Status:   model.CompatIncompatible,
				Reason:   "No hay puertos SATA libres para disco 2.5\"",
				Evidence: ev,
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "ssd.form_factor",
				Status:   model.CompatConfirmed,
				Reason:   fmt.Sprintf("Puertos SATA libres: %.0f", freeSATA),
				Evidence: ev,
			})
		}
		return checks
	}

	checks = append(checks, model.Check{
		RuleID:   "ssd.form_factor",
		Status:   model.CompatConfirmed,
		Reason:   fmt.Sprintf("Factor de forma %s aceptado", candidateFF),
		Evidence: ev,
	})
	return checks
}

func checkSSDInterface(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check
	candidateInterface := c.Spec.Interface // NVMe o SATA

	ev := []model.Evidence{{
		Field:      "candidate.spec.interface",
		Value:      candidateInterface,
		Provenance: model.UserProvided,
		Source:     "oferta/especificación",
	}}

	// Buscar ranuras M.2 en manual (todas, no solo libres, para ver protocolos)
	hasM2 := false
	protocols := []string{}
	for _, slot := range inv.Manual.M2Slots {
		hasM2 = true
		protocols = append(protocols, slot.Protocols...)
	}

	if !hasM2 {
		// Verificar si hay discos M.2 actuales
		for _, d := range inv.Storage {
			if strings.HasPrefix(d.FormFactor.V, "M.2") {
				hasM2 = true
				break
			}
		}
	}

	if !hasM2 {
		// No hay info de ranuras M.2
		if candidateInterface == "NVMe" {
			checks = append(checks, model.Check{
				RuleID:   "ssd.interface",
				Status:   model.CompatInsufficient,
				Reason:   "No se detectaron ranuras M.2 ni info de manual; no se puede confirmar soporte NVMe",
				Question: "¿Tu placa/base tiene ranura M.2? ¿Soporta NVMe o solo SATA?",
				Evidence: ev,
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "ssd.interface",
				Status:   model.CompatConfirmed,
				Reason:   "SATA es compatible con cualquier ranura M.2 (B+M) y puertos 2.5\"",
				Evidence: ev,
			})
		}
		return checks
	}

	// Hay ranuras M.2, verificar protocolos
	supportsNVMe := false
	supportsSATA := false
	for _, p := range protocols {
		if strings.EqualFold(p, "NVMe") {
			supportsNVMe = true
		}
		if strings.EqualFold(p, "SATA") {
			supportsSATA = true
		}
	}

	if len(protocols) == 0 {
		// Ranura M.2 conocida pero sin info de protocolos
		if candidateInterface == "NVMe" {
			checks = append(checks, model.Check{
				RuleID:   "ssd.interface",
				Status:   model.CompatInsufficient,
				Reason:   "Ranura M.2 detectada pero manual no informa protocolos soportados",
				Question: "¿La ranura M.2 soporta NVMe, SATA o ambos?",
				Evidence: append(ev, model.Evidence{Field: "manual.m2_slots.protocols", Value: "desconocido", Provenance: model.UserProvided, Source: "manual"}),
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:    "ssd.interface",
				Status:    model.CompatConditional,
				Reason:    "Ranura M.2 sin protocolos confirmados; SATA suele ser compatible en llave B+M",
				Condition: "Verificar que la llave sea B+M (no solo M)",
				Evidence:  ev,
			})
		}
		return checks
	}

	if candidateInterface == "NVMe" && !supportsNVMe {
		checks = append(checks, model.Check{
			RuleID:   "ssd.interface",
			Status:   model.CompatIncompatible,
			Reason:   fmt.Sprintf("Ranura M.2 solo soporta SATA (protocolos: %s); NVMe incompatible", strings.Join(protocols, ", ")),
			Evidence: append(ev, model.Evidence{Field: "manual.m2_slots.protocols", Value: strings.Join(protocols, ", "), Provenance: model.UserProvided, Source: "manual"}),
		})
		return checks
	}

	if candidateInterface == "SATA" && !supportsSATA && supportsNVMe {
		// Solo NVMe, no SATA (llave M)
		checks = append(checks, model.Check{
			RuleID:   "ssd.interface",
			Status:   model.CompatIncompatible,
			Reason:   fmt.Sprintf("Ranura M.2 solo soporta NVMe (protocolos: %s); SATA incompatible (llave M)", strings.Join(protocols, ", ")),
			Evidence: append(ev, model.Evidence{Field: "manual.m2_slots.protocols", Value: strings.Join(protocols, ", "), Provenance: model.UserProvided, Source: "manual"}),
		})
		return checks
	}

	checks = append(checks, model.Check{
		RuleID:   "ssd.interface",
		Status:   model.CompatConfirmed,
		Reason:   fmt.Sprintf("Interfaz %s compatible con ranura M.2 (protocolos: %s)", candidateInterface, strings.Join(protocols, ", ")),
		Evidence: append(ev, model.Evidence{Field: "manual.m2_slots.protocols", Value: strings.Join(protocols, ", "), Provenance: model.UserProvided, Source: "manual"}),
	})
	return checks
}

func checkSSDPhysicalSpace(inv *model.Inventory, c model.Candidate) []model.Check {
	// Para M.2, el largo ya se verificó en form_factor
	// Para 2.5", verificar bahía (simplificado: si hay puerto SATA libre, asumimos bahía)
	var checks []model.Check
	if c.Spec.FormFactor == "2.5\"" || c.Spec.FormFactor == "2.5" {
		checks = append(checks, model.Check{
			RuleID:    "ssd.physical_space",
			Status:    model.CompatConditional,
			Reason:    "Disco 2.5\" requiere bahía física libre además de puerto SATA",
			Condition: "Confirmar que hay bahía 2.5\" libre en el gabinete",
			Evidence: []model.Evidence{{
				Field:      "candidate.spec.form_factor",
				Value:      c.Spec.FormFactor,
				Provenance: model.UserProvided,
				Source:     "oferta/especificación",
			}},
		})
	} else {
		checks = append(checks, model.Check{
			RuleID: "ssd.physical_space",
			Status: model.CompatConfirmed,
			Reason: "M.2 no requiere bahía adicional",
			Evidence: []model.Evidence{{
				Field:      "candidate.spec.form_factor",
				Value:      c.Spec.FormFactor,
				Provenance: model.UserProvided,
				Source:     "oferta/especificación",
			}},
		})
	}
	return checks
}

// ---------- GPU CHECKS ----------

func checkGPUPhysicalSpace(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	// Notebook/AIO/Mini: no hay ranura PCIe x16 de escritorio accesible
	if inv.Machine.Type.V == "notebook" || inv.Machine.Type.V == "all-in-one" || inv.Machine.Type.V == "mini" {
		checks = append(checks, model.Check{
			RuleID:   "gpu.physical_space",
			Status:   model.CompatIncompatible,
			Reason:   fmt.Sprintf("Equipo tipo %s: no tiene ranura PCIe x16 de escritorio accesible para GPU dedicada", inv.Machine.Type.V),
			Evidence: []model.Evidence{{Field: "machine.type", Value: inv.Machine.Type.V, Provenance: inv.Machine.Type.P, Source: inv.Machine.Type.Src}},
		})
		return checks
	}

	// Verificar largo
	if c.Spec.LengthMM > 0 && inv.Manual.CaseGPUMaxLengthMM.Known() {
		maxLen := inv.Manual.CaseGPUMaxLengthMM.V
		if float64(c.Spec.LengthMM) > maxLen {
			checks = append(checks, model.Check{
				RuleID:   "gpu.physical_space",
				Status:   model.CompatIncompatible,
				Reason:   fmt.Sprintf("GPU largo %d mm supera máximo del gabinete: %.0f mm", c.Spec.LengthMM, maxLen),
				Evidence: []model.Evidence{{Field: "manual.case_gpu_max_length_mm", Value: fmt.Sprintf("%.0f mm", maxLen), Provenance: inv.Manual.CaseGPUMaxLengthMM.P, Source: inv.Manual.CaseGPUMaxLengthMM.Src}, {Field: "candidate.spec.length_mm", Value: fmt.Sprintf("%d mm", c.Spec.LengthMM), Provenance: model.UserProvided, Source: "oferta"}},
			})
			return checks
		}
		checks = append(checks, model.Check{
			RuleID:   "gpu.physical_space",
			Status:   model.CompatConfirmed,
			Reason:   fmt.Sprintf("Largo GPU %d mm dentro del máximo %.0f mm", c.Spec.LengthMM, maxLen),
			Evidence: []model.Evidence{{Field: "manual.case_gpu_max_length_mm", Value: fmt.Sprintf("%.0f mm", maxLen), Provenance: inv.Manual.CaseGPUMaxLengthMM.P, Source: inv.Manual.CaseGPUMaxLengthMM.Src}},
		})
	} else if c.Spec.LengthMM > 0 {
		checks = append(checks, model.Check{
			RuleID:   "gpu.physical_space",
			Status:   model.CompatInsufficient,
			Reason:   "No se conoce el largo máximo de GPU admitido por el gabinete",
			Question: "¿Cuál es el largo máximo de tarjeta gráfica que admite tu gabinete (en mm)?",
			Evidence: []model.Evidence{{Field: "candidate.spec.length_mm", Value: fmt.Sprintf("%d mm", c.Spec.LengthMM), Provenance: model.UserProvided, Source: "oferta"}},
		})
	}

	// Verificar grosor (ranuras)
	if c.Spec.Slots > 0 && inv.Manual.CaseGPUMaxSlots.Known() {
		maxSlots := inv.Manual.CaseGPUMaxSlots.V
		if c.Spec.Slots > maxSlots {
			checks = append(checks, model.Check{
				RuleID:   "gpu.thickness",
				Status:   model.CompatIncompatible,
				Reason:   fmt.Sprintf("GPU ocupa %.1f ranuras, máximo admitido: %.1f", c.Spec.Slots, maxSlots),
				Evidence: []model.Evidence{{Field: "manual.case_gpu_max_slots", Value: fmt.Sprintf("%.1f", maxSlots), Provenance: inv.Manual.CaseGPUMaxSlots.P, Source: inv.Manual.CaseGPUMaxSlots.Src}, {Field: "candidate.spec.slots", Value: fmt.Sprintf("%.1f", c.Spec.Slots), Provenance: model.UserProvided, Source: "oferta"}},
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "gpu.thickness",
				Status:   model.CompatConfirmed,
				Reason:   fmt.Sprintf("Grosor GPU %.1f ranuras dentro del máximo %.1f", c.Spec.Slots, maxSlots),
				Evidence: []model.Evidence{{Field: "manual.case_gpu_max_slots", Value: fmt.Sprintf("%.1f", maxSlots), Provenance: inv.Manual.CaseGPUMaxSlots.P, Source: inv.Manual.CaseGPUMaxSlots.Src}},
			})
		}
	}

	// Perfil bajo
	if c.Spec.LowProfile && inv.Manual.LowProfileOnly.Known() && inv.Manual.LowProfileOnly.V {
		checks = append(checks, model.Check{
			RuleID:   "gpu.low_profile",
			Status:   model.CompatConfirmed,
			Reason:   "GPU de perfil bajo compatible con gabinete de perfil bajo",
			Evidence: []model.Evidence{{Field: "manual.low_profile_only", Value: "true", Provenance: inv.Manual.LowProfileOnly.P, Source: inv.Manual.LowProfileOnly.Src}},
		})
	} else if inv.Manual.LowProfileOnly.Known() && inv.Manual.LowProfileOnly.V && !c.Spec.LowProfile {
		checks = append(checks, model.Check{
			RuleID:   "gpu.low_profile",
			Status:   model.CompatIncompatible,
			Reason:   "Gabinete solo admite tarjetas de perfil bajo; la GPU candidata es de tamaño completo",
			Evidence: []model.Evidence{{Field: "manual.low_profile_only", Value: "true", Provenance: inv.Manual.LowProfileOnly.P, Source: inv.Manual.LowProfileOnly.Src}, {Field: "candidate.spec.low_profile", Value: "false", Provenance: model.UserProvided, Source: "oferta"}},
		})
	}

	return checks
}

func checkGPUPower(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	// Verificar vatios de la fuente
	if c.Spec.MinPSUW > 0 {
		if inv.Manual.PSUWatts.Known() {
			psuW := inv.Manual.PSUWatts.V
			if psuW < float64(c.Spec.MinPSUW) {
				checks = append(checks, model.Check{
					RuleID:   "gpu.psu_watts",
					Status:   model.CompatIncompatible,
					Reason:   fmt.Sprintf("Fuente %dW inferior al mínimo recomendado %dW para la GPU", int(psuW), c.Spec.MinPSUW),
					Evidence: []model.Evidence{{Field: "manual.psu_watts", Value: fmt.Sprintf("%dW", int(psuW)), Provenance: inv.Manual.PSUWatts.P, Source: inv.Manual.PSUWatts.Src}, {Field: "candidate.spec.min_psu_w", Value: fmt.Sprintf("%dW", c.Spec.MinPSUW), Provenance: model.UserProvided, Source: "oferta"}},
				})
			} else {
				checks = append(checks, model.Check{
					RuleID:   "gpu.psu_watts",
					Status:   model.CompatConfirmed,
					Reason:   fmt.Sprintf("Fuente %dW cumple con el mínimo %dW", int(psuW), c.Spec.MinPSUW),
					Evidence: []model.Evidence{{Field: "manual.psu_watts", Value: fmt.Sprintf("%dW", int(psuW)), Provenance: inv.Manual.PSUWatts.P, Source: inv.Manual.PSUWatts.Src}},
				})
			}
		} else {
			// Fuente desconocida: usar EXACTAMENTE la pregunta estándar
			checks = append(checks, model.Check{
				RuleID:   "gpu.psu_watts",
				Status:   model.CompatInsufficient,
				Reason:   "Potencia de la fuente desconocida",
				Question: "Necesito el modelo de tu fuente y saber si tiene un conector PCIe de 8 pines",
				Evidence: []model.Evidence{{Field: "manual.psu_watts", Value: "desconocido", Provenance: model.Unknown, Source: "no detectado"}, {Field: "candidate.spec.min_psu_w", Value: fmt.Sprintf("%dW", c.Spec.MinPSUW), Provenance: model.UserProvided, Source: "oferta"}},
			})
		}
	}

	// Verificar conectores
	if c.Spec.PowerConn != "" && c.Spec.PowerConn != "ninguno" {
		need8pin := strings.Contains(c.Spec.PowerConn, "8pin")
		need12vhpwr := strings.Contains(c.Spec.PowerConn, "12VHPWR")

		if need12vhpwr {
			if inv.Manual.Has12VHPWR.Known() && inv.Manual.Has12VHPWR.V {
				checks = append(checks, model.Check{
					RuleID:   "gpu.power_conn",
					Status:   model.CompatConfirmed,
					Reason:   "Fuente tiene conector 12VHPWR",
					Evidence: []model.Evidence{{Field: "manual.has_12vhpwr", Value: "true", Provenance: inv.Manual.Has12VHPWR.P, Source: inv.Manual.Has12VHPWR.Src}},
				})
			} else if inv.Manual.PSUProprietary.Known() && inv.Manual.PSUProprietary.V {
				checks = append(checks, model.Check{
					RuleID:   "gpu.power_conn",
					Status:   model.CompatIncompatible,
					Reason:   "Fuente OEM propietaria: improbable que tenga 12VHPWR",
					Evidence: []model.Evidence{{Field: "manual.psu_proprietary", Value: "true", Provenance: inv.Manual.PSUProprietary.P, Source: inv.Manual.PSUProprietary.Src}},
				})
			} else {
				checks = append(checks, model.Check{
					RuleID:   "gpu.power_conn",
					Status:   model.CompatInsufficient,
					Reason:   "Se desconoce si la fuente tiene conector 12VHPWR",
					Question: "¿Tu fuente tiene conector 12VHPWR (12+4 pines)?",
					Evidence: []model.Evidence{{Field: "manual.has_12vhpwr", Value: "desconocido", Provenance: model.Unknown, Source: "no detectado"}},
				})
			}
		} else if need8pin {
			if inv.Manual.PCIe8Pin.Known() && inv.Manual.PCIe8Pin.V > 0 {
				checks = append(checks, model.Check{
					RuleID:   "gpu.power_conn",
					Status:   model.CompatConfirmed,
					Reason:   fmt.Sprintf("Fuente tiene %d conector(es) PCIe 8 pines libre(s)", int(inv.Manual.PCIe8Pin.V)),
					Evidence: []model.Evidence{{Field: "manual.pcie_8pin", Value: fmt.Sprintf("%d", int(inv.Manual.PCIe8Pin.V)), Provenance: inv.Manual.PCIe8Pin.P, Source: inv.Manual.PCIe8Pin.Src}},
				})
			} else if inv.Manual.PSUProprietary.Known() && inv.Manual.PSUProprietary.V {
				checks = append(checks, model.Check{
					RuleID:   "gpu.power_conn",
					Status:   model.CompatIncompatible,
					Reason:   "Fuente OEM propietaria en equipo SFF: conectores PCIe limitados o ausentes",
					Evidence: []model.Evidence{{Field: "manual.psu_proprietary", Value: "true", Provenance: inv.Manual.PSUProprietary.P, Source: inv.Manual.PSUProprietary.Src}},
				})
			} else {
				// PSU desconocida: NO duplicar pregunta, la hace gpu.psu_watts
				checks = append(checks, model.Check{
					RuleID:   "gpu.power_conn",
					Status:   model.CompatInsufficient,
					Reason:   "No se conoce cuántos conectores PCIe de 8 pines tiene la fuente",
					Question: "Necesito el modelo de tu fuente y saber si tiene un conector PCIe de 8 pines",
					Evidence: []model.Evidence{{Field: "manual.pcie_8pin", Value: "desconocido", Provenance: model.Unknown, Source: "no detectado"}},
				})
			}
		}
	}

	return checks
}

func checkGPUSlot(inv *model.Inventory, c model.Candidate) []model.Check {
	// Verificar que hay ranura PCIe x16 libre (simplificado: asumimos que sí en desktop)
	var checks []model.Check
	if inv.Machine.Type.V == "desktop" {
		checks = append(checks, model.Check{
			RuleID:   "gpu.pcie_slot",
			Status:   model.CompatConfirmed,
			Reason:   "Escritorio: se asume ranura PCIe x16 disponible",
			Evidence: []model.Evidence{{Field: "machine.type", Value: "desktop", Provenance: inv.Machine.Type.P, Source: inv.Machine.Type.Src}},
		})
	}
	return checks
}

// ---------- CPU CHECKS ----------

func checkCPUSocket(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	if !inv.CPU.Socket.Known() {
		checks = append(checks, model.Check{
			RuleID:   "cpu.socket",
			Status:   model.CompatInsufficient,
			Reason:   "Socket de CPU actual desconocido",
			Question: "¿Cuál es el socket de tu placa base (ej. AM4, LGA1700, LGA1151)?",
			Evidence: []model.Evidence{{Field: "cpu.socket", Value: "desconocido", Provenance: model.Unknown, Source: "no detectado"}, {Field: "candidate.spec.socket", Value: c.Spec.Socket, Provenance: model.UserProvided, Source: "oferta"}},
		})
		return checks
	}

	if c.Spec.Socket != "" && inv.CPU.Socket.V != c.Spec.Socket {
		checks = append(checks, model.Check{
			RuleID:   "cpu.socket",
			Status:   model.CompatIncompatible,
			Reason:   fmt.Sprintf("Socket incompatible: actual %s vs candidato %s (requiere cambio de placa)", inv.CPU.Socket.V, c.Spec.Socket),
			Evidence: []model.Evidence{{Field: "cpu.socket", Value: inv.CPU.Socket.V, Provenance: inv.CPU.Socket.P, Source: inv.CPU.Socket.Src}, {Field: "candidate.spec.socket", Value: c.Spec.Socket, Provenance: model.UserProvided, Source: "oferta"}},
		})
	} else {
		checks = append(checks, model.Check{
			RuleID:   "cpu.socket",
			Status:   model.CompatConfirmed,
			Reason:   fmt.Sprintf("Socket compatible: %s", inv.CPU.Socket.V),
			Evidence: []model.Evidence{{Field: "cpu.socket", Value: inv.CPU.Socket.V, Provenance: inv.CPU.Socket.P, Source: inv.CPU.Socket.Src}},
		})
	}
	return checks
}

// normalizeCPUModel normaliza nombres de CPU para comparación.
// Elimina marcas, sufijos genéricos, paréntesis y normaliza espacios.
func normalizeCPUModel(s string) string {
	s = strings.ToLower(s)
	// Eliminar marcas y sufijos comunes
	s = strings.ReplaceAll(s, "amd ", "")
	s = strings.ReplaceAll(s, "intel ", "")
	s = strings.ReplaceAll(s, "(r)", "")
	s = strings.ReplaceAll(s, "(tm)", "")
	s = strings.ReplaceAll(s, "®", "")
	s = strings.ReplaceAll(s, "™", "")
	s = strings.ReplaceAll(s, "cpu ", "")
	s = strings.ReplaceAll(s, "processor ", "")
	s = strings.ReplaceAll(s, "core ", "")
	// Eliminar patrones como "6-core processor", "8-core processor", etc.
	s = regexp.MustCompile(`\d+-core\s+processor`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`\d+-core`).ReplaceAllString(s, "")
	// Normalizar espacios múltiples
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func checkCPUSupported(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	if len(inv.Manual.SupportedCPUs) == 0 {
		checks = append(checks, model.Check{
			RuleID:   "cpu.supported",
			Status:   model.CompatInsufficient,
			Reason:   "Lista de CPUs soportadas por la placa no disponible",
			Question: "¿Cuál es el modelo exacto de tu placa base? (para consultar la lista de CPUs soportadas del fabricante)",
			Evidence: []model.Evidence{{Field: "manual.supported_cpus", Value: "no proporcionada", Provenance: model.Unknown, Source: "no detectado"}},
		})
		return checks
	}

	normCandidate := normalizeCPUModel(c.Model)
	supported := false
	matchedEntry := ""
	for _, s := range inv.Manual.SupportedCPUs {
		if normalizeCPUModel(s) == normCandidate {
			supported = true
			matchedEntry = s
			break
		}
	}

	if supported {
		checks = append(checks, model.Check{
			RuleID:   "cpu.supported",
			Status:   model.CompatConfirmed,
			Reason:   fmt.Sprintf("CPU %s coincide con entrada de lista soportada: %s", c.Model, matchedEntry),
			Evidence: []model.Evidence{{Field: "manual.supported_cpus", Value: strings.Join(inv.Manual.SupportedCPUs, ", "), Provenance: inv.Manual.ModelEvidence.P, Source: inv.Manual.ModelEvidence.Src}},
		})
	} else {
		checks = append(checks, model.Check{
			RuleID:   "cpu.supported",
			Status:   model.CompatIncompatible,
			Reason:   fmt.Sprintf("CPU %s NO está en la lista de soportados del fabricante (lista: %s)", c.Model, strings.Join(inv.Manual.SupportedCPUs, ", ")),
			Evidence: []model.Evidence{{Field: "manual.supported_cpus", Value: strings.Join(inv.Manual.SupportedCPUs, ", "), Provenance: inv.Manual.ModelEvidence.P, Source: inv.Manual.ModelEvidence.Src}, {Field: "candidate.model", Value: c.Model, Provenance: model.UserProvided, Source: "oferta"}},
		})
	}
	return checks
}

func checkCPUBIOs(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	if len(inv.Manual.CPUMinBIOS) == 0 {
		// Sin info de BIOS mínima, no podemos confirmar ni denegar
		checks = append(checks, model.Check{
			RuleID:   "cpu.bios",
			Status:   model.CompatInsufficient,
			Reason:   "Versión mínima de BIOS por CPU no disponible",
			Question: "¿Cuál es el modelo exacto de tu placa base? (para consultar la BIOS mínima requerida)",
			Evidence: []model.Evidence{{Field: "manual.cpu_min_bios", Value: "no proporcionada", Provenance: model.Unknown, Source: "no detectado"}},
		})
		return checks
	}

	// Buscar con clave normalizada
	normCandidate := normalizeCPUModel(c.Model)
	var minBIOS string
	var ok bool
	var matchedKey string
	for k, v := range inv.Manual.CPUMinBIOS {
		if normalizeCPUModel(k) == normCandidate {
			minBIOS = v
			matchedKey = k
			ok = true
			break
		}
	}
	if !ok {
		// CPU no en la lista de BIOS mínimas (ya se validó en supported)
		return checks
	}

	if !inv.Board.BIOSVersion.Known() {
		checks = append(checks, model.Check{
			RuleID:   "cpu.bios",
			Status:   model.CompatInsufficient,
			Reason:   "Versión de BIOS actual desconocida",
			Question: "¿Cuál es la versión actual de tu BIOS?",
			Evidence: []model.Evidence{{Field: "board.bios_version", Value: "desconocido", Provenance: model.Unknown, Source: "no detectado"}, {Field: "manual.cpu_min_bios." + matchedKey, Value: minBIOS, Provenance: inv.Manual.ModelEvidence.P, Source: inv.Manual.ModelEvidence.Src}},
		})
		return checks
	}

	currentBIOS := inv.Board.BIOSVersion.V
	// Comparación simple de versiones (asumiendo formato numérico)
	if compareBIOSVersion(currentBIOS, minBIOS) >= 0 {
		checks = append(checks, model.Check{
			RuleID:   "cpu.bios",
			Status:   model.CompatConfirmed,
			Reason:   fmt.Sprintf("BIOS actual %s >= mínima requerida %s para %s", currentBIOS, minBIOS, c.Model),
			Evidence: []model.Evidence{{Field: "board.bios_version", Value: currentBIOS, Provenance: inv.Board.BIOSVersion.P, Source: inv.Board.BIOSVersion.Src}, {Field: "manual.cpu_min_bios." + matchedKey, Value: minBIOS, Provenance: inv.Manual.ModelEvidence.P, Source: inv.Manual.ModelEvidence.Src}},
		})
	} else {
		checks = append(checks, model.Check{
			RuleID:    "cpu.bios",
			Status:    model.CompatConditional,
			Reason:    fmt.Sprintf("BIOS actual %s < mínima requerida %s para %s", currentBIOS, minBIOS, c.Model),
			Condition: fmt.Sprintf("Actualizar BIOS a %s o superior ANTES de instalar la CPU, usando la CPU actual (%s)", minBIOS, inv.CPU.Name.V),
			Evidence:  []model.Evidence{{Field: "board.bios_version", Value: currentBIOS, Provenance: inv.Board.BIOSVersion.P, Source: inv.Board.BIOSVersion.Src}, {Field: "manual.cpu_min_bios." + matchedKey, Value: minBIOS, Provenance: inv.Manual.ModelEvidence.P, Source: inv.Manual.ModelEvidence.Src}},
		})
	}
	return checks
}

func compareBIOSVersion(current, required string) int {
	// Comparación simple: split por puntos/puntos y comparar numéricamente
	cParts := strings.Split(strings.ReplaceAll(current, ".", " "), " ")
	rParts := strings.Split(strings.ReplaceAll(required, ".", " "), " ")
	for i := 0; i < len(cParts) && i < len(rParts); i++ {
		cv := 0
		rv := 0
		fmt.Sscanf(cParts[i], "%d", &cv)
		fmt.Sscanf(rParts[i], "%d", &rv)
		if cv != rv {
			return cv - rv
		}
	}
	return len(cParts) - len(rParts)
}

func checkCPUTDP(inv *model.Inventory, c model.Candidate) []model.Check {
	var checks []model.Check

	if c.Spec.TDPW <= 0 {
		return checks
	}

	// Verificar refrigeración
	if inv.Manual.CoolerTDPW.Known() {
		coolerTDP := inv.Manual.CoolerTDPW.V
		if float64(c.Spec.TDPW) > coolerTDP {
			checks = append(checks, model.Check{
				RuleID:    "cpu.tdp_cooling",
				Status:    model.CompatConditional,
				Reason:    fmt.Sprintf("CPU TDP %dW supera capacidad del disipador actual %.0fW", c.Spec.TDPW, coolerTDP),
				Condition: "Reemplazar disipador por uno de mayor capacidad",
				Evidence:  []model.Evidence{{Field: "manual.cooler_tdp_w", Value: fmt.Sprintf("%.0fW", coolerTDP), Provenance: inv.Manual.CoolerTDPW.P, Source: inv.Manual.CoolerTDPW.Src}, {Field: "candidate.spec.tdp_w", Value: fmt.Sprintf("%dW", c.Spec.TDPW), Provenance: model.UserProvided, Source: "oferta"}},
			})
		} else {
			checks = append(checks, model.Check{
				RuleID:   "cpu.tdp_cooling",
				Status:   model.CompatConfirmed,
				Reason:   fmt.Sprintf("Disipador actual %.0fW suficiente para CPU %dW", coolerTDP, c.Spec.TDPW),
				Evidence: []model.Evidence{{Field: "manual.cooler_tdp_w", Value: fmt.Sprintf("%.0fW", coolerTDP), Provenance: inv.Manual.CoolerTDPW.P, Source: inv.Manual.CoolerTDPW.Src}},
			})
		}
	} else if inv.Manual.CoolerMaxHeightMM.Known() {
		// Solo sabemos alto máximo, no TDP -> condicional con pregunta
		checks = append(checks, model.Check{
			RuleID:    "cpu.tdp_cooling",
			Status:    model.CompatConditional,
			Reason:    "Capacidad térmica del disipador desconocida (solo se conoce alto máximo)",
			Condition: "Confirmar que el disipador actual soporta el TDP de la nueva CPU",
			Question:  "¿Qué TDP máximo soporta tu disipador actual?",
			Evidence:  []model.Evidence{{Field: "candidate.spec.tdp_w", Value: fmt.Sprintf("%dW", c.Spec.TDPW), Provenance: model.UserProvided, Source: "oferta"}},
		})
	} else {
		// Desconocido total -> info-insuficiente con pregunta
		checks = append(checks, model.Check{
			RuleID:   "cpu.tdp_cooling",
			Status:   model.CompatInsufficient,
			Reason:   "Información de refrigeración desconocida",
			Question: "¿Qué disipador tienes y qué TDP máximo soporta?",
			Evidence: []model.Evidence{{Field: "candidate.spec.tdp_w", Value: fmt.Sprintf("%dW", c.Spec.TDPW), Provenance: model.UserProvided, Source: "oferta"}},
		})
	}
	return checks
}
