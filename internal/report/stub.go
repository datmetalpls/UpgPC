package report

// STUB TEMPORAL del arquitecto. Agy lo reemplaza y BORRA este archivo.

import (
	"encoding/json"
	"fmt"
	"html"
	"io"

	"quelefalta/internal/model"
)

func writeHTML(w io.Writer, r *model.Report, opt Options) error {
	b, _ := json.MarshalIndent(r, "", "  ")
	_, err := fmt.Fprintf(w, "<!doctype html><meta charset=utf-8><pre>%s</pre>", html.EscapeString(string(b)))
	return err
}
