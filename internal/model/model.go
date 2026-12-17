// Package model es el CONTRATO COMÚN de «Qué le falta a mi PC».
//
// Lo define el arquitecto (Claude). Escáner, reglas, mercado, asesor y reporte
// sólo se comunican a través de estos tipos. No cambies nombres ni etiquetas
// JSON sin coordinarlo: los fixtures de testdata/ y el reporte HTML dependen
// de ellos.
package model

import "time"

const SchemaVersion = "1.0.0"

// ---------------------------------------------------------------------------
// Procedencia y evidencia
// ---------------------------------------------------------------------------

// Provenance distingue de dónde sale un dato.
type Provenance string

const (
	Detected     Provenance = "detectado"   // leído del sistema (CIM/WMI, API, /sys)
	Inferred     Provenance = "inferido"    // deducido por heurística (p. ej. RAM soldada por DeviceLocator)
	UserProvided Provenance = "usuario"     // ingresado a mano por el usuario
	Unknown      Provenance = "desconocido" // no se pudo obtener; NUNCA inventar un valor
)

// Str, Num y Bool son hechos con procedencia. El valor cero (P vacío) equivale a desconocido.
type Str struct {
	V   string     `json:"v,omitempty"`
	P   Provenance `json:"p,omitempty"`
	Src string     `json:"src,omitempty"` // proveedor o fuente concreta, p. ej. "cim:Win32_BaseBoard"
}

type Num struct {
	V   float64    `json:"v,omitempty"`
	P   Provenance `json:"p,omitempty"`
	Src string     `json:"src,omitempty"`
}

type Bool struct {
	V   bool       `json:"v,omitempty"`
	P   Provenance `json:"p,omitempty"`
	Src string     `json:"src,omitempty"`
}

func known(p Provenance) bool { return p != "" && p != Unknown }

func (s Str) Known() bool  { return known(s.P) && s.V != "" }
func (n Num) Known() bool  { return known(n.P) }
func (b Bool) Known() bool { return known(b.P) }

// Confirmed = detectado o aportado por el usuario (no inferido).
func (s Str) Confirmed() bool  { return s.Known() && s.P != Inferred }
func (n Num) Confirmed() bool  { return n.Known() && n.P != Inferred }
func (b Bool) Confirmed() bool { return b.Known() && b.P != Inferred }

func S(v string, p Provenance, src string) Str  { return Str{V: v, P: p, Src: src} }
func N(v float64, p Provenance, src string) Num { return Num{V: v, P: p, Src: src} }
func B(v bool, p Provenance, src string) Bool   { return Bool{V: v, P: p, Src: src} }

// Evidence respalda una conclusión de regla.
type Evidence struct {
	Field      string     `json:"field"`            // ruta del dato, p. ej. "memory.modules[0].form_factor"
	Value      string     `json:"value"`            // valor usado, en texto
	Provenance Provenance `json:"provenance"`       // procedencia del dato
	Source     string     `json:"source,omitempty"` // fuente o documento (con fecha si es externa)
}

// ---------------------------------------------------------------------------
// Inventario
// ---------------------------------------------------------------------------

type Inventory struct {
	SchemaVersion string      `json:"schema_version"`
	ScannedAt     time.Time   `json:"scanned_at"`
	Scanner       ScannerInfo `json:"scanner"`
	Fixture       string      `json:"fixture,omitempty"` // nombre si viene de testdata (no es un escaneo real)

	Machine  Machine      `json:"machine"`
	CPU      CPU          `json:"cpu"`
	Board    Board        `json:"board"`
	Firmware Firmware     `json:"firmware"`
	Memory   Memory       `json:"memory"`
	GPUs     []GPU        `json:"gpus"`
	Storage  []Disk       `json:"storage"`
	OS       OSInfo       `json:"os"`
	Battery  *Battery     `json:"battery,omitempty"`
	Manual   Manual       `json:"manual"`                 // datos que requieren inspección física
	Deps     []Dependency `json:"dependencies,omitempty"` // software/instrumentos críticos
	Bench    *BenchResult `json:"benchmark,omitempty"`
}

