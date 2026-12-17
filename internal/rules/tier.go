package rules

import (
	"fmt"
	"strings"

	"quelefalta/internal/model"
)

// classifyTier aplica la rúbrica versionada de 10 niveles.
// La regla: nivel base = min(CPU, RAM, Almacenamiento) — GPU actúa como TOPE para niveles altos.
func classifyTier(inv *model.Inventory) model.TierResult {
	// Verificar datos esenciales
	missing := []string{}
	if !inv.CPU.Name.Known() || !inv.CPU.Cores.Known() || !inv.CPU.Threads.Known() {
		missing = append(missing, "CPU (nombre/núcleos/hilos)")
	}
	if !inv.Memory.TotalGB.Known() {
		missing = append(missing, "RAM total")
	}
	if len(inv.Storage) == 0 || !hasSystemStorage(inv) {
		missing = append(missing, "almacenamiento de sistema")
	}

	if len(missing) > 0 {
		return model.TierResult{
			RubricVersion: RubricVersion,
			Level:         0,
			Nickname:      "Sin clasificar",
			Description:   "Datos esenciales faltantes",
			Unclassified:  true,
			Missing:       missing,
			Reasons:       []string{fmt.Sprintf("Faltan: %s", strings.Join(missing, ", "))},
			LimitedBy:     "datos esenciales",
			Estimated:     true,
		}
	}

	// Obtener métricas clave
	cpuClass := cpuPerformanceClass(inv)
	ramGB := inv.Memory.TotalGB.V
	storageType := systemStorageType(inv)
	gpuClass, vram := gpuPerformanceClass(inv)
	hasDedicatedGPU := hasDedicatedGPU(inv)

	// Nivel base = eslabón más débil entre CPU, RAM, Almacenamiento
	baseLevel := minInt(cpuClass, minInt(ramClass(ramGB), storageClass(storageType)))

	// GPU como tope (ceiling):
	// - Sin GPU dedicada (solo integrada): tope = 5
	// - GPU dedicada clase 1-2 (entry): tope = 5
	// - GPU dedicada clase 3-4 (mid): tope = 6
	// - GPU dedicada clase 5-6 (mid-high): tope = 7
	// - GPU dedicada clase 7-8 (high): tope = 8
	// - GPU dedicada clase 9-10 (top): tope = 9-10 (sin tope adicional)
	gpuCeiling := 10
	if !hasDedicatedGPU {
		gpuCeiling = 5 // Solo iGPU: tope en nivel 5 (Velero)
	} else if gpuClass <= 2 {
		gpuCeiling = 5 // GPU entry: tope en nivel 5
	} else if gpuClass <= 4 {
		gpuCeiling = 6 // GPU mid: tope en nivel 6
	} else if gpuClass <= 6 {
		gpuCeiling = 7 // GPU mid-high: tope en nivel 7
	} else if gpuClass <= 8 {
		gpuCeiling = 8 // GPU high: tope en nivel 8
	}
	// gpuClass 9-10: sin tope (gpuCeiling = 10)

	level := minInt(baseLevel, gpuCeiling)

	// Obtener info del nivel
	nickname, desc, _, _, _ := tierInfo(level)

	// Determinar qué limita
	limitedBy := limitingComponentBase(cpuClass, ramClass(ramGB), storageClass(storageType))
	if level == gpuCeiling && gpuCeiling < baseLevel {
		limitedBy = "gpu (tope)"
	}

	reasons := []string{
		fmt.Sprintf("CPU clase %d (%s)", cpuClass, cpuClassDesc(cpuClass)),
		fmt.Sprintf("RAM %.0f GB (clase %d)", ramGB, ramClass(ramGB)),
		fmt.Sprintf("Almacenamiento: %s (clase %d)", storageType, storageClass(storageType)),
		fmt.Sprintf("GPU clase %d (%.1f GB VRAM dedicada, %s)", gpuClass, vram, map[bool]string{true: "dedicada", false: "integrada"}[hasDedicatedGPU]),
		fmt.Sprintf("Nivel base (CPU/RAM/Storage) = min(%d, %d, %d) = %d", cpuClass, ramClass(ramGB), storageClass(storageType), baseLevel),
		fmt.Sprintf("Tope GPU = %d → Nivel final = min(%d, %d) = %d", gpuCeiling, baseLevel, gpuCeiling, level),
	}

	return model.TierResult{
		RubricVersion: RubricVersion,
		Level:         level,
		Nickname:      nickname,
		Description:   desc,
		Unclassified:  false,
		Missing:       nil,
		Reasons:       reasons,
		LimitedBy:     limitedBy,
		Estimated:     true,
	}
}

