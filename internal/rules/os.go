package rules

import (
	"fmt"
	"strings"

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

func evalWindows11(inv *model.Inventory) model.OSResult {
	osName := inv.OS.Name.V
	osVersion := inv.OS.Version.V
	osBuild := inv.OS.Build.V

	reasons := []string{}
	verify := []string{}
	level := model.OSNotMet
	source := "Microsoft: Windows 11 requirements (consultado 2026-12); TPM 2.0, UEFI+Secure Boot, CPU lista oficial (Intel 8th gen+/AMD Zen 2+), 4 GB RAM, 64 GB almacenamiento"

	// Verificar si es Windows 11
	isWin11 := strings.Contains(strings.ToLower(osName), "windows 11")
	if !isWin11 {
		return model.OSResult{
			OS:      "Windows 11 24H2/25H2",
			Level:   model.OSUnknown,
			Reasons: []string{"No es Windows 11; evaluación de compatibilidad para instalación"},
			Verify:  []string{"Verificar requisitos en PC Health Check oficial"},
			Source:  source,
		}
	}

	// Verificar versión
	is24H2 := strings.Contains(osVersion, "24H2") || strings.HasPrefix(osBuild, "26100")
	is25H2 := strings.Contains(osVersion, "25H2")
	if is24H2 || is25H2 {
		reasons = append(reasons, fmt.Sprintf("Versión detectada: %s %s (build %s)", osName, osVersion, osBuild))
	} else {
		reasons = append(reasons, fmt.Sprintf("Versión detectada: %s %s (build %s) - no es 24H2/25H2", osName, osVersion, osBuild))
	}

	// Requisitos oficiales
	// 1. TPM 2.0
	if inv.Firmware.TPMVersion.V == "2.0" && inv.Firmware.TPMPresent.V {
		reasons = append(reasons, "TPM 2.0: presente")
	} else {
		reasons = append(reasons, "TPM 2.0: NO detectado o versión < 2.0")
		level = model.OSNotMet
	}

	// 2. UEFI + Secure Boot
	if inv.Firmware.BootMode.V == "UEFI" && inv.Firmware.SecureBoot.V {
		reasons = append(reasons, "UEFI + Secure Boot: habilitados")
	} else {
		reasons = append(reasons, fmt.Sprintf("UEFI/Secure Boot: BootMode=%s, SecureBoot=%v", inv.Firmware.BootMode.V, inv.Firmware.SecureBoot.V))
		if inv.Firmware.BootMode.V != "UEFI" || !inv.Firmware.SecureBoot.V {
			level = model.OSNotMet
		}
	}

	// 3. CPU en lista soportada
	cpuSupported := checkWindows11CPUSupport(inv)
	if cpuSupported {
		reasons = append(reasons, fmt.Sprintf("CPU %s: en lista oficial (aprox.)", inv.CPU.Name.V))
	} else {
		reasons = append(reasons, fmt.Sprintf("CPU %s: probable NO soportada oficialmente (Intel < 8th gen / AMD < Zen 2)", inv.CPU.Name.V))
		if level != model.OSNotMet {
			level = model.OSNotMet
		}
	}

	// 4. RAM ≥ 4 GB
	if inv.Memory.TotalGB.V >= 4 {
		reasons = append(reasons, fmt.Sprintf("RAM: %.0f GB ≥ 4 GB", inv.Memory.TotalGB.V))
	} else {
		reasons = append(reasons, fmt.Sprintf("RAM: %.0f GB < 4 GB", inv.Memory.TotalGB.V))
		level = model.OSNotMet
	}

	// 5. Almacenamiento ≥ 64 GB
	sysDisk := systemDiskSize(inv)
	if sysDisk >= 64 {
		reasons = append(reasons, fmt.Sprintf("Disco sistema: %.0f GB ≥ 64 GB", sysDisk))
	} else {
		reasons = append(reasons, fmt.Sprintf("Disco sistema: %.0f GB < 64 GB", sysDisk))
		level = model.OSNotMet
	}

	// Determinar nivel final
	if level != model.OSNotMet {
		level = model.OSMeetsOfficial
		// Drivers verificados y probado en este equipo requieren info adicional
		verify = append(verify, "Ejecutar Windows Update para drivers más recientes")
		verify = append(verify, "Verificar funcionamiento de audio, red, suspensión, GPU")
	}

	return model.OSResult{
		OS:      "Windows 11 24H2/25H2",
		Level:   level,
		Reasons: reasons,
		Verify:  verify,
		Source:  source,
	}
}

func checkWindows11CPUSupport(inv *model.Inventory) bool {
	name := strings.ToLower(inv.CPU.Name.V)
	vendor := strings.ToLower(inv.CPU.Vendor.V)

	// Intel 8th gen+ (Coffee Lake 2017+)
	if vendor == "intel" {
		// Buscar generación en nombre: "8th", "9th", "10th", "11th", "12th", "13th", "14th", "core ultra"
		if strings.Contains(name, "8th") || strings.Contains(name, "9th") ||
			strings.Contains(name, "10th") || strings.Contains(name, "11th") ||
			strings.Contains(name, "12th") || strings.Contains(name, "13th") ||
			strings.Contains(name, "14th") || strings.Contains(name, "core ultra") {
			return true
		}
		// Fallback: modelos i3/i5/i7/i9 -XXXX donde XXXX >= 8000
		// Simplificación: si tiene 4+ dígitos después de i3/i5/i7/i9
		return false // Conservador: sin match explícito, asumir no soportado
	}

	// AMD Zen 2+ (Ryzen 3000/4000/5000/6000/7000/8000/9000)
	if vendor == "amd" {
		if strings.Contains(name, "ryzen 3") || strings.Contains(name, "ryzen 4") ||
			strings.Contains(name, "ryzen 5") || strings.Contains(name, "ryzen 6") ||
			strings.Contains(name, "ryzen 7") || strings.Contains(name, "ryzen 8") ||
			strings.Contains(name, "ryzen 9") || strings.Contains(name, "ryzen ai") {
			// Excluir Ryzen 1000/2000 (Zen/Zen+)
			if strings.Contains(name, "ryzen 1") || strings.Contains(name, "ryzen 2") {
				return false
			}
			return true
		}
		// EPYC Zen 2+
		if strings.Contains(name, "epyc") && (strings.Contains(name, "7002") || strings.Contains(name, "7003") || strings.Contains(name, "9004")) {
			return true
		}
		return false
	}

	return false
}

func evalWindows10(inv *model.Inventory) model.OSResult {
	osName := inv.OS.Name.V
	osVersion := inv.OS.Version.V

	reasons := []string{}
	verify := []string{}
	level := model.OSNotMet
	source := "Microsoft: Windows 10 22H2 end of support 14-oct-2025; ESU (Extended Security Updates) disponible por suscripción anual"

	isWin10 := strings.Contains(strings.ToLower(osName), "windows 10")
	if !isWin10 {
		return model.OSResult{
			OS:      "Windows 10 22H2",
			Level:   model.OSUnknown,
			Reasons: []string{"No es Windows 10; evaluación para migración/downgrade"},
			Source:  source,
		}
	}

	is22H2 := strings.Contains(osVersion, "22H2") || strings.Contains(osVersion, "19045")
	if is22H2 {
		reasons = append(reasons, "Versión 22H2 detectada (última versión de Windows 10)")
		level = model.OSMeetsOfficial
	} else {
		reasons = append(reasons, fmt.Sprintf("Versión %s (no es 22H2; actualizar recomendado)", osVersion))
		level = model.OSMeetsOfficial // Versiones anteriores también "cumplen" pero sin soporte
	}

	reasons = append(reasons, "Fin de soporte mainstream: 14 octubre 2025")
	reasons = append(reasons, "ESU (actualizaciones de seguridad extendidas): disponible por suscripción anual (año 1: ~$61/usuario, año 2: ~$122, año 3: ~$244)")

	verify = append(verify, "Verificar si la organización tiene licencias ESU")
	verify = append(verify, "Planificar migración a Windows 11 o LTSC 2021 (soporte hasta 2032)")

	return model.OSResult{
		OS:      "Windows 10 22H2",
		Level:   level,
		Reasons: reasons,
		Verify:  verify,
		Source:  source,
	}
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