type ScannerInfo struct {
	Version   string           `json:"version"`
	Platform  string           `json:"platform"` // windows/amd64, linux/amd64, fixture
	Admin     bool             `json:"admin"`
	Providers []ProviderStatus `json:"providers"`
	Metrics   *ScanMetrics     `json:"metrics,omitempty"`
}

type ProviderStatus struct {
	Name       string `json:"name"`
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
	DurationMs int64  `json:"duration_ms"`
}

// ScanMetrics se mide, nunca se estima.
type ScanMetrics struct {
	WallMs          int64   `json:"wall_ms"`
	ProcPeakMB      float64 `json:"proc_peak_working_set_mb"`   // proceso principal
	HelperProcesses int     `json:"helper_processes"`           // cuántos procesos auxiliares se lanzaron
	HelperPeakMB    float64 `json:"helper_peak_working_set_mb"` // máximo pico entre auxiliares
	HelperWallMs    int64   `json:"helper_wall_ms"`
	MachineLabel    string  `json:"machine_label,omitempty"` // equipo de prueba identificado
}

type Machine struct {
	Type         Str  `json:"type"` // desktop | notebook | all-in-one | mini | server | desconocido
	Manufacturer Str  `json:"manufacturer"`
	Model        Str  `json:"model"`
	SKU          Str  `json:"sku"`
	Family       Str  `json:"family"`
	OEM          Bool `json:"oem"` // equipo de marca (Dell/HP/Lenovo…) vs armado
	// Privados: se omiten en informes compartibles salvo --incluir-privados.
	Serial   Str `json:"serial,omitempty"`
	Hostname Str `json:"hostname,omitempty"`
	User     Str `json:"user,omitempty"`
}

type CPU struct {
	Name    Str  `json:"name"`
	Vendor  Str  `json:"vendor"` // Intel | AMD | Apple | Qualcomm
	Cores   Num  `json:"cores"`
	Threads Num  `json:"threads"`
	BaseMHz Num  `json:"base_mhz"`
	Socket  Str  `json:"socket"`
	Arch    Str  `json:"arch"` // x64 | arm64
	HasNPU  Bool `json:"has_npu"`
}

type Board struct {
	Manufacturer Str `json:"manufacturer"`
	Product      Str `json:"product"`
	Revision     Str `json:"revision"`
	Chipset      Str `json:"chipset"`
	BIOSVendor   Str `json:"bios_vendor"`
	BIOSVersion  Str `json:"bios_version"`
	BIOSDate     Str `json:"bios_date"` // YYYY-MM-DD
}

type Firmware struct {
	BootMode   Str  `json:"boot_mode"` // UEFI | Legacy
	SecureBoot Bool `json:"secure_boot"`
	TPMPresent Bool `json:"tpm_present"`
	TPMVersion Str  `json:"tpm_version"` // "2.0"
}

type Memory struct {
	TotalGB       Num         `json:"total_gb"`
	Type          Str         `json:"type"`        // DDR3 | DDR4 | DDR5 | LPDDR4X | LPDDR5 …
	FormFactor    Str         `json:"form_factor"` // DIMM | SO-DIMM | soldada
	SlotsTotal    Num         `json:"slots_total"` // ranuras físicas (SMBIOS; puede incluir posiciones soldadas)
	SlotsUsed     Num         `json:"slots_used"`
	MaxCapacityGB Num         `json:"max_capacity_gb"` // SMBIOS: poco fiable => normalmente Inferred
	Modules       []MemModule `json:"modules"`
}

type MemModule struct {
	Slot         Str  `json:"slot"`
	CapacityGB   Num  `json:"capacity_gb"`
	SpeedMTs     Num  `json:"speed_mts"`
	Type         Str  `json:"type"`
	FormFactor   Str  `json:"form_factor"`
	Manufacturer Str  `json:"manufacturer"`
	PartNumber   Str  `json:"part_number"`
	Soldered     Bool `json:"soldered"`
}

type GPU struct {
	Name            Str `json:"name"`
	Vendor          Str `json:"vendor"`
	Kind            Str `json:"kind"`              // integrada | dedicada
	DedicatedVRAMGB Num `json:"dedicated_vram_gb"` // NUNCA incluye memoria compartida
	SharedMemoryGB  Num `json:"shared_memory_gb"`  // memoria del sistema que puede usar; sólo informativo
	Driver          Str `json:"driver"`
}

