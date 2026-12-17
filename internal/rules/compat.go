package rules

import (
	"fmt"
	"strings"

	"quelefalta/internal/model"
)

// evaluateCandidate valida una pieza concreta contra el inventario.
func evaluateCandidate(inv *model.Inventory, c model.Candidate) model.CompatResult {
	result := model.CompatResult{
		Candidate: c,
		Status:    model.CompatConfirmed,
		Checks:    []model.Check{},
		Requires:  []model.Requirement{},
	}

	var checks []model.Check

	switch c.Kind {
	case model.PartRAM:
		checks = append(checks, checkRAMFormFactor(inv, c)...)
		checks = append(checks, checkRAMGeneration(inv, c)...)
		checks = append(checks, checkRAMSlots(inv, c)...)
		checks = append(checks, checkRAMSoldered(inv, c)...)
		checks = append(checks, checkRAMMaxCapacity(inv, c)...)
	case model.PartSSD:
		checks = append(checks, checkSSDFormFactor(inv, c)...)
		checks = append(checks, checkSSDInterface(inv, c)...)
		checks = append(checks, checkSSDPhysicalSpace(inv, c)...)
	case model.PartGPU:
		checks = append(checks, checkGPUPhysicalSpace(inv, c)...)
		checks = append(checks, checkGPUPower(inv, c)...)
		checks = append(checks, checkGPUSlot(inv, c)...)
	case model.PartCPU:
		checks = append(checks, checkCPUSocket(inv, c)...)
		checks = append(checks, checkCPUSupported(inv, c)...)
		checks = append(checks, checkCPUBIOs(inv, c)...)
		checks = append(checks, checkCPUTDP(inv, c)...)
	case model.PartPC:
		// Cambio de equipo completo: validar que la pieza declarada es coherente
		if c.Spec.PC != nil {
			checks = append(checks, model.Check{
				RuleID: "pc.full_replace",
				Status: model.CompatConfirmed,
				Reason: "Cambio de equipo completo: se evalúa el inventario declarado del equipo nuevo",
				Evidence: []model.Evidence{{
					Field:      "candidate.spec.pc",
					Value:      "proporcionado",
					Provenance: model.UserProvided,
					Source:     "usuario",
				}},
			})
		}
	}

	result.Checks = checks
	result.Status = worstStatus(checks)
	result.Summary = buildSummary(checks)
	result.Requires = computeRequires(inv, c, checks)

	return result
}

// worstStatus devuelve el peor estado entre checks.
// Orden: incompatible > info-insuficiente > condicional > compatible
func worstStatus(checks []model.Check) model.CompatStatus {
	worst := model.CompatConfirmed
	for _, ch := range checks {
		switch ch.Status {
		case model.CompatIncompatible:
			return model.CompatIncompatible
		case model.CompatInsufficient:
			if worst != model.CompatIncompatible {
				worst = model.CompatInsufficient
			}
		case model.CompatConditional:
			if worst == model.CompatConfirmed {
				worst = model.CompatConditional
			}
		}
	}
	return worst
}

func buildSummary(checks []model.Check) string {
	if len(checks) == 0 {
		return "Sin reglas aplicables"
	}
	incompat := 0
	insuff := 0
	cond := 0
	for _, ch := range checks {
		switch ch.Status {
		case model.CompatIncompatible:
			incompat++
		case model.CompatInsufficient:
			insuff++
		case model.CompatConditional:
			cond++
		}
	}
	parts := []string{}
	if incompat > 0 {
		parts = append(parts, fmt.Sprintf("%d incompatibles", incompat))
	}
	if insuff > 0 {
		parts = append(parts, fmt.Sprintf("%d con información insuficiente", insuff))
	}
	if cond > 0 {
		parts = append(parts, fmt.Sprintf("%d condicionales", cond))
	}
	if len(parts) == 0 {
		return "Compatible"
	}
	return strings.Join(parts, "; ")
}