func hasDedicatedGPU(inv *model.Inventory) bool {
	for _, g := range inv.GPUs {
		if g.Kind.V == "dedicada" {
			return true
		}
	}
	return false
}

func limitingComponentBase(cpu, ram, storage int) string {
	minVal := cpu
	comp := "cpu"
	if ram < minVal {
		minVal = ram
		comp = "ram"
	}
	if storage < minVal {
		minVal = storage
		comp = "almacenamiento"
	}
	return comp
}

func hasSystemStorage(inv *model.Inventory) bool {
	for _, d := range inv.Storage {
		if d.System.V {
			return true
		}
	}
	return false
}

func systemStorageType(inv *model.Inventory) string {
	for _, d := range inv.Storage {
		if d.System.V {
			bus := d.Bus.V
			media := d.MediaType.V
			if bus == "NVMe" {
				return "NVMe SSD"
			}
			if media == "SSD" {
				return "SATA SSD"
			}
			return "HDD"
		}
	}
	return "desconocido"
}

func cpuPerformanceClass(inv *model.Inventory) int {
	// Catálogo pequeño y documentado de clases de CPU
	// Basado en núcleos/hilos, generación aproximada (via nombre), arquitectura
	cores := inv.CPU.Cores.V
	threads := inv.CPU.Threads.V
	name := strings.ToLower(inv.CPU.Name.V)
	vendor := strings.ToLower(inv.CPU.Vendor.V)

	// Heurística simple por nombre para estimar generación
	gen := 0 // 0=desconocido/antigua, 1=antigua (Nehalem/Sandy/Ivy/Haswell, Zen 1), 2=media (Skylake-Kaby-Coffee, Zen 2), 3=reciente (Alder/Raptor, Zen 3-4), 4=actual (Arrow Lake, Zen 5)
	if strings.Contains(name, "13th") || strings.Contains(name, "14th") || strings.Contains(name, "core ultra") || strings.Contains(name, "ryzen 9000") || strings.Contains(name, "ryzen ai") {
		gen = 4
	} else if strings.Contains(name, "12th") || strings.Contains(name, "11th") || strings.Contains(name, "ryzen 7000") || strings.Contains(name, "ryzen 5000") {
		gen = 3
	} else if strings.Contains(name, "10th") || strings.Contains(name, "9th") || strings.Contains(name, "8th") || strings.Contains(name, "ryzen 3000") || strings.Contains(name, "ryzen 4000") {
		gen = 2
	} else if strings.Contains(name, "7th") || strings.Contains(name, "6th") || strings.Contains(name, "ryzen 1") || strings.Contains(name, "ryzen 1000") {
		gen = 1
	} else {
		// Detectar Ryzen 2000 series (2xxx) por número de modelo
		if strings.Contains(name, "ryzen") {
			// Buscar patrón "ryzen X 2XXX" o "ryzen X 1XXX"
			// name ya está en minúsculas
			if strings.Contains(name, "ryzen 5 2") || strings.Contains(name, "ryzen 7 2") || strings.Contains(name, "ryzen 3 2") ||
				strings.Contains(name, "ryzen 5 1") || strings.Contains(name, "ryzen 7 1") || strings.Contains(name, "ryzen 3 1") {
				gen = 1
			}
		}
		if gen == 0 {
			// Fallback por núcleos/hilos
			if threads >= 16 && cores >= 8 {
				gen = 3
			} else if threads >= 8 && cores >= 4 {
				gen = 2
			} else {
				gen = 1
			}
		}
	}

	// Clase 1-10 combinando núcleos/hilos y generación
	// Núcleos de rendimiento (P-cores) vs E-cores: aproximación simple
	perfCores := cores
	if vendor == "intel" && (strings.Contains(name, "12th") || strings.Contains(name, "13th") || strings.Contains(name, "14th") || strings.Contains(name, "core ultra")) {
		// Hybrid: estimar P-cores ~ cores/2 para 12-14 gen, pero simplificamos
		perfCores = cores // overestimate pero conservador para clasificación
	}

	score := 0
	switch {
	case perfCores >= 16 && threads >= 24 && gen >= 3:
		score = 10
	case perfCores >= 12 && threads >= 20 && gen >= 3:
		score = 9
	case perfCores >= 8 && threads >= 16 && gen >= 3:
		score = 8
	case perfCores >= 6 && threads >= 12 && gen >= 3:
		score = 7
	case perfCores >= 8 && threads >= 16 && gen >= 2:
		score = 6
	case perfCores >= 6 && threads >= 12 && gen >= 2:
		score = 5
	case perfCores >= 4 && threads >= 8 && gen >= 2:
		score = 4
	case perfCores >= 4 && threads >= 4 && gen >= 1:
		score = 3
	case perfCores >= 2 && threads >= 4:
		score = 2
	default:
		score = 1
	}
	return score
}