type Disk struct {
	Model      Str  `json:"model"`
	SizeGB     Num  `json:"size_gb"`
	MediaType  Str  `json:"media_type"` // SSD | HDD
	Bus        Str  `json:"bus"`        // NVMe | SATA | USB | eMMC
	FormFactor Str  `json:"form_factor"`
	System     Bool `json:"system"` // contiene el SO
}

type OSInfo struct {
	Name    Str `json:"name"`    // "Windows 11 Pro"
	Version Str `json:"version"` // "23H2" / "10.0.22631"
	Build   Str `json:"build"`
	Arch    Str `json:"arch"`
	Family  Str `json:"family"` // windows | linux
}

type Battery struct {
	Present   Bool `json:"present"`
	DesignWh  Num  `json:"design_wh"`
	FullWh    Num  `json:"full_charge_wh"`
	HealthPct Num  `json:"health_pct"`
	Status    Str  `json:"status"`
}

// Manual: datos que el escáner no puede saber. Todos parten en Unknown;
// el usuario los aporta con `quelefalta manual` o editando manual.json.
type Manual struct {
	PSUModel           Str               `json:"psu_model"`
	PSUWatts           Num               `json:"psu_watts"`
	PSUProprietary     Bool              `json:"psu_proprietary"` // fuente OEM con formato propio
	PCIe8Pin           Num               `json:"pcie_8pin"`       // cantidad de conectores PCIe 8 pines libres
	PCIe6Pin           Num               `json:"pcie_6pin"`
	Has12VHPWR         Bool              `json:"has_12vhpwr"`
	CaseGPUMaxLengthMM Num               `json:"case_gpu_max_length_mm"`
	CaseGPUMaxSlots    Num               `json:"case_gpu_max_slots"` // grosor admitido en ranuras
	LowProfileOnly     Bool              `json:"low_profile_only"`
	CoolerMaxHeightMM  Num               `json:"cooler_max_height_mm"`
	CoolerTDPW         Num               `json:"cooler_tdp_w"`
	FreeRAMSlots       Num               `json:"free_ram_slots"`
	BoardMaxRAMGB      Num               `json:"board_max_ram_gb"` // del manual del modelo exacto
	M2Slots            []M2Slot          `json:"m2_slots,omitempty"`
	FreeSATAPorts      Num               `json:"free_sata_ports"`
	SupportedCPUs      []string          `json:"supported_cpus,omitempty"` // de la lista de soporte del fabricante
	CPUMinBIOS         map[string]string `json:"cpu_min_bios,omitempty"`   // modelo CPU -> versión BIOS mínima
	ModelEvidence      Str               `json:"model_evidence"`           // ref. a manual de servicio del modelo exacto (notebook/AIO)
	Notes              string            `json:"notes,omitempty"`
}

type M2Slot struct {
	Name      string     `json:"name"`
	Free      bool       `json:"free"`
	Key       string     `json:"key"`        // M | B | B+M
	Protocols []string   `json:"protocols"`  // ["NVMe"], ["SATA"], ["NVMe","SATA"]; vacío = desconocido
	MaxLength int        `json:"max_length"` // 2242, 2260, 2280, 22110; 0 = desconocido
	PCIeGen   int        `json:"pcie_gen"`
	Prov      Provenance `json:"p"`
}