func computeRequires(inv *model.Inventory, c model.Candidate, checks []model.Check) []model.Requirement {
	var requires []model.Requirement

	switch c.Kind {
	case model.PartGPU:
		// GPU dedicada requiere fuente adecuada
		minPSUW := c.Spec.MinPSUW
		if minPSUW > 0 {
			hasPSU := inv.Manual.PSUWatts.Known() && inv.Manual.PSUWatts.V >= float64(minPSUW)
			if !hasPSU {
				requires = append(requires, model.Requirement{
					Kind:   model.PartPSU,
					Reason: fmt.Sprintf("GPU requiere fuente de al menos %dW", minPSUW),
					Spec: model.PartSpec{
						Watts: minPSUW,
					},
					Hard: true,
				})
			}
		}
		// Conector de energía
		if c.Spec.PowerConn != "" && c.Spec.PowerConn != "ninguno" {
			need8pin := strings.Contains(c.Spec.PowerConn, "8pin") || strings.Contains(c.Spec.PowerConn, "12VHPWR")
			has8pin := inv.Manual.PCIe8Pin.Known() && inv.Manual.PCIe8Pin.V > 0
			if need8pin && !has8pin {
				requires = append(requires, model.Requirement{
					Kind:   model.PartPSU,
					Reason: fmt.Sprintf("GPU requiere conector %s", c.Spec.PowerConn),
					Spec: model.PartSpec{
						FormFactor: "PSU con " + c.Spec.PowerConn,
					},
					Hard: true,
				})
			}
		}
	case model.PartCPU:
		// CPU de otro socket requiere placa (y RAM si cambia DDR)
		if c.Spec.Socket != "" && inv.CPU.Socket.Known() && inv.CPU.Socket.V != c.Spec.Socket {
			requires = append(requires, model.Requirement{
				Kind:   model.PartBoard,
				Reason: fmt.Sprintf("CPU requiere socket %s (actual: %s)", c.Spec.Socket, inv.CPU.Socket.V),
				Spec: model.PartSpec{
					Socket: c.Spec.Socket,
				},
				Hard: true,
			})
			// Verificar si cambia generación de RAM
			currentDDR := inv.Memory.Type.V
			if strings.HasPrefix(currentDDR, "DDR") && c.Spec.MemType != "" && c.Spec.MemType != currentDDR {
				requires = append(requires, model.Requirement{
					Kind:   model.PartRAM,
					Reason: fmt.Sprintf("Cambio de socket implica cambio a %s", c.Spec.MemType),
					Spec: model.PartSpec{
						MemType: c.Spec.MemType,
					},
					Hard: true,
				})
			}
		}
	}

	return requires
}

// applyCandidate devuelve una COPIA del inventario simulando la pieza instalada.
func applyCandidate(inv *model.Inventory, c model.Candidate) *model.Inventory {
	// Deep copy
	newInv := deepCopyInventory(inv)
	newInv.Fixture = inv.Fixture + "-simulated"

	switch c.Kind {
	case model.PartRAM:
		applyRAM(newInv, c)
	case model.PartSSD:
		applySSD(newInv, c)
	case model.PartGPU:
		applyGPU(newInv, c)
	case model.PartCPU:
		applyCPU(newInv, c)
	case model.PartPC:
		if c.Spec.PC != nil {
			*newInv = *deepCopyInventory(c.Spec.PC)
			newInv.Fixture = inv.Fixture + "-replaced"
		}
	}

	// Marcar procedencia como inferida para los campos modificados
	markInferred(newInv)
	return newInv
}