func cpuClassDesc(class int) string {
	switch class {
	case 10:
		return "HEDT/Workstation actual (16+ P-cores, gen 4)"
	case 9:
		return "High-end actual (12+ P-cores, gen 4)"
	case 8:
		return "High-end (8+ P-cores, gen 3-4)"
	case 7:
		return "Mid-high (6-8 P-cores, gen 3-4)"
	case 6:
		return "Mainstream alto (8 cores, gen 2-3)"
	case 5:
		return "Mainstream (6 cores, gen 2-3)"
	case 4:
		return "Entry-mainstream (4-6 cores, gen 2)"
	case 3:
		return "Entry (4 cores, gen 1-2)"
	case 2:
		return "Básico (2-4 cores, antigua)"
	case 1:
		return "Muy antigua (1-2 cores)"
	default:
		return "desconocido"
	}
}

func ramClass(ramGB float64) int {
	switch {
	case ramGB >= 128:
		return 10
	case ramGB >= 64:
		return 9
	case ramGB >= 48:
		return 8
	case ramGB >= 32:
		return 7
	case ramGB >= 24:
		return 6
	case ramGB >= 16:
		return 5
	case ramGB >= 12:
		return 4
	case ramGB >= 8:
		return 3
	case ramGB >= 4:
		return 2
	default:
		return 1
	}
}

func storageClass(storageType string) int {
	switch storageType {
	case "NVMe SSD":
		return 7 // Base alta para NVMe; velocidad real variaría pero clase 7-10
	case "SATA SSD":
		return 4
	case "HDD":
		return 2
	default:
		return 1
	}
}

