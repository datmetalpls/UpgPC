package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"quelefalta/internal/model"
	"strings"
	"testing"
)

func TestCLIDemo(t *testing.T) {
	root, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(t.TempDir(), "demo.json")
	cmd := exec.Command(os.Args[0], "-test.run=^TestCLIHelper$")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CLI_HELPER=1", "CLI_JSON="+file)
	output, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("%v: %s", e, output)
	}
	var r model.Report
	b, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	text := string(output)
	if !strings.Contains(text, "$150.000") || !strings.Contains(text, "DATOS DE DEMOSTRACIÓN: no son precios de mercado") {
		t.Fatalf("salida inesperada: %s", text)
	}
	if r.Tier.Nickname != "" && strings.Contains(text, r.Tier.Nickname) {
		t.Fatalf("apodo visible: %s", text)
	}
}
func TestCLIHelper(t *testing.T) {
	if os.Getenv("CLI_HELPER") != "1" {
		return
	}
	err := run([]string{"evaluar", "--fixture", "demo-ofimatica-ia", "--perfiles", "ofimatica,programacion,ia-chat", "--prioridad", "programacion", "--presupuesto", "150000", "--ofertas", "testdata/offers/DEMO-ofertas.csv", "--json", os.Getenv("CLI_JSON"), "--sin-apodos"})
	if err != nil {
		t.Fatal(err)
	}
}
func TestParsePieceCSVFields(t *testing.T) {
	c, e := parsePiece("tipo=gpu,modelo=Prueba,capacidad_gb=16,modulos=2,tipo_memoria=DDR4,velocidad_mts=3200,formato=DIMM,interfaz=NVMe,pcie_gen=4,largo_mm=240,ranuras=2.5,tdp_w=170,fuente_min_w=550,conector_energia=8pin,perfil_bajo=si,socket=AM4,vram_gb=12,watts=650,alto_mm=155,nucleos=6,hilos=12,clase_rendimiento=6")
	if e != nil {
		t.Fatal(e)
	}
	if c.Spec.SpeedMTs != 3200 || !c.Spec.LowProfile || c.Spec.PowerConn != "8pin" || c.Spec.PerfClass != 6 {
		t.Fatalf("%+v", c.Spec)
	}
	if _, e = parsePiece("tipo=ram,velocidad_mts=no"); e == nil {
		t.Fatal("aceptó velocidad inválida")
	}
}
