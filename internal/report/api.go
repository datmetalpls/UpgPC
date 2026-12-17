// Package report: exportación del informe. DUEÑO: Agy (HTML) — la firma es contrato.
package report

import (
	"io"

	"quelefalta/internal/model"
)

// Options controla la presentación.
type Options struct {
	HideNicknames bool // por defecto el HTML muestra apodos con un interruptor para ocultarlos
}

// WriteHTML escribe un HTML AUTOCONTENIDO (CSS/JS inline, sin recursos externos,
// sin servidor). Debe funcionar abierto con file://.
func WriteHTML(w io.Writer, r *model.Report, opt Options) error { return writeHTML(w, r, opt) }
