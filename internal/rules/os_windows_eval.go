package rules

// Evaluación de Windows 10/11 (reescrita por el arquitecto en la revisión final:
// la versión previa sólo evaluaba Windows 11 si ya estaba instalado y detectaba
// la generación de CPU buscando «8th»/«10th» en el nombre, lo que descartaba
// CPUs soportadas como el i5-10500).

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"quelefalta/internal/model"
)

const win11Source = "Microsoft, «Windows 11 Specifications and System Requirements» y listas de procesadores soportados (Intel 8.ª gen. en adelante, AMD Ryzen 2000/Zen+ en adelante, con excepciones): consultado 2026-12. Verificación definitiva: app PC Health Check."
const win10Source = "Microsoft Lifecycle: Windows 10 Home/Pro 22H2 sin soporte desde el 14-oct-2025; programa ESU de actualizaciones extendidas (condiciones y precio según Microsoft). LTSC tiene ciclo de vida propio: verificar en Microsoft Lifecycle."

type tri int

const (
	triNo tri = iota
	triYes
	triUnknown
)

var (
	reIntelCore  = regexp.MustCompile(`i[3579]-(\d{4,5})([a-z]*)`)
	reIntelUltra = regexp.MustCompile(`core\s*(\(tm\)\s*)?ultra`)
	reIntelCoreN = regexp.MustCompile(`core\s*(\(tm\)\s*)?[3579]\s+\d{3}`) // Core 5 120U (Serie 1)
	reRyzen      = regexp.MustCompile(`ryzen\s+(?:threadripper\s+)?(?:pro\s+)?(?:\d\s+)?(\d)(\d{3})([a-z]*)`)
)

// intelCoreGen devuelve la generación de un Intel Core i3/i5/i7/i9 (0 si no se reconoce).
func intelCoreGen(name string) int {
	m := reIntelCore.FindStringSubmatch(name)
	if m == nil {
		return 0
	}
	num, suffix := m[1], m[2]
	if len(num) == 5 {
		g, _ := strconv.Atoi(num[:2])
		return g
	}
	// 4 dígitos: 8250U → 8; 1035G1/1135G7 (Ice/Tiger Lake) → 10/11.
	if num[0] == '1' && strings.HasPrefix(suffix, "g") {
		g, _ := strconv.Atoi(num[:2])
		return g
	}
	g, _ := strconv.Atoi(num[:1])
	return g
}

// win11CPU: ¿la CPU está en la lista oficial? Devuelve también la razón.
func win11CPU(inv *model.Inventory) (tri, string) {
	if !inv.CPU.Name.Known() {
		return triUnknown, "modelo de CPU desconocido"
	}
	name := strings.ToLower(inv.CPU.Name.V)
	switch {
	case reIntelUltra.MatchString(name) || reIntelCoreN.MatchString(name):
		return triYes, "Intel Core Ultra / Core Serie 1 o posterior"
	case strings.Contains(name, "intel"):
		if g := intelCoreGen(name); g > 0 {
			if g >= 8 {
				return triYes, fmt.Sprintf("Intel Core de %d.ª generación (8.ª o posterior)", g)
			}
			return triNo, fmt.Sprintf("Intel Core de %d.ª generación (anterior a la 8.ª)", g)
		}
		return triUnknown, "Intel Pentium/Celeron/Xeon u otro modelo: verificar en la lista oficial"
	case strings.Contains(name, "ryzen"):
		m := reRyzen.FindStringSubmatch(name)
		if m == nil {
			return triUnknown, "modelo Ryzen no reconocido: verificar en la lista oficial"
		}
		series, _ := strconv.Atoi(m[1])
		suffix := m[3]
		switch {
		case series == 1:
			return triNo, "AMD Ryzen 1000 (Zen 1) no está en la lista oficial"
		case series == 2 && (strings.HasPrefix(suffix, "g") || strings.HasPrefix(suffix, "u") || strings.HasPrefix(suffix, "h")):
			return triUnknown, "Ryzen 2000 APU/móvil (arquitectura Zen 1): verificar en la lista oficial"
		case series >= 2:
			return triYes, fmt.Sprintf("AMD Ryzen serie %d000 (Zen+ o posterior)", series)
		}
	case strings.Contains(name, "snapdragon") || inv.CPU.Arch.V == "arm64":
		return triUnknown, "Windows en ARM: verificar el modelo en la lista oficial"
	}
	return triUnknown, "fabricante o modelo no reconocido: verificar en la lista oficial"
}