func gpuPerformanceClass(inv *model.Inventory) (int, float64) {
	gpu := bestDedicatedGPU(inv)
	if gpu == nil {
		// Gráficos integrados: clase según CPU y VRAM dedicada
		vram := 0.0
		for _, g := range inv.GPUs {
			if g.Kind.V == "integrada" {
				vram = g.DedicatedVRAMGB.V
				break
			}
		}
		// iGPU moderna (Xe, RDNA 2/3) ~ clase 2-3; antigua ~ 1
		name := strings.ToLower(gpuName(inv))
		if strings.Contains(name, "xe") || strings.Contains(name, "rdna") || strings.Contains(name, "780m") || strings.Contains(name, "800m") {
			return 3, vram
		}
		return 1, vram
	}

	vram := gpu.DedicatedVRAMGB.V
	name := strings.ToLower(gpu.Name.V)

	// Clasificación por VRAM y arquitectura aproximada
	// Clase 10: 48+ GB (H100, A100, RTX 6000 Ada)
	// Clase 9: 24 GB (RTX 3090/4090, RX 7900 XTX)
	// Clase 8: 16-20 GB (RTX 4080, RX 7900 XT, RTX 3080 20GB)
	// Clase 7: 12 GB (RTX 3060 12GB, 4070, RX 6700 XT)
	// Clase 6: 10 GB (RTX 3080 10GB, RX 6800)
	// Clase 5: 8 GB (RTX 3070, 4060 Ti 8GB, RX 6600 XT, 6700 10GB)
	// Clase 4: 6 GB (RTX 3060 6GB, 4060, RX 6600, 7600)
	// Clase 3: 4 GB (GTX 1650, RTX 3050, RX 6400, 6500 XT)
	// Clase 2: 2-3 GB (GTX 1050, RX 560)
	// Clase 1: <2 GB o integrada

	archBonus := 0
	if strings.Contains(name, "rtx 40") || strings.Contains(name, "rx 7") || strings.Contains(name, "arc a7") {
		archBonus = 1 // Arquitectura actual
	} else if strings.Contains(name, "rtx 30") || strings.Contains(name, "rx 6") {
		archBonus = 0 // Generación anterior
	} else if strings.Contains(name, "rtx 20") || strings.Contains(name, "gtx 16") || strings.Contains(name, "rx 5") {
		archBonus = -1 // Dos generaciones
	} else {
		archBonus = -2 // Antigua
	}

	class := 1
	switch {
	case vram >= 48:
		class = 10
	case vram >= 24:
		class = 9
	case vram >= 16:
		class = 8
	case vram >= 12:
		class = 7
	case vram >= 10:
		class = 6
	case vram >= 8:
		class = 5
	case vram >= 6:
		class = 4
	case vram >= 4:
		class = 3
	case vram >= 2:
		class = 2
	default:
		class = 1
	}

	class += archBonus
	if class > 10 {
		class = 10
	}
	if class < 1 {
		class = 1
	}
	return class, vram
}

func gpuName(inv *model.Inventory) string {
	for _, g := range inv.GPUs {
		if g.Kind.V == "dedicada" {
			return g.Name.V
		}
	}
	for _, g := range inv.GPUs {
		if g.Kind.V == "integrada" {
			return g.Name.V
		}
	}
	return ""
}