// Dependency: continuidad operativa (instrumentos, software legado).
type Dependency struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`        // driver | licencia | puerto | so | software
	Requirement string `json:"requirement"` // p. ej. "Windows 10 1809 x64", "puerto serie RS-232", "dongle USB"
	Notes       string `json:"notes,omitempty"`
}

type BenchResult struct {
	Version    string  `json:"version"`
	DurationMs int64   `json:"duration_ms"`
	Conditions string  `json:"conditions"`
	CPUScore   float64 `json:"cpu_score"`
	MemGBs     float64 `json:"mem_gbs"`
	DiskMBs    float64 `json:"disk_mbs"`
}

// ---------------------------------------------------------------------------
// Solicitud del usuario
// ---------------------------------------------------------------------------

type ProfileID string

const (
	ProfOffice     ProfileID = "ofimatica"    // ofimática y videollamadas
	ProfStudyDev   ProfileID = "programacion" // estudio y programación
	ProfMultitask  ProfileID = "multitarea"
	ProfGaming1080 ProfileID = "gaming-1080p"
	ProfGaming1440 ProfileID = "gaming-1440p"
	ProfGaming4K   ProfileID = "gaming-4k"
	ProfMedia      ProfileID = "edicion" // edición audiovisual
	ProfAIChat     ProfileID = "ia-chat"
	ProfAITranscr  ProfileID = "ia-transcripcion"
	ProfAIImage    ProfileID = "ia-imagenes"
	ProfLegacyLab  ProfileID = "laboratorio" // instrumentos o software legado
)

type Request struct {
	Profiles           []ProfileID `json:"profiles"`
	Priority           ProfileID   `json:"priority"`
	BudgetCLP          int64       `json:"budget_clp"`
	Region             string      `json:"region,omitempty"`    // región o comuna
	Condition          string      `json:"condition"`           // nuevo | usado | cualquiera
	ContinuityPriority bool        `json:"continuity_priority"` // continuidad operativa primero
	AIChat             *AIChatSpec `json:"ai_chat,omitempty"`
	LaborCLP           int64       `json:"labor_clp,omitempty"`     // mano de obra por instalación
	MigrationCLP       int64       `json:"migration_clp,omitempty"` // migración de datos/SO en cambio de equipo
	ExtraCLP           int64       `json:"extra_clp,omitempty"`
}

type AIChatSpec struct {
	ModelName string  `json:"model_name"` // p. ej. "Llama 3.1 8B"
	ParamsB   float64 `json:"params_b"`   // miles de millones de parámetros
	Quant     string  `json:"quant"`      // Q4_K_M, Q8_0, FP16
	ContextK  int     `json:"context_k"`  // tokens de contexto en miles
	Runtime   string  `json:"runtime"`    // llama.cpp | ollama | lm-studio
}

// ---------------------------------------------------------------------------
// Candidatos, reglas y compatibilidad
// ---------------------------------------------------------------------------

type PartKind string

const (
	PartRAM    PartKind = "ram"
	PartSSD    PartKind = "ssd"
	PartGPU    PartKind = "gpu"
	PartCPU    PartKind = "cpu"
	PartPSU    PartKind = "psu"
	PartCooler PartKind = "cooler"
	PartBoard  PartKind = "placa"
	PartCase   PartKind = "gabinete"
	PartPC     PartKind = "equipo" // equipo completo (cambio)
)

// Candidate: pieza concreta a evaluar (normalmente derivada de una Offer).
type Candidate struct {
	Kind  PartKind `json:"kind"`
	Model string   `json:"model"`
	SKU   string   `json:"sku,omitempty"`
	Spec  PartSpec `json:"spec"`
}

// PartSpec: ceros = desconocido.
type PartSpec struct {
	CapacityGB float64    `json:"capacity_gb,omitempty"` // RAM total del kit / SSD
	Modules    int        `json:"modules,omitempty"`     // RAM: cantidad de módulos del kit
	MemType    string     `json:"mem_type,omitempty"`    // DDR4 | DDR5
	SpeedMTs   int        `json:"speed_mts,omitempty"`
	FormFactor string     `json:"form_factor,omitempty"` // DIMM | SO-DIMM | M.2 2280 | 2.5" | ATX | SFX
	Interface  string     `json:"interface,omitempty"`   // SSD: NVMe | SATA
	PCIeGen    int        `json:"pcie_gen,omitempty"`
	LengthMM   int        `json:"length_mm,omitempty"` // GPU: largo; SSD M.2: 2280 => 80
	Slots      float64    `json:"slots,omitempty"`     // GPU: grosor en ranuras
	TDPW       int        `json:"tdp_w,omitempty"`
	MinPSUW    int        `json:"min_psu_w,omitempty"`  // fuente recomendada por el fabricante
	PowerConn  string     `json:"power_conn,omitempty"` // GPU: "ninguno" | "6pin" | "8pin" | "2x8pin" | "12VHPWR"
	LowProfile bool       `json:"low_profile,omitempty"`
	Socket     string     `json:"socket,omitempty"`
	VRAMGB     float64    `json:"vram_gb,omitempty"`
	Watts      int        `json:"watts,omitempty"`     // PSU
	HeightMM   int        `json:"height_mm,omitempty"` // cooler
	Cores      int        `json:"cores,omitempty"`
	Threads    int        `json:"threads,omitempty"`
	PerfClass  int        `json:"perf_class,omitempty"` // clase 1-10 del catálogo (estimada, no medida)
	PC         *Inventory `json:"pc,omitempty"`         // PartPC: inventario declarado del equipo nuevo
}

type CompatStatus string

const (
	CompatConfirmed    CompatStatus = "compatible"  // compatible confirmado
	CompatConditional  CompatStatus = "condicional" // compatible si se cumple una condición
	CompatIncompatible CompatStatus = "incompatible"
	CompatInsufficient CompatStatus = "info-insuficiente" // información insuficiente
)

// Check: resultado de una regla individual.
type Check struct {
	RuleID    string       `json:"rule_id"` // p. ej. "ram.form_factor"
	Status    CompatStatus `json:"status"`
	Reason    string       `json:"reason"`
	Condition string       `json:"condition,omitempty"` // si condicional: qué debe cumplirse
	Question  string       `json:"question,omitempty"`  // si insuficiente: pregunta concreta
	Evidence  []Evidence   `json:"evidence,omitempty"`
}

// Requirement: pieza adicional que el candidato arrastra (GPU => fuente, CPU => placa+RAM).
type Requirement struct {
	Kind   PartKind `json:"kind"`
	Reason string   `json:"reason"`
	Spec   PartSpec `json:"spec"` // mínimo exigido
	Hard   bool     `json:"hard"` // true: obligatorio; false: sólo si la verificación pendiente sale mal
}

type CompatResult struct {
	Candidate Candidate     `json:"candidate"`
	Status    CompatStatus  `json:"status"` // peor estado entre Checks (incompatible > insuficiente > condicional > confirmado)
	Summary   string        `json:"summary"`
	Checks    []Check       `json:"checks"`
	Requires  []Requirement `json:"requires,omitempty"`
}

// Rule: metadatos publicados de cada regla (docs/reglas.md se genera de aquí).
type Rule struct {
	ID          string   `json:"id"`
	Applies     PartKind `json:"applies"`
	Description string   `json:"description"`
	Source      string   `json:"source"` // fuente documental con fecha
}

// ---------------------------------------------------------------------------
// Perfiles, escala, calidad, SO e IA
// ---------------------------------------------------------------------------

type Fit string

const (
	FitGood         Fit = "cumple"
	FitLimited      Fit = "cumple-con-limites"
	FitInsufficient Fit = "no-cumple"
	FitUnknown      Fit = "sin-datos"
)

type ProfileResult struct {
	Profile       ProfileID  `json:"profile"`
	Label         string     `json:"label"`
	Fit           Fit        `json:"fit"`
	WorksToday    []string   `json:"works_today"`
	Limiting      string     `json:"limiting"` // recurso limitante: "ram", "gpu", "vram", "cpu", "almacenamiento", "ninguno"
	LimitingWhy   string     `json:"limiting_why"`
	ImpactUpgrade PartKind   `json:"impact_upgrade,omitempty"`
	ImpactWhy     string     `json:"impact_why,omitempty"`
	Estimated     bool       `json:"estimated"` // true si no hay medición en este equipo
	Evidence      []Evidence `json:"evidence,omitempty"`
}

type TierLevel struct {
	Level       int      `json:"level"`
	Nickname    string   `json:"nickname"`
	Description string   `json:"description"`
	Criteria    []string `json:"criteria"`
	Workloads   []string `json:"workloads"`
	Reference   []string `json:"reference_machines"` // equipos de referencia de calibración
}

type TierResult struct {
	RubricVersion string   `json:"rubric_version"`
	Level         int      `json:"level"` // 0 = sin clasificar
	Nickname      string   `json:"nickname"`
	Description   string   `json:"description"`
	Unclassified  bool     `json:"unclassified"`
	Missing       []string `json:"missing,omitempty"` // datos esenciales faltantes
	Reasons       []string `json:"reasons"`
	LimitedBy     string   `json:"limited_by"`
	Estimated     bool     `json:"estimated"`
}

type QualityResult struct {
	Score     string   `json:"score"` // excelente | bueno | desequilibrado | sin-datos
	Balance   []string `json:"balance"`
	Expansion []string `json:"expansion"`
	FitForUse []string `json:"fit_for_use"`
	NotRated  []string `json:"not_rated"` // temperaturas, estabilidad, fuente… sin evidencia
}

type OSLevel string

const (
	OSMeetsOfficial OSLevel = "cumple-requisitos-oficiales"
	OSDriversOK     OSLevel = "drivers-verificados"
	OSTestedHere    OSLevel = "probado-en-este-equipo"
	OSNotMet        OSLevel = "no-cumple"
	OSUnknown       OSLevel = "sin-datos"
)

type OSResult struct {
	OS      string   `json:"os"` // "Windows 11 24H2", "Ubuntu 24.04 LTS"
	Level   OSLevel  `json:"level"`
	Reasons []string `json:"reasons"`
	Verify  []string `json:"verify,omitempty"` // qué probar en Live USB, etc.
	Source  string   `json:"source"`           // requisitos oficiales con fecha
}

type AIFit string

const (
	AIFitsVRAM    AIFit = "cabe-en-vram"
	AIOffload     AIFit = "descarga-parcial-a-ram"
	AIFitsRAMOnly AIFit = "solo-cpu-ram"
	AINoFit       AIFit = "no-cabe"
	AIUnknown     AIFit = "sin-datos"
)

type AIResult struct {
	Task       string   `json:"task"`
	Model      string   `json:"model"`
	NeededGB   float64  `json:"needed_gb"` // estimación de memoria (pesos + KV)
	Fit        AIFit    `json:"fit"`
	Backend    string   `json:"backend"`                // CUDA | ROCm | Vulkan | CPU | Metal | DirectML
	Measured   bool     `json:"measured"`               // false = estimación
	TokensPerS float64  `json:"tokens_per_s,omitempty"` // sólo si Measured
	Notes      []string `json:"notes"`
}

// ---------------------------------------------------------------------------
// Mercado
// ---------------------------------------------------------------------------

type Offer struct {
	ID               string   `json:"id"`
	Kind             PartKind `json:"kind"`
	Model            string   `json:"model"`
	SKU              string   `json:"sku,omitempty"`
	Variant          string   `json:"variant,omitempty"` // capacidad/variante: "16GB 2x8", "1TB"
	Spec             PartSpec `json:"spec"`
	Store            string   `json:"store"`
	URL              string   `json:"url,omitempty"`
	Condition        string   `json:"condition"`                    // nuevo | usado | reacondicionado
	PriceTransferCLP int64    `json:"price_transfer_clp,omitempty"` // 0 = no informado
	PriceOtherCLP    int64    `json:"price_other_clp,omitempty"`    // tarjeta/otros medios
	ShippingCLP      *int64   `json:"shipping_clp,omitempty"`       // nil = despacho desconocido
	Stock            string   `json:"stock"`                        // disponible | sin-stock | desconocido
	QueriedAt        string   `json:"queried_at"`                   // YYYY-MM-DD
	Region           string   `json:"region,omitempty"`
	Source           string   `json:"source"`  // "csv:archivo.csv", "demo"
	IsDemo           bool     `json:"is_demo"` // datos de demostración: NUNCA presentarlos como precios de mercado
	Stale            bool     `json:"stale"`   // consulta antigua (> N días)
	Warnings         []string `json:"warnings,omitempty"`
}

// BestPrice devuelve el menor precio informado (transferencia u otro) y si es por transferencia.
func (o Offer) BestPrice() (int64, bool) {
	switch {
	case o.PriceTransferCLP > 0 && (o.PriceOtherCLP == 0 || o.PriceTransferCLP <= o.PriceOtherCLP):
		return o.PriceTransferCLP, true
	case o.PriceOtherCLP > 0:
		return o.PriceOtherCLP, false
	}
	return 0, false
}

// ---------------------------------------------------------------------------
// Recomendación
// ---------------------------------------------------------------------------

type Decision string

const (
	DecKeep       Decision = "mantener"
	DecUpgrade    Decision = "mejorar"
	DecReplace    Decision = "cambiar"
	DecWaitVerify Decision = "esperar-y-verificar"
	DecSaveMoney  Decision = "guarda-la-plata"
)

type LineItem struct {
	Description string   `json:"description"`
	Kind        PartKind `json:"kind,omitempty"`
	Offer       *Offer   `json:"offer,omitempty"`
	CostCLP     int64    `json:"cost_clp"`
	CostKnown   bool     `json:"cost_known"`
	Note        string   `json:"note,omitempty"`
}

type Scenario struct {
	Kind            Decision      `json:"kind"` // mantener | mejorar | cambiar
	Title           string        `json:"title"`
	Items           []LineItem    `json:"items"`
	TotalCLP        int64         `json:"total_clp"`
	TotalComplete   bool          `json:"total_complete"` // false si falta despacho u otro costo
	MissingCosts    []string      `json:"missing_costs,omitempty"`
	WithinBudget    bool          `json:"within_budget"`
	Covers          []string      `json:"covers"` // tareas que cumple / capacidad que gana
	RemainingLimits []string      `json:"remaining_limits"`
	Compat          *CompatResult `json:"compat,omitempty"`
	Available       bool          `json:"available"` // false si no hay ofertas para armarlo
	Note            string        `json:"note,omitempty"`
}

// Option: alternativa ordenada para «Tengo $X, ¿qué cambio primero?».
type Option struct {
	Rank          int          `json:"rank"`
	Kind          PartKind     `json:"kind"`
	Title         string       `json:"title"`
	Offer         *Offer       `json:"offer,omitempty"`
	TotalCLP      int64        `json:"total_clp"`
	TotalComplete bool         `json:"total_complete"`
	WithinBudget  bool         `json:"within_budget"`
	Compat        CompatResult `json:"compat"`
	FitBefore     Fit          `json:"fit_before"`
	FitAfter      Fit          `json:"fit_after"`
	Impact        string       `json:"impact"` // alto | medio | bajo | nulo
	ImpactWhy     string       `json:"impact_why"`
}

type PendingCheck struct {
	Question string `json:"question"`
	Why      string `json:"why"`
	Blocks   string `json:"blocks,omitempty"` // qué compra evita equivocar
}

type Recommendation struct {
	Decision      Decision       `json:"decision"`
	Headline      string         `json:"headline"`
	Reason        string         `json:"reason"`
	Confidence    string         `json:"confidence"` // alta | media | baja
	WouldChangeIf string         `json:"would_change_if"`
	Primary       *Option        `json:"primary,omitempty"`
	EstimatedCLP  int64          `json:"estimated_clp"`
	CostComplete  bool           `json:"cost_complete"`
	Scenarios     []Scenario     `json:"scenarios"`
	Options       []Option       `json:"options"`
	Pending       []PendingCheck `json:"pending"`
}

// Report: todo lo que se exporta a JSON y HTML.
type Report struct {
	SchemaVersion  string          `json:"schema_version"`
	GeneratedAt    time.Time       `json:"generated_at"`
	AppVersion     string          `json:"app_version"`
	Inventory      Inventory       `json:"inventory"`
	Request        Request         `json:"request"`
	Profiles       []ProfileResult `json:"profiles"`
	Tier           TierResult      `json:"tier"`
	Rubric         []TierLevel     `json:"rubric"`
	Quality        QualityResult   `json:"quality"`
	OS             []OSResult      `json:"os"`
	AI             []AIResult      `json:"ai,omitempty"`
	Recommendation Recommendation  `json:"recommendation"`
	OfferSources   []string        `json:"offer_sources"`
	DemoData       bool            `json:"demo_data"`     // alguna oferta usada es de demostración
	PerfMeasured   bool            `json:"perf_measured"` // false => todo rendimiento es estimado
	Redacted       bool            `json:"redacted"`
	Diff           *InventoryDiff  `json:"diff,omitempty"`
}

type InventoryDiff struct {
	BeforeAt       time.Time    `json:"before_at"`
	AfterAt        time.Time    `json:"after_at"`
	Changes        []DiffChange `json:"changes"`
	PerfComparable bool         `json:"perf_comparable"`
}

type DiffChange struct {
	Field  string `json:"field"`
	Before string `json:"before"`
	After  string `json:"after"`
}
