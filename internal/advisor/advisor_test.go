package advisor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"quelefalta/internal/model"
)

func loadFixture(t *testing.T, name string) *model.Inventory {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var inv model.Inventory
	if err := json.Unmarshal(b, &inv); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return &inv
}

func ship(v int64) *int64 { return &v }

// Espejo de testdata/offers/DEMO-ofertas.csv (sin depender del parser CSV).
func demoOffers() []model.Offer {
	d := func(o model.Offer) model.Offer {
		o.IsDemo, o.Source, o.QueriedAt = true, "demo", "2026-12-15"
		if o.Stock == "" {
			o.Stock = "disponible"
		}
		return o
	}
	return []model.Offer{
		d(model.Offer{ID: "r32k", Kind: model.PartRAM, Model: "Kingston Fury Beast DDR4 3200 CL16", SKU: "KF432C16BBK2/32", Variant: "32GB 2x16", Store: "Tienda Demo A", Condition: "nuevo", PriceTransferCLP: 64990, PriceOtherCLP: 68990, ShippingCLP: ship(3990), Spec: model.PartSpec{CapacityGB: 32, Modules: 2, MemType: "DDR4", SpeedMTs: 3200, FormFactor: "DIMM"}}),
		d(model.Offer{ID: "r16k", Kind: model.PartRAM, Model: "Kingston Fury Beast DDR4 3200 CL16", SKU: "KF432C16BBK2/16", Variant: "16GB 2x8", Store: "Tienda Demo A", Condition: "nuevo", PriceTransferCLP: 36990, PriceOtherCLP: 39990, ShippingCLP: ship(3990), Spec: model.PartSpec{CapacityGB: 16, Modules: 2, MemType: "DDR4", SpeedMTs: 3200, FormFactor: "DIMM"}}),
		d(model.Offer{ID: "r16", Kind: model.PartRAM, Model: "Kingston Fury Beast DDR4 3200 CL16", SKU: "KF432C16BB/16", Variant: "16GB 1x16", Store: "Tienda Demo B", Condition: "nuevo", PriceTransferCLP: 29990, PriceOtherCLP: 31990, Spec: model.PartSpec{CapacityGB: 16, Modules: 1, MemType: "DDR4", SpeedMTs: 3200, FormFactor: "DIMM"}}),
		d(model.Offer{ID: "rso", Kind: model.PartRAM, Model: "Crucial DDR4 3200 SO-DIMM", SKU: "CT16G4SFRA32A", Variant: "16GB 1x16", Store: "Tienda Demo B", Condition: "nuevo", PriceTransferCLP: 27990, PriceOtherCLP: 29990, Spec: model.PartSpec{CapacityGB: 16, Modules: 1, MemType: "DDR4", SpeedMTs: 3200, FormFactor: "SO-DIMM"}}),
		d(model.Offer{ID: "r32used", Kind: model.PartRAM, Model: "Kingston Fury Beast DDR4 3200 CL16", SKU: "KF432C16BBK2/32", Variant: "32GB 2x16", Store: "Tienda Demo C", Condition: "usado", PriceTransferCLP: 45000, ShippingCLP: ship(0), Stock: "desconocido", Stale: true, Spec: model.PartSpec{CapacityGB: 32, Modules: 2, MemType: "DDR4", SpeedMTs: 3200, FormFactor: "DIMM"}}),
		d(model.Offer{ID: "ssd1", Kind: model.PartSSD, Model: "Kingston NV3 1TB", SKU: "SNV3S/1000G", Variant: "1TB", Store: "Tienda Demo A", Condition: "nuevo", PriceTransferCLP: 49990, PriceOtherCLP: 52990, ShippingCLP: ship(3990), Spec: model.PartSpec{CapacityGB: 1000, FormFactor: "M.2 2280", Interface: "NVMe", PCIeGen: 4, LengthMM: 80}}),
		d(model.Offer{ID: "g3060", Kind: model.PartGPU, Model: "NVIDIA GeForce RTX 3060 12GB", SKU: "RTX3060-12G-DEMO", Variant: "12GB", Store: "Tienda Demo A", Condition: "nuevo", PriceTransferCLP: 289990, PriceOtherCLP: 309990, ShippingCLP: ship(5990), Spec: model.PartSpec{PCIeGen: 4, LengthMM: 242, Slots: 2, TDPW: 170, MinPSUW: 550, PowerConn: "8pin", VRAMGB: 12, PerfClass: 6}}),
		d(model.Offer{ID: "cpu5600", Kind: model.PartCPU, Model: "AMD Ryzen 5 5600", SKU: "100-100000927BOX", Store: "Tienda Demo A", Condition: "nuevo", PriceTransferCLP: 99990, PriceOtherCLP: 104990, ShippingCLP: ship(3990), Spec: model.PartSpec{TDPW: 65, Socket: "AM4", Cores: 6, Threads: 12, PerfClass: 6}}),
		d(model.Offer{ID: "psu650", Kind: model.PartPSU, Model: "Fuente 650W 80+ Bronze (demo)", SKU: "PSU650-DEMO", Variant: "650W", Store: "Tienda Demo A", Condition: "nuevo", PriceTransferCLP: 54990, PriceOtherCLP: 57990, ShippingCLP: ship(3990), Spec: model.PartSpec{FormFactor: "ATX", Watts: 650}}),
	}
}