func limitingComponent(cpu, ram, storage, gpu int) string {
	minVal := cpu
	comp := "cpu"
	if ram < minVal {
		minVal = ram
		comp = "ram"
	}
	if storage < minVal {
		minVal = storage
		comp = "almacenamiento"
	}
	if gpu < minVal {
		minVal = gpu
		comp = "gpu"
	}
	return comp
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// tierInfo devuelve la información de cada nivel (1-10)
func tierInfo(level int) (nickname, desc string, criteria, workloads, refs []string) {
	switch level {
	case 1:
		return "Tablón",
			"Equipo muy básico: 1-2 núcleos, ≤4 GB RAM, HDD, gráficos integrados antiguos. Solo tareas triviales.",
			[]string{"CPU: 1-2 núcleos, generación antigua", "RAM: ≤4 GB", "Almacenamiento: HDD", "GPU: integrada antigua (<1 GB VRAM dedicada)"},
			[]string{"Navegación web ligera (1-2 pestañas)", "Editor de texto simple", "Reproducción video 720p"},
			[]string{"Netbook 2010 (Atom N450, 2GB, HDD)", "PC oficina 2008 (Core 2 Duo, 2GB, HDD)"}
	case 2:
		return "Balsa",
			"Equipo básico funcional: 2-4 núcleos, 4-8 GB RAM, HDD o SATA SSD, iGPU o GPU entry antigua. Ofimática ligera.",
			[]string{"CPU: 2-4 núcleos, gen 1-2", "RAM: 4-8 GB", "Almacenamiento: HDD o SATA SSD", "GPU: integrada básica o entry (1-2 GB VRAM)"},
			[]string{"Ofimática básica", "Navegación web (5-10 pestañas)", "Video 1080p", "Juegos muy ligeros 2D"},
			[]string{"Office PC 2014 (i5-4400, 8GB, SSD SATA)", "Laptop 2015 (i3-5005U, 4GB, HDD)"}
	case 3:
		return "Bote a remo",
			"Equipo entrada mainstream: 4 núcleos/4-8 hilos, 8-12 GB RAM, SATA SSD, iGPU decente o GPU entry (3-4 GB). Ofimática fluida, programación ligera.",
			[]string{"CPU: 4 núcleos, 4-8 hilos, gen 2", "RAM: 8-12 GB", "Almacenamiento: SATA SSD", "GPU: iGPU moderna (Xe, Vega) o GPU entry 3-4 GB"},
			[]string{"Ofimática fluida", "Programación web/frontend", "Multitarea moderada", "Gaming 1080p bajo (eSports)", "IA chat: modelos pequeños solo CPU"},
			[]string{"Laptop 2020 (Ryzen 5 4500U, 8GB, NVMe)", "Desktop 2018 (i5-8400, 16GB, SATA SSD, GTX 1050 Ti)"}
	case 4:
		return "Lancha",
			"Equipo mainstream sólido: 4-6 núcleos/8-12 hilos gen 2-3, 16 GB RAM, NVMe, GPU 4-6 GB. Ofimática, programación, gaming 1080p medio, IA chat CPU.",
			[]string{"CPU: 4-6 núcleos, 8-12 hilos, gen 2-3", "RAM: 16 GB", "Almacenamiento: NVMe SSD", "GPU: dedicada 4-6 GB (GTX 1650 Super, RTX 3050, RX 6600)"},
			[]string{"Programación full-stack", "Docker ligero", "Gaming 1080p medio/alto", "Edición 1080p básica", "IA chat: 7-8B Q4 en CPU/offload"},
			[]string{"Desktop 2021 (Ryzen 5 5600, 16GB, NVMe, RTX 3060 12GB)", "Laptop 2022 (i7-12650H, 16GB, NVMe, RTX 3060 6GB)"}
	case 5:
		return "Velero",
			"Equipo mainstream alto: 6-8 núcleos/12-16 hilos gen 3, 16-24 GB RAM, NVMe rápido, GPU 8 GB. Gaming 1080p/1440p, edición 1080p/1440p, IA chat GPU.",
			[]string{"CPU: 6-8 núcleos, 12-16 hilos, gen 3", "RAM: 16-24 GB", "Almacenamiento: NVMe gen 4", "GPU: dedicada 8 GB (RTX 3070, 4060 Ti 8GB, RX 6700 XT)"},
			[]string{"Gaming 1440p alto", "Edición 1440p fluida", "Compilación grande", "Docker/VMs moderadas", "IA chat: 7-13B Q4 en VRAM"},
			[]string{"Desktop 2022 (i7-12700K, 32GB, NVMe, RTX 3070)", "Workstation 2023 (Ryzen 9 7900, 32GB, NVMe, RX 6700 XT)"}
	case 6:
		return "Yate",
			"Equipo high-end: 8-12 núcleos/16-24 hilos gen 3-4, 32 GB RAM, NVMe gen 4, GPU 10-12 GB. Gaming 1440p/4K, edición 4K, IA 13B VRAM.",
			[]string{"CPU: 8-12 núcleos, 16-24 hilos, gen 3-4", "RAM: 32 GB", "Almacenamiento: NVMe gen 4", "GPU: dedicada 10-12 GB (RTX 3080 10GB, 3060 12GB, 4070, RX 6800)"},
			[]string{"Gaming 4K con upscaling", "Edición 4K fluida", "IA chat: 13-30B Q4 en VRAM", "IA imágenes: SDXL fluido", "VMs pesadas, compilación paralela"},
			[]string{"Desktop 2023 (i7-13700K, 32GB, NVMe, RTX 4070)", "Workstation 2024 (Ryzen 9 7900X, 64GB, NVMe, RTX 4070 Ti)"}
	case 7:
		return "Crucero",
			"Equipo entusiasta/workstation: 12-16 núcleos/24-32 hilos gen 4, 48-64 GB RAM, NVMe gen 4/5, GPU 12-16 GB. 4K gaming, IA 30B+ VRAM, render profesional.",
			[]string{"CPU: 12-16 núcleos, 24-32 hilos, gen 4", "RAM: 48-64 GB", "Almacenamiento: NVMe gen 5", "GPU: dedicada 12-16 GB (RTX 4080, RX 7900 XT, RTX 3090 24GB)"},
			[]string{"Gaming 4K nativo alto", "Render 3D/Video 4K/8K", "IA chat: 30-70B Q4 en VRAM", "IA imágenes: SDXL + ControlNet", "Múltiples VMs, compilación masiva"},
			[]string{"Workstation 2024 (i9-14900K, 64GB, NVMe, RTX 4080)", "Threadripper 7000 (24C, 128GB, NVMe, RTX 4090)"}
	case 8:
		return "Portaaviones",
			"Equipo workstation/server extremo: 16-24+ núcleos, 64-128 GB RAM, NVMe RAID, GPU 20-24 GB. Cargas profesionales continuas, IA 70B+ VRAM, HPC ligero.",
			[]string{"CPU: 16-24+ núcleos, gen 4-5", "RAM: 64-128 GB", "Almacenamiento: NVMe RAID/enterprise", "GPU: 20-24 GB (RTX 3090/4090 24GB, RX 7900 XTX, RTX 6000 Ada 48GB)"},
			[]string{"IA chat: 70B+ Q4 en VRAM (o multi-GPU)", "Entrenamiento LoRA/fine-tune", "Simulación científica", "Render farm node", "Bases de datos en memoria"},
			[]string{"RTX 4090 24GB + i9-14900K/Threadripper, 128GB", "Dual RTX 3090 24GB + EPYC, 256GB"}
	case 9:
		return "Transbordador espacial",
			"Equipo HPC/IA dedicado: 32-64+ núcleos, 128-256+ GB RAM, storage tiered, multi-GPU 48+ GB VRAM total. LLM training, HPC, IA research.",
			[]string{"CPU: 32-64+ núcleos (EPYC/Xeon/Threadripper Pro)", "RAM: 128-256+ GB DDR5/RDIMM", "Almacenamiento: NVMe U.2/U.3 tiered + HDD cold", "GPU: multi-GPU 48+ GB VRAM total (2x/4x/8x RTX 4090/6000 Ada, H100)"},
			[]string{"Entrenamiento LLM 7-70B (full/fine-tune)", "Inferencia masiva paralela", "Simulación CFD/FEA", "Render farm masivo", "Genómica, clima, física"},
			[]string{"4x RTX 4090 + Threadripper Pro 7995WX, 256GB", "8x H100 80GB (DGX), 2TB RAM"}
	case 10:
		return "PC NASA",
			"Supercomputadora / clúster: 100+ núcleos, TBs de RAM, storage exascale, miles de GPUs. Investigación frontera, entrenamiento foundation models.",
			[]string{"CPU: 100+ núcleos (clúster EPYC/Xeon)", "RAM: 1-10+ TB", "Almacenamiento: Lustre/GPFS exascale", "GPU: miles (H100/B200, Blackwell)"},
			[]string{"Entrenamiento GPT-4 class (trillones tokens)", "Simulación cuántica/climática exascale", "IA fundacional multimodal", "Investigación física de partículas"},
			[]string{"Frontier/El Capitan (exascale)", "DGX SuperPOD (miles de GPUs)", "Cluster Aurora (Intel GPU Max)"}
	default:
		return "Desconocido", "Nivel fuera de rango", nil, nil, nil
	}
}

// Rubric publica los 10 niveles con descripción, criterios y cargas de ejemplo.
func rubric() []model.TierLevel {
	var levels []model.TierLevel
	for i := 1; i <= 10; i++ {
		nick, desc, crit, work, refs := tierInfo(i)
		levels = append(levels, model.TierLevel{
			Level:       i,
			Nickname:    nick,
			Description: desc,
			Criteria:    crit,
			Workloads:   work,
			Reference:   refs,
		})
	}
	return levels
}