func deepCopyInventory(src *model.Inventory) *model.Inventory {
	dst := *src
	dst.Machine = src.Machine
	dst.CPU = src.CPU
	dst.Board = src.Board
	dst.Firmware = src.Firmware
	dst.Memory = src.Memory
	dst.GPUs = make([]model.GPU, len(src.GPUs))
	copy(dst.GPUs, src.GPUs)
	dst.Storage = make([]model.Disk, len(src.Storage))
	copy(dst.Storage, src.Storage)
	dst.OS = src.OS
	if src.Battery != nil {
		b := *src.Battery
		dst.Battery = &b
	}
	dst.Manual = src.Manual
	dst.Deps = make([]model.Dependency, len(src.Deps))
	copy(dst.Deps, src.Deps)
	if src.Bench != nil {
		b := *src.Bench
		dst.Bench = &b
	}
	dst.Scanner = src.Scanner
	dst.Scanner.Providers = make([]model.ProviderStatus, len(src.Scanner.Providers))
	copy(dst.Scanner.Providers, src.Scanner.Providers)
	return &dst
}

func markInferred(inv *model.Inventory) {
	// Marcar campos clave como inferidos (simplificación: solo los que sabemos que cambian)
	inv.Memory.TotalGB.P = model.Inferred
	inv.Memory.TotalGB.Src = "simulación"
	for i := range inv.Memory.Modules {
		inv.Memory.Modules[i].CapacityGB.P = model.Inferred
		inv.Memory.Modules[i].CapacityGB.Src = "simulación"
	}
	for i := range inv.GPUs {
		inv.GPUs[i].DedicatedVRAMGB.P = model.Inferred
		inv.GPUs[i].DedicatedVRAMGB.Src = "simulación"
	}
	inv.CPU.Name.P = model.Inferred
	inv.CPU.Name.Src = "simulación"
	inv.CPU.Cores.P = model.Inferred
	inv.CPU.Cores.Src = "simulación"
	inv.CPU.Threads.P = model.Inferred
	inv.CPU.Threads.Src = "simulación"
	for i := range inv.Storage {
		inv.Storage[i].SizeGB.P = model.Inferred
		inv.Storage[i].SizeGB.Src = "simulación"
	}
}

func applyRAM(inv *model.Inventory, c model.Candidate) {
	// Calcular nueva capacidad total
	newTotal := inv.Memory.TotalGB.V
	if c.Spec.CapacityGB > 0 {
		// Si el kit tiene más módulos que ranuras libres, asumimos reemplazo
		freeSlots := int(inv.Memory.SlotsTotal.V - inv.Memory.SlotsUsed.V)
		if c.Spec.Modules > 0 && c.Spec.Modules > freeSlots {
			// Reemplazo: quitar módulos existentes
			newTotal = c.Spec.CapacityGB
		} else {
			newTotal += c.Spec.CapacityGB
		}
	}
	inv.Memory.TotalGB.V = newTotal

	// Añadir/actualizar módulos
	if c.Spec.Modules > 0 {
		newModules := []model.MemModule{}
		// Mantener módulos existentes que no se reemplazan
		freeSlots := int(inv.Memory.SlotsTotal.V - inv.Memory.SlotsUsed.V)
		modulesToKeep := inv.Memory.SlotsUsed.V - float64(max(0, c.Spec.Modules-freeSlots))
		if modulesToKeep < 0 {
			modulesToKeep = 0
		}
		kept := 0
		for _, m := range inv.Memory.Modules {
			if kept < int(modulesToKeep) && !m.Soldered.V {
				newModules = append(newModules, m)
				kept++
			}
		}
		// Añadir nuevos módulos
		perModule := c.Spec.CapacityGB / float64(c.Spec.Modules)
		for i := 0; i < c.Spec.Modules; i++ {
			newModules = append(newModules, model.MemModule{
				Slot:         model.S(fmt.Sprintf("Slot-NEW-%d", i+1), model.Inferred, "simulación"),
				CapacityGB:   model.N(perModule, model.Inferred, "simulación"),
				SpeedMTs:     model.N(float64(c.Spec.SpeedMTs), model.Inferred, "simulación"),
				Type:         model.S(c.Spec.MemType, model.Inferred, "simulación"),
				FormFactor:   model.S(c.Spec.FormFactor, model.Inferred, "simulación"),
				Manufacturer: model.S("simulado", model.Inferred, "simulación"),
				PartNumber:   model.S(c.Model, model.Inferred, "simulación"),
				Soldered:     model.B(false, model.Inferred, "simulación"),
			})
		}
		inv.Memory.Modules = newModules
		inv.Memory.SlotsUsed.V = float64(len(newModules))
	}
	inv.Memory.Type.V = c.Spec.MemType
	inv.Memory.Type.P = model.Inferred
	inv.Memory.Type.Src = "simulación"
	inv.Memory.FormFactor.V = c.Spec.FormFactor
	inv.Memory.FormFactor.P = model.Inferred
	inv.Memory.FormFactor.Src = "simulación"
}