func req(prio model.ProfileID, budget int64, profiles ...model.ProfileID) model.Request {
	return model.Request{Profiles: profiles, Priority: prio, BudgetCLP: budget, Condition: "cualquiera", Region: "Metropolitana"}
}

// Caso de la demo: $150.000, ofimática + programación + IA local ocasional.
func TestDemo150k(t *testing.T) {
	inv := loadFixture(t, "demo-ofimatica-ia")
	r := Build(inv, req(model.ProfStudyDev, 150000, model.ProfOffice, model.ProfStudyDev, model.ProfAIChat), demoOffers(), []string{"demo"})
	rec := r.Recommendation
	t.Logf("decisión=%s | %s | %s | conf=%s | costo=%s", rec.Decision, rec.Headline, rec.Reason, rec.Confidence, CLP(rec.EstimatedCLP))
	for _, p := range rec.Pending {
		t.Logf("  pendiente: %s", p.Question)
	}
	if rec.Decision != model.DecUpgrade && rec.Decision != model.DecWaitVerify {
		t.Fatalf("decisión %s; se esperaba mejorar o esperar-y-verificar", rec.Decision)
	}
	if rec.Primary == nil || rec.Primary.Kind != model.PartRAM {
		t.Fatalf("la primera compra debería ser RAM, fue %+v", rec.Primary)
	}
	if !rec.Primary.WithinBudget || rec.EstimatedCLP > 150000 || rec.EstimatedCLP == 0 {
		t.Fatalf("la oferta debe caber en el presupuesto: %d", rec.EstimatedCLP)
	}
	if len(rec.Pending) == 0 {
		t.Fatal("debe haber verificaciones antes de pagar")
	}
	if o := rec.Primary.Offer; o.Stale || o.Stock != "disponible" {
		t.Fatalf("con igual impacto debe preferir una oferta vigente y con stock: eligió %s (%s, stale=%v)", o.Store, o.Stock, o.Stale)
	}
	if !r.DemoData {
		t.Fatal("debe marcar datos de demostración")
	}
	if rec.Confidence == "alta" {
		t.Fatal("con precios de demostración la confianza no puede ser alta")
	}
	if len(rec.Scenarios) != 3 {
		t.Fatalf("se esperaban 3 escenarios, hay %d", len(rec.Scenarios))
	}
	for _, o := range rec.Options {
		if o.Offer != nil && o.Offer.Spec.FormFactor == "SO-DIMM" && o.Compat.Status != model.CompatIncompatible {
			t.Fatalf("SO-DIMM en desktop DIMM debe ser incompatible: %s", o.Compat.Status)
		}
	}
}

// Mismo equipo sin presupuesto útil: debe poder concluir «guarda la plata».
func TestDemoSinPresupuestoUtil(t *testing.T) {
	inv := loadFixture(t, "demo-ofimatica-ia")
	r := Build(inv, req(model.ProfStudyDev, 15000, model.ProfOffice, model.ProfStudyDev), demoOffers(), nil)
	if r.Recommendation.Decision != model.DecSaveMoney {
		t.Fatalf("decisión %s; se esperaba guarda-la-plata", r.Recommendation.Decision)
	}
	if r.Recommendation.Primary != nil {
		t.Fatal("no debe proponer compra principal")
	}
}

