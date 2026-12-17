package inventory

import (
	"fmt"
	"regexp"
	"strings"

	"quelefalta/internal/model"
)

// Modelos de chipset de escritorio/servidor: A520, B450, B550, X570, H610, Z790, Q370, W680…
var reChipset = regexp.MustCompile(`(?i)\b([abxhzwq][0-9]{3})[a-z]?\b`)

// inferChipset deduce el chipset: primero desde el nombre de la placa (más
// específico), luego desde un dispositivo PnP que nombre un modelo concreto
// (p. ej. «Intel(R) Q370 Chipset LPC…»). Un «SMBus» genérico no identifica
// el chipset: en ese caso queda desconocido.
func inferChipset(boardProduct string, pnp []map[string]any) model.Str {
	if m := reChipset.FindStringSubmatch(boardProduct); m != nil {
		return model.S(strings.ToUpper(m[1]), model.Inferred, "nombre de la placa")
	}
	for _, d := range pnp {
		name := strings.TrimSpace(fmt.Sprint(d["Name"]))
		lower := strings.ToLower(name)
		if !(strings.Contains(lower, "chipset") || strings.Contains(lower, "lpc") || strings.Contains(lower, "espi")) {
			continue
		}
		if m := reChipset.FindStringSubmatch(name); m != nil {
			return model.S(strings.ToUpper(m[1]), model.Inferred, "cim:Win32_PnPEntity")
		}
	}
	return model.Str{P: model.Unknown}
}