func applySSD(inv *model.Inventory, c model.Candidate) {
	newDisk := model.Disk{
		Model:      model.S(c.Model, model.Inferred, "simulación"),
		SizeGB:     model.N(c.Spec.CapacityGB, model.Inferred, "simulación"),
		MediaType:  model.S("SSD", model.Inferred, "simulación"),
		Bus:        model.S(c.Spec.Interface, model.Inferred, "simulación"),
		FormFactor: model.S(c.Spec.FormFactor, model.Inferred, "simulación"),
		System:     model.B(false, model.Inferred, "simulación"),
	}
	inv.Storage = append(inv.Storage, newDisk)
}

func applyGPU(inv *model.Inventory, c model.Candidate) {
	// Reemplazar/añadir GPU dedicada
	found := false
	for i := range inv.GPUs {
		if inv.GPUs[i].Kind.V == "dedicada" {
			inv.GPUs[i] = model.GPU{
				Name:            model.S(c.Model, model.Inferred, "simulación"),
				Vendor:          model.S(detectGPUVendor(c.Model), model.Inferred, "simulación"),
				Kind:            model.S("dedicada", model.Inferred, "simulación"),
				DedicatedVRAMGB: model.N(c.Spec.VRAMGB, model.Inferred, "simulación"),
				SharedMemoryGB:  model.N(0, model.Inferred, "simulación"),
				Driver:          model.S("simulado", model.Inferred, "simulación"),
			}
			found = true
			break
		}
	}
	if !found {
		inv.GPUs = append(inv.GPUs, model.GPU{
			Name:            model.S(c.Model, model.Inferred, "simulación"),
			Vendor:          model.S(detectGPUVendor(c.Model), model.Inferred, "simulación"),
			Kind:            model.S("dedicada", model.Inferred, "simulación"),
			DedicatedVRAMGB: model.N(c.Spec.VRAMGB, model.Inferred, "simulación"),
			SharedMemoryGB:  model.N(0, model.Inferred, "simulación"),
			Driver:          model.S("simulado", model.Inferred, "simulación"),
		})
	}
}

func detectGPUVendor(model string) string {
	ml := strings.ToLower(model)
	if strings.Contains(ml, "rtx") || strings.Contains(ml, "gtx") || strings.Contains(ml, "nvidia") || strings.Contains(ml, "geforce") {
		return "NVIDIA"
	}
	if strings.Contains(ml, "rx ") || strings.Contains(ml, "radeon") || strings.Contains(ml, "amd") {
		return "AMD"
	}
	if strings.Contains(ml, "arc") || strings.Contains(ml, "intel") {
		return "Intel"
	}
	return "desconocido"
}

func applyCPU(inv *model.Inventory, c model.Candidate) {
	inv.CPU.Name = model.S(c.Model, model.Inferred, "simulación")
	inv.CPU.Cores = model.N(float64(c.Spec.Cores), model.Inferred, "simulación")
	inv.CPU.Threads = model.N(float64(c.Spec.Threads), model.Inferred, "simulación")
	if c.Spec.Socket != "" {
		inv.CPU.Socket = model.S(c.Spec.Socket, model.Inferred, "simulación")
	}
}
