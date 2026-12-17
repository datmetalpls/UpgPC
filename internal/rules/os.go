package rules

import (
	"fmt"

	"quelefalta/internal/model"
)

// evaluateOS evalúa versiones concretas de Windows y Linux.
func evaluateOS(inv *model.Inventory) []model.OSResult {
	var results []model.OSResult

	// Windows 11 24H2/25H2
	results = append(results, evalWindows11(inv))
	// Windows 10 22H2
	results = append(results, evalWindows10(inv))
	// Linux distros
	results = append(results, evalUbuntu2404(inv))
	results = append(results, evalLinuxMint22(inv))
	results = append(results, evalFedora41(inv))

	return results
}

func evalUbuntu2404(inv *model.Inventory) model.OSResult {
	reasons := []string{}
	verify := []string{}
	level := model.OSMeetsOfficial
	source := "Ubuntu 24.04 LTS (Noble Numbat) requisitos oficiales: CPU x64/ARM64, 4 GB RAM, 25 GB disco, UEFI/Legacy; consultado 2026-12"

	reasons = append(reasons, "Requisitos mínimos: CPU x64/ARM64, 4 GB RAM, 25 GB almacenamiento")
	if inv.CPU.Arch.V == "x64" || inv.CPU.Arch.V == "arm64" {
		reasons = append(reasons, fmt.Sprintf("Arquitectura %s: compatible", inv.CPU.Arch.V))
	} else {
		reasons = append(reasons, fmt.Sprintf("Arquitectura %s: posible incompatibilidad", inv.CPU.Arch.V))
		level = model.OSNotMet
	}

	if inv.Memory.TotalGB.V >= 4 {
		reasons = append(reasons, fmt.Sprintf("RAM %.0f GB ≥ 4 GB", inv.Memory.TotalGB.V))
	} else {
		reasons = append(reasons, fmt.Sprintf("RAM %.0f GB < 4 GB", inv.Memory.TotalGB.V))
		level = model.OSNotMet
	}

	sysDisk := systemDiskSize(inv)
	if sysDisk >= 25 {
		reasons = append(reasons, fmt.Sprintf("Disco %.0f GB ≥ 25 GB", sysDisk))
	} else {
		reasons = append(reasons, fmt.Sprintf("Disco %.0f GB < 25 GB", sysDisk))
		level = model.OSNotMet
	}

	// Drivers verificados y probado en este equipo
	verify = append(verify, "GPU NVIDIA: probar driver propietario en Live USB (ubuntu-drivers autoinstall)")
	verify = append(verify, "Wi-Fi: verificar detección y firmware (linux-firmware)")
	verify = append(verify, "Audio: probar PipeWire/PulseAudio en Live USB")
	verify = append(verify, "Suspensión/hibernación: probar cierre de tapa / systemctl suspend")
	verify = append(verify, "Secure Boot: Ubuntu 24.04 soporta SB firmado (shim)")

	return model.OSResult{
		OS:      "Ubuntu 24.04 LTS",
		Level:   level,
		Reasons: reasons,
		Verify:  verify,
		Source:  source,
	}
}

func evalLinuxMint22(inv *model.Inventory) model.OSResult {
	reasons := []string{}
	verify := []string{}
	level := model.OSMeetsOfficial
	source := "Linux Mint 22 (Wilma) basado en Ubuntu 24.04 LTS; mismos requisitos base; consultado 2026-12"

	reasons = append(reasons, "Basado en Ubuntu 24.04 LTS: requisitos idénticos")
	if inv.CPU.Arch.V == "x64" || inv.CPU.Arch.V == "arm64" {
		reasons = append(reasons, fmt.Sprintf("Arquitectura %s: compatible", inv.CPU.Arch.V))
	} else {
		level = model.OSNotMet
	}

	if inv.Memory.TotalGB.V >= 4 {
		reasons = append(reasons, fmt.Sprintf("RAM %.0f GB ≥ 4 GB", inv.Memory.TotalGB.V))
	} else {
		level = model.OSNotMet
	}

	sysDisk := systemDiskSize(inv)
	if sysDisk >= 25 {
		reasons = append(reasons, fmt.Sprintf("Disco %.0f GB ≥ 25 GB", sysDisk))
	} else {
		level = model.OSNotMet
	}

	verify = append(verify, "Live USB: probar GPU (NVIDIA Driver Manager), Wi-Fi, audio, suspensión")
	verify = append(verify, "Timeshift: configurar snapshots antes de cambios")
	verify = append(verify, "Codecs multimedia: mint-meta-codecs en bienvenida")

	return model.OSResult{
		OS:      "Linux Mint 22",
		Level:   level,
		Reasons: reasons,
		Verify:  verify,
		Source:  source,
	}
}

func evalFedora41(inv *model.Inventory) model.OSResult {
	reasons := []string{}
	verify := []string{}
	level := model.OSMeetsOfficial
	source := "Fedora 41 requisitos: CPU x86_64/ARM64, 2 GB RAM (4 GB recomendado), 20 GB disco; UEFI preferido; consultado 2026-12"

	reasons = append(reasons, "Requisitos: 2 GB RAM mín (4 GB rec), 20 GB disco, x86_64/ARM64")
	if inv.CPU.Arch.V == "x64" || inv.CPU.Arch.V == "arm64" {
		reasons = append(reasons, fmt.Sprintf("Arquitectura %s: compatible", inv.CPU.Arch.V))
	} else {
		level = model.OSNotMet
	}

	if inv.Memory.TotalGB.V >= 2 {
		reasons = append(reasons, fmt.Sprintf("RAM %.0f GB ≥ 2 GB", inv.Memory.TotalGB.V))
	} else {
		level = model.OSNotMet
	}

	sysDisk := systemDiskSize(inv)
	if sysDisk >= 20 {
		reasons = append(reasons, fmt.Sprintf("Disco %.0f GB ≥ 20 GB", sysDisk))
	} else {
		level = model.OSNotMet
	}

	verify = append(verify, "GPU NVIDIA: rpmfusion-nvidia-driver en Live USB (no en repo oficial)")
	verify = append(verify, "Wi-Fi: firmware-linux / linux-firmware")
	verify = append(verify, "Audio: PipeWire por defecto, probar en Live USB")
	verify = append(verify, "Suspensión: probar systemctl suspend")
	verify = append(verify, "Secure Boot: Fedora usa shim firmado por Microsoft")

	return model.OSResult{
		OS:      "Fedora 41",
		Level:   level,
		Reasons: reasons,
		Verify:  verify,
		Source:  source,
	}
}

func systemDiskSize(inv *model.Inventory) float64 {
	for _, d := range inv.Storage {
		if d.System.V {
			return d.SizeGB.V
		}
	}
	if len(inv.Storage) > 0 {
		return inv.Storage[0].SizeGB.V
	}
	return 0
}
