package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quelefalta/internal/inventory"
	"quelefalta/internal/model"
)

func testWizard(t *testing.T, input, fixture string) (string, string) {
	t.Helper()
	var out bytes.Buffer
	w := newWizard(strings.NewReader(input), &out)
	w.tick = time.Millisecond
	w.outDir = t.TempDir()
	w.now = func() time.Time { return time.Date(2026, 12, 17, 19, 30, 0, 0, time.UTC) }
	w.scan = func(context.Context) (*model.Inventory, error) {
		time.Sleep(5 * time.Millisecond) // deja correr el indicador de avance
		return inventory.LoadInventory(filepath.Join("..", "..", "testdata", "fixtures", fixture+".json"))
	}
	var opened string
	w.open = func(p string) error { opened = p; return nil }
	if err := w.run(); err != nil {
		t.Fatalf("asistente: %v\n%s", err, out.String())
	}
	if opened == "" {
		t.Fatal("no abrió el informe")
	}
	if _, err := os.Stat(opened); err != nil {
		t.Fatalf("no escribió el HTML: %v", err)
	}
	if _, err := os.Stat(strings.TrimSuffix(opened, ".html") + ".json"); err != nil {
		t.Fatalf("no escribió el JSON: %v", err)
	}
	return out.String(), opened
}

// Caso de la demo por el asistente: ofimática + programación + IA chat, prioridad programación, $150.000, con CSV demo.
func TestAsistenteDemo(t *testing.T) {
	csv := filepath.Join("..", "..", "testdata", "offers", "DEMO-ofertas.csv")
	input := "1, 2, 8\n2\n$150.000\n\nMetropolitana\n\"" + csv + "\"\n"
	out, _ := testWizard(t, input, "demo-ofimatica-ia")
	for _, want := range []string{
		"Leyendo piezas de tu PC", "listo", "Procesador:", "AMD Ryzen 5 3600", "Memoria RAM:", "8 GB DDR4 (1 de 2 ranuras ocupadas)",
		"GeForce GTX 1650 (4 GB de memoria de video)", "ofertas cargadas", "DEMOSTRACIÓN",
		"RESULTADO: MEJORAR", "Costo estimado: $", "Antes de comprar, verifica:", "Abriendo el informe",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en la salida:\n%s", want, out)
		}
	}
}

// Sin cotización y con un equipo que ya cumple: «guarda la plata».
func TestAsistenteGuardaLaPlata(t *testing.T) {
	out, _ := testWizard(t, "1\n150000\n2\n\n\n", "oficina-cumple")
	if !strings.Contains(out, "RESULTADO: GUARDA LA PLATA") {
		t.Fatalf("salida:\n%s", out)
	}
	if !strings.Contains(out, "Sin cotización") {
		t.Fatal("debe avisar que sigue sin precios")
	}
}

// Respuestas inválidas: vuelve a preguntar en vez de fallar; sin cotización pide cotizar.
func TestAsistenteRespuestasInvalidas(t *testing.T) {
	out, _ := testWizard(t, "hola\n2\ncien\n150 mil\n\n\nnoexiste.csv\n\n", "demo-ofimatica-ia")
	if !strings.Contains(out, "No entendí") || !strings.Contains(out, "No entendí el monto") || !strings.Contains(out, "No pude leer ese archivo") {
		t.Fatalf("debe repreguntar:\n%s", out)
	}
	if !strings.Contains(out, "cotiza") {
		t.Fatalf("sin ofertas debe pedir cotizar:\n%s", out)
	}
}

func TestParseCLP(t *testing.T) {
	for in, want := range map[string]int64{"150000": 150000, "150.000": 150000, "$150.000": 150000, "150 mil": 150000, "150k": 150000, "$ 1.200.000 CLP": 1200000} {
		if got, ok := parseCLP(in); !ok || got != want {
			t.Errorf("%q: %d %v, want %d", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "cien", "0"} {
		if _, ok := parseCLP(bad); ok {
			t.Errorf("%q debería ser inválido", bad)
		}
	}
}

func TestParseNumbers(t *testing.T) {
	got := parseNumbers("1, 2 y 8, 99, 2", 11)
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 8 {
		t.Fatalf("%v", got)
	}
}
