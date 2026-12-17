package market

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCSVAndGrouping(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ofertas.csv")
	data := `# DEMOSTRACION
tipo,modelo,sku,variante,tienda,condicion,precio_transferencia,precio_otros_medios,despacho,stock,fecha_consulta,capacidad_gb,modulos
ram,Modelo,S,16GB 2x8,A,nuevo,100,120,,desconocido,2026-01-01,16,2
ram,Modelo,S,16GB 1x16,B,nuevo,101,121,0,disponible,2026-01-19,16,1
ram,Modelo,S,32GB 2x16,C,nuevo,102,122,0,disponible,2026-01-19,32,2
`
	if e := os.WriteFile(p, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	o, e := (CSVAdapter{Path: p, Now: time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC)}).Load(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if len(o) != 3 || !o[0].IsDemo || o[0].PriceTransferCLP != 100 || o[0].PriceOtherCLP != 120 || o[0].ShippingCLP != nil || !o[0].Stale || len(o[0].Warnings) != 3 {
		t.Fatalf("unexpected offer: %+v", o[0])
	}
	if len(BestPerGroup(o)) != 3 {
		t.Fatal("variantes mezcladas")
	}
}
func TestDemoFixture(t *testing.T) {
	o, e := (CSVAdapter{Path: "../../testdata/offers/DEMO-ofertas.csv", Now: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)}).Load(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if len(o) == 0 || !o[0].IsDemo {
		t.Fatal("demo no detectada")
	}
}