func evalWindows11(inv *model.Inventory) model.OSResult {
	res := model.OSResult{OS: "Windows 11 24H2/25H2", Source: win11Source}
	worst := triYes
	note := func(t tri, ok, msg string) {
		switch t {
		case triYes:
			res.Reasons = append(res.Reasons, "✓ "+ok)
		case triNo:
			res.Reasons = append(res.Reasons, "✗ "+msg)
			worst = triNo
		default:
			res.Reasons = append(res.Reasons, "? "+msg)
			if worst != triNo {
				worst = triUnknown
			}
		}
	}

	if strings.Contains(strings.ToLower(inv.OS.Name.V), "windows 11") {
		res.Reasons = append(res.Reasons, fmt.Sprintf("Instalado actualmente: %s %s", inv.OS.Name.V, inv.OS.Version.V))
	}

	cpuT, cpuWhy := win11CPU(inv)
	note(cpuT, "CPU soportada: "+cpuWhy, "CPU: "+cpuWhy)

	fw := inv.Firmware
	switch {
	case !fw.TPMPresent.Known():
		note(triUnknown, "", "TPM: no consultable sin permisos de administrador; revisa tpm.msc")
	case !fw.TPMPresent.V:
		note(triNo, "", "TPM no detectado (Windows 11 exige TPM 2.0; en muchas placas se activa en la BIOS como fTPM/PTT)")
	case fw.TPMVersion.V == "2.0":
		note(triYes, "TPM 2.0 presente", "")
	case fw.TPMVersion.Known():
		note(triNo, "", "TPM "+fw.TPMVersion.V+": Windows 11 exige TPM 2.0")
	default:
		note(triUnknown, "", "TPM presente, versión desconocida")
	}

	switch {
	case !fw.BootMode.Known():
		note(triUnknown, "", "modo de arranque desconocido")
	case !strings.EqualFold(fw.BootMode.V, "UEFI"):
		note(triNo, "", "arranque Legacy/BIOS: Windows 11 exige UEFI con Secure Boot (cambiarlo implica convertir el disco a GPT; este programa no lo hace)")
	case fw.SecureBoot.Known() && fw.SecureBoot.V:
		note(triYes, "UEFI con Secure Boot activo", "")
	default:
		note(triUnknown, "", "UEFI detectado, pero Secure Boot desactivado o desconocido: confirma en la BIOS que el equipo es compatible con Secure Boot")
	}

	if inv.Memory.TotalGB.Known() {
		if inv.Memory.TotalGB.V >= 4 {
			note(triYes, fmt.Sprintf("RAM %.0f GB (mínimo 4 GB)", inv.Memory.TotalGB.V), "")
		} else {
			note(triNo, "", fmt.Sprintf("RAM %.0f GB < 4 GB", inv.Memory.TotalGB.V))
		}
	} else {
		note(triUnknown, "", "RAM total desconocida")
	}
	if d := systemDiskSize(inv); d > 0 {
		if d >= 64 {
			note(triYes, fmt.Sprintf("disco del sistema %.0f GB (mínimo 64 GB)", d), "")
		} else {
			note(triNo, "", fmt.Sprintf("disco del sistema %.0f GB < 64 GB", d))
		}
	} else {
		note(triUnknown, "", "tamaño del disco del sistema desconocido")
	}

	switch worst {
	case triYes:
		res.Level = model.OSMeetsOfficial
		res.Verify = []string{"Confirmar con la app PC Health Check de Microsoft", "Drivers: revisar en el sitio del fabricante del equipo/placa antes de actualizar"}
	case triNo:
		res.Level = model.OSNotMet
	default:
		res.Level = model.OSUnknown
		res.Verify = []string{"Ejecutar la app PC Health Check de Microsoft para resolver los puntos marcados con «?»"}
	}
	return res
}

func evalWindows10(inv *model.Inventory) model.OSResult {
	res := model.OSResult{OS: "Windows 10 22H2", Source: win10Source}
	name := strings.ToLower(inv.OS.Name.V)
	// Requisitos de hardware: 1 GHz, 2 GB (64 bits), 32 GB de disco: cualquier x64 del inventario los cumple si se conocen.
	if inv.Memory.TotalGB.Known() && inv.Memory.TotalGB.V >= 2 && inv.CPU.Name.Known() {
		res.Level = model.OSMeetsOfficial
		res.Reasons = append(res.Reasons, fmt.Sprintf("Cumple los requisitos de hardware (RAM %.0f GB ≥ 2 GB)", inv.Memory.TotalGB.V))
	} else {
		res.Level = model.OSUnknown
		res.Reasons = append(res.Reasons, "Faltan datos de CPU o RAM")
	}
	res.Reasons = append(res.Reasons, "Windows 10 Home/Pro 22H2 dejó de recibir soporte el 14-oct-2025; sólo recibe parches de seguridad con el programa ESU")
	if strings.Contains(name, "windows 10") {
		res.Reasons = append(res.Reasons, fmt.Sprintf("Instalado actualmente: %s %s", inv.OS.Name.V, inv.OS.Version.V))
		if strings.Contains(name, "ltsc") || strings.Contains(name, "ltsb") {
			res.Reasons = append(res.Reasons, "Es una edición LTSC: su fecha de fin de soporte es distinta; verifícala en Microsoft Lifecycle")
		}
	}
	res.Verify = []string{"Revisar si te conviene ESU o migrar (y si tu software crítico está certificado en la versión destino)"}
	return res
}