// Sin cotizaciones no puede decir «las opciones no mejoran»: debe pedir cotizar la pieza limitante.
func TestSinOfertasPideCotizar(t *testing.T) {
	inv := loadFixture(t, "demo-ofimatica-ia")
	r := Build(inv, req(model.ProfStudyDev, 150000, model.ProfStudyDev), nil, nil)
	rec := r.Recommendation
	if rec.Decision != model.DecWaitVerify || !strings.Contains(rec.Headline, "cotiza") {
		t.Fatalf("decisión %s: %s", rec.Decision, rec.Headline)
	}
	if len(rec.Pending) == 0 {
		t.Fatal("debe pedir una cotización")
	}
	// Y si el equipo ya cumple, sin ofertas sigue siendo «guarda la plata».
	if d := Build(loadFixture(t, "oficina-cumple"), req(model.ProfOffice, 150000, model.ProfOffice), nil, nil).Recommendation.Decision; d != model.DecSaveMoney {
		t.Fatalf("oficina sin ofertas: %s", d)
	}
}

func TestOficinaQueCumpleGuardaLaPlata(t *testing.T) {
	inv := loadFixture(t, "oficina-cumple")
	r := Build(inv, req(model.ProfOffice, 150000, model.ProfOffice), demoOffers(), nil)
	if r.Recommendation.Decision != model.DecSaveMoney {
		t.Fatalf("decisión %s; se esperaba guarda-la-plata (%s)", r.Recommendation.Decision, r.Recommendation.Reason)
	}
	if !strings.Contains(strings.ToLower(r.Recommendation.Headline), "guarda la plata") {
		t.Fatal(r.Recommendation.Headline)
	}
}

func TestNotebookSoldadaNoRecomiendaRAM(t *testing.T) {
	inv := loadFixture(t, "notebook-ram-soldada")
	r := Build(inv, req(model.ProfStudyDev, 150000, model.ProfStudyDev), demoOffers(), nil)
	if p := r.Recommendation.Primary; p != nil && p.Kind == model.PartRAM {
		t.Fatalf("no debe recomendar RAM en un notebook con RAM soldada: %+v", p.Compat)
	}
}

func TestOEMSinFuenteEsperaYVerifica(t *testing.T) {
	inv := loadFixture(t, "desktop-oem-fuente-desconocida")
	r := Build(inv, req(model.ProfGaming1080, 400000, model.ProfGaming1080), demoOffers(), nil)
	rec := r.Recommendation
	if rec.Decision == model.DecUpgrade && rec.Primary != nil && rec.Primary.Kind == model.PartGPU {
		t.Fatalf("no puede recomendar comprar la GPU sin conocer la fuente")
	}
	for _, o := range rec.Options {
		if o.Kind == model.PartGPU && o.Compat.Status == model.CompatConfirmed {
			t.Fatal("GPU en OEM con fuente desconocida no puede ser compatible confirmado")
		}
	}
}

func TestLaboratorioContinuidad(t *testing.T) {
	inv := loadFixture(t, "laboratorio-windows-especifico")
	rq := req(model.ProfLegacyLab, 300000, model.ProfLegacyLab, model.ProfOffice)
	rq.ContinuityPriority = true
	r := Build(inv, rq, demoOffers(), nil)
	rec := r.Recommendation
	if rec.Decision == model.DecReplace {
		t.Fatal("con continuidad prioritaria no debe recomendar cambiar de equipo sin verificar")
	}
	if rec.Primary != nil && riskyForContinuity(rec.Primary.Kind) {
		t.Fatalf("no debe recomendar %s con continuidad prioritaria", rec.Primary.Kind)
	}
	found := false
	for _, p := range rec.Pending {
		if strings.Contains(p.Question, "proveedor") {
			found = true
		}
	}
	if !found {
		t.Fatal("debe pedir confirmar con el proveedor del software")
	}
}

func TestCLP(t *testing.T) {
	for in, want := range map[int64]string{0: "$0", 999: "$999", 1000: "$1.000", 150000: "$150.000", 1234567: "$1.234.567"} {
		if got := CLP(in); got != want {
			t.Errorf("CLP(%d)=%s, want %s", in, got, want)
		}
	}
}
