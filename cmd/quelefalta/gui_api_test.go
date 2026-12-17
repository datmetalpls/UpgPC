package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quelefalta/internal/inventory"
	"quelefalta/internal/model"
)

func testGUIApp(t *testing.T, fixture string) *guiApp {
	t.Helper()
	a := newGUIApp()
	a.outDir = t.TempDir()
	a.now = func() time.Time { return time.Date(2026, 12, 17, 19, 30, 0, 0, time.UTC) }
	a.scan = func(context.Context) (*model.Inventory, error) {
		return inventory.LoadInventory(filepath.Join("..", "..", "testdata", "fixtures", fixture+".json"))
	}
	r := a.doScan()
	if r.Error != "" || len(r.Parts) < 7 {
		t.Fatalf("escaneo: %+v", r)
	}
	return a
}

func loadDemoCSV(t *testing.T, a *guiApp) offersResult {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "offers", "DEMO-ofertas.csv"))
	if err != nil {
		t.Fatal(err)
	}
	return a.loadOffers(`C:\Users\x\Descargas\DEMO-ofertas.csv`, string(b))
}

// Caso de la demo por la ventana: mismo resultado que el asistente de consola.
func TestGUIDemo(t *testing.T) {
	a := testGUIApp(t, "demo-ofimatica-ia")
	if o := loadDemoCSV(t, a); o.Error != "" || o.Count == 0 || !o.Demo || o.Name != "DEMO-ofertas.csv" {
		t.Fatalf("ofertas: %+v", o)
	}
	r := a.evaluate(guiRequest{Profiles: []string{"ofimatica", "programacion", "ia-chat"}, Priority: "programacion", Budget: "$150.000", Region: "Metropolitana"})
	if r.Error != "" {
		t.Fatal(r.Error)
	}
	if r.Decision != string(model.DecUpgrade) || r.Title != "Mejora una pieza" || !strings.Contains(r.Subtitle, "16") || r.Cost != "$29.990" {
		t.Fatalf("recomendación inesperada: %+v", r)
	}
	if !r.Demo || r.CostIncomplete == "" || len(r.Pending) == 0 || len(r.Scenarios) != 3 {
		t.Fatalf("faltan avisos: %+v", r)
	}
	if _, err := os.Stat(r.ReportPath); err != nil || a.lastReport() != r.ReportPath {
		t.Fatalf("no guardó el informe: %v", err)
	}
	html, _ := os.ReadFile(r.ReportPath)
	if strings.Contains(string(html), "Descargas") {
		t.Fatal("el informe filtra la ruta local del CSV")
	}

	s := a.simulate("tipo=ram,capacidad_gb=16,modulos=1,tipo_memoria=DDR4")
	if s.Error != "" || len(s.Rows) != 3 {
		t.Fatalf("simulación: %+v", s)
	}
	better := false
	for _, row := range s.Rows {
		better = better || row.Better
	}
	if !better {
		t.Fatalf("la RAM no mejora ningún uso: %+v", s.Rows)
	}
}

func TestGUIGuardaLaPlata(t *testing.T) {
	a := testGUIApp(t, "oficina-cumple")
	r := a.evaluate(guiRequest{Profiles: []string{"ofimatica"}, Budget: "100 mil"})
	if r.Error != "" || r.Decision != string(model.DecSaveMoney) || r.Cost != "$0" {
		t.Fatalf("%+v", r)
	}
}

func TestGUIErrores(t *testing.T) {
	a := newGUIApp()
	if r := a.evaluate(guiRequest{Profiles: []string{"ofimatica"}}); r.Error == "" {
		t.Fatal("evaluó sin escaneo")
	}
	a = testGUIApp(t, "oficina-cumple")
	if r := a.evaluate(guiRequest{}); !strings.Contains(r.Error, "uso") {
		t.Fatalf("sin usos: %+v", r)
	}
	if r := a.evaluate(guiRequest{Profiles: []string{"inventado"}}); !strings.Contains(r.Error, "uso") {
		t.Fatalf("perfil desconocido: %+v", r)
	}
	if r := a.evaluate(guiRequest{Profiles: []string{"ofimatica"}, Budget: "harto"}); !strings.Contains(r.Error, "monto") {
		t.Fatalf("monto inválido: %+v", r)
	}
	if o := a.loadOffers("vacio.csv", "x,y\n"); o.Error == "" {
		t.Fatal("aceptó un CSV sin ofertas")
	}
	if s := a.simulate("tipo=ram"); s.Error == "" {
		t.Fatal("simuló sin diagnóstico completo")
	}
}

func TestShortPC(t *testing.T) {
	inv := &model.Inventory{}
	inv.CPU.Name = model.Str{V: "AMD Ryzen 7 3700X 8-Core Processor", P: model.Detected}
	inv.Memory.TotalGB = model.Num{V: 32, P: model.Detected}
	inv.Memory.Type = model.Str{V: "DDR4", P: model.Detected}
	if got := shortPC(inv); got != "AMD Ryzen 7 3700X · 32 GB DDR4" {
		t.Fatalf("shortPC = %q", got)
	}
}

func TestStripTitle(t *testing.T) {
	if got := stripTitle("Guarda la plata: tu PC ya cumple", "Guarda la plata"); got != "Tu PC ya cumple" {
		t.Fatalf("%q", got)
	}
	if got := stripTitle("Compra primero la RAM", "Mejora una pieza"); got != "Compra primero la RAM" {
		t.Fatalf("%q", got)
	}
}
