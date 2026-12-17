package rules

import (
	"fmt"
	"strings"

	"quelefalta/internal/model"
)

// evaluateProfiles evalúa cada perfil solicitado.
func evaluateProfiles(inv *model.Inventory, req model.Request) []model.ProfileResult {
	var results []model.ProfileResult

	for _, pid := range req.Profiles {
		switch pid {
		case model.ProfOffice:
			results = append(results, evalOffice(inv))
		case model.ProfStudyDev:
			results = append(results, evalProgramming(inv))
		case model.ProfMultitask:
			results = append(results, evalMultitask(inv))
		case model.ProfGaming1080:
			results = append(results, evalGaming(inv, "1080p"))
		case model.ProfGaming1440:
			results = append(results, evalGaming(inv, "1440p"))
		case model.ProfGaming4K:
			results = append(results, evalGaming(inv, "4k"))
		case model.ProfMedia:
			results = append(results, evalMedia(inv))
		case model.ProfAIChat:
			results = append(results, evalAIChat(inv, req))
		case model.ProfAITranscr:
			results = append(results, evalAITranscription(inv))
		case model.ProfAIImage:
			results = append(results, evalAIImage(inv))
		case model.ProfLegacyLab:
			results = append(results, evalLegacyLab(inv))
		default:
			results = append(results, model.ProfileResult{
				Profile:   pid,
				Label:     string(pid),
				Fit:       model.FitUnknown,
				Limiting:  "sin-datos",
				Estimated: true,
			})
		}
	}
	return results
}

// ---------- OFIMÁTICA ----------
func evalOffice(inv *model.Inventory) model.ProfileResult {
	ramGB := inv.Memory.TotalGB.V
	hasSSD := hasSystemSSD(inv)
	cpuCores := inv.CPU.Cores.V

	evidence := []model.Evidence{
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
		{Field: "storage.system_is_ssd", Value: fmt.Sprintf("%v", hasSSD), Provenance: model.Inferred, Source: "análisis de discos"},
		{Field: "cpu.cores", Value: fmt.Sprintf("%.0f", cpuCores), Provenance: inv.CPU.Cores.P, Source: inv.CPU.Cores.Src},
	}

	// Umbrales: ≥16 GB + SSD = cumple; ≥8 GB + SSD = cumple-con-limites; <8 GB o sin SSD = no-cumple
	fit := model.FitInsufficient
	limiting := "ram"
	why := ""
	works := []string{}

	if ramGB >= 16 && hasSSD {
		fit = model.FitGood
		limiting = "ninguno"
		why = "RAM ≥16 GB y SSD de sistema"
		works = []string{"Navegación web fluida", "Ofimática (Office/LibreOffice/Google Docs)", "Videollamadas", "Múltiples pestañas"}
	} else if ramGB >= 8 && hasSSD {
		fit = model.FitLimited
		limiting = "ram"
		why = "RAM 8-15 GB: funciona pero límite con muchas pestañas/apps abiertas"
		works = []string{"Ofimática básica", "Navegación moderada", "Videollamadas"}
	} else if ramGB >= 8 && !hasSSD {
		fit = model.FitLimited
		limiting = "almacenamiento"
		why = "RAM suficiente pero sin SSD de sistema: arranque y apps lentos"
		works = []string{"Ofimática básica (lento)"}
	} else {
		fit = model.FitInsufficient
		limiting = "ram"
		why = fmt.Sprintf("RAM %.0f GB < 8 GB mínimo", ramGB)
		works = []string{}
	}

	impactUpgrade := model.PartRAM
	impactWhy := "Más RAM permite más apps/pestañas simultáneas"
	if !hasSSD {
		impactUpgrade = model.PartSSD
		impactWhy = "SSD de sistema acelera arranque y apertura de apps drásticamente"
	}

	return model.ProfileResult{
		Profile:       model.ProfOffice,
		Label:         "Ofimática y videollamadas",
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why,
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- PROGRAMACIÓN ----------
func evalProgramming(inv *model.Inventory) model.ProfileResult {
	ramGB := inv.Memory.TotalGB.V
	hasSSD := hasSystemSSD(inv)
	cpuCores := inv.CPU.Cores.V
	cpuThreads := inv.CPU.Threads.V

	evidence := []model.Evidence{
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
		{Field: "storage.system_is_ssd", Value: fmt.Sprintf("%v", hasSSD), Provenance: model.Inferred, Source: "análisis de discos"},
		{Field: "cpu.cores", Value: fmt.Sprintf("%.0f", cpuCores), Provenance: inv.CPU.Cores.P, Source: inv.CPU.Cores.Src},
		{Field: "cpu.threads", Value: fmt.Sprintf("%.0f", cpuThreads), Provenance: inv.CPU.Threads.P, Source: inv.CPU.Threads.Src},
	}

	fit := model.FitInsufficient
	limiting := "ram"
	why := ""
	works := []string{}

	// Umbrales actualizados según arquitecto:
	// "cumple" con ≥16 GB + SSD en el sistema + ≥4 núcleos/8 hilos (o ≥6 núcleos)
	// "cumple con límites" con 8-15 GB
	// 32 GB es recomendado sólo para Docker/VMs pesadas: se dice en WorksToday/LimitingWhy, no como requisito de "cumple"
	if ramGB >= 16 && hasSSD && cpuThreads >= 8 {
		fit = model.FitGood
		limiting = "ninguno"
		why = "RAM ≥16 GB, SSD, ≥8 hilos: desarrollo full-stack, compilación, IDE pesados"
		works = []string{"Desarrollo web/app full-stack", "Compilación (Go, Rust, C++)", "IDE (VS Code, IntelliJ, Rider)", "Docker (varios contenedores)", "32+ GB recomendado para Docker/VMs pesadas simultáneas"}
	} else if ramGB >= 8 && hasSSD {
		fit = model.FitLimited
		limiting = "ram"
		why = "RAM 8-15 GB: desarrollo ligero, sin Docker/VMs pesados"
		works = []string{"Desarrollo web frontend", "Scripts, Python, Node", "IDE ligero", "Compilación pequeña/mediana"}
	} else {
		fit = model.FitInsufficient
		if !hasSSD {
			limiting = "almacenamiento"
			why = "Sin SSD: I/O muy lento para compilar e indexar"
		} else {
			why = fmt.Sprintf("RAM %.0f GB < 8 GB mínimo", ramGB)
		}
	}

	impactUpgrade := model.PartRAM
	impactWhy := "Más RAM permite caches, Docker, VMs, compilación paralela"
	if !hasSSD {
		impactUpgrade = model.PartSSD
		impactWhy = "SSD acelera indexación, git, compilación, carga de IDE"
	} else if cpuThreads < 8 {
		impactUpgrade = model.PartCPU
		impactWhy = "Más hilos aceleran compilación paralela y tareas concurrentes"
	}

	return model.ProfileResult{
		Profile:       model.ProfStudyDev,
		Label:         "Estudio y programación",
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why,
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- MULTITAREA ----------
func evalMultitask(inv *model.Inventory) model.ProfileResult {
	ramGB := inv.Memory.TotalGB.V
	cpuThreads := inv.CPU.Threads.V
	hasSSD := hasSystemSSD(inv)

	evidence := []model.Evidence{
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
		{Field: "cpu.threads", Value: fmt.Sprintf("%.0f", cpuThreads), Provenance: inv.CPU.Threads.P, Source: inv.CPU.Threads.Src},
		{Field: "storage.system_is_ssd", Value: fmt.Sprintf("%v", hasSSD), Provenance: model.Inferred, Source: "análisis"},
	}

	fit := model.FitInsufficient
	limiting := "ram"
	why := ""
	works := []string{}

	if ramGB >= 32 && cpuThreads >= 12 && hasSSD {
		fit = model.FitGood
		limiting = "ninguno"
		why = "RAM abundante, muchos hilos, SSD: decenas de apps/pestañas"
		works = []string{"20+ pestañas navegador", "Apps ofimáticas + chat + música + VM ligera", "Cambio instantáneo entre tareas"}
	} else if ramGB >= 16 && cpuThreads >= 8 && hasSSD {
		fit = model.FitLimited
		limiting = "ram"
		why = "Buen equilibrio, pero RAM límite con cargas pesadas sostenidas"
		works = []string{"10-15 pestañas", "Varias apps abiertas", "Una VM ligera"}
	} else if ramGB >= 8 && hasSSD {
		fit = model.FitLimited
		limiting = "ram"
		why = "RAM justa: swapping frecuente con muchas apps"
		works = []string{"5-10 pestañas", "3-4 apps simultáneas"}
	} else {
		fit = model.FitInsufficient
		if !hasSSD {
			limiting = "almacenamiento"
			why = "Sin SSD: latencia alta al cambiar de tarea"
		} else {
			why = fmt.Sprintf("RAM %.0f GB insuficiente", ramGB)
		}
	}

	impactUpgrade := model.PartRAM
	impactWhy := "Más RAM reduce swapping y permite más apps abiertas"
	if !hasSSD {
		impactUpgrade = model.PartSSD
		impactWhy = "SSD elimina latencia de swap y cambio de tarea"
	}

	return model.ProfileResult{
		Profile:       model.ProfMultitask,
		Label:         "Multitarea intensiva",
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why,
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- GAMING ----------
func evalGaming(inv *model.Inventory, resolution string) model.ProfileResult {
	gpu := bestDedicatedGPU(inv)
	cpuThreads := inv.CPU.Threads.V
	ramGB := inv.Memory.TotalGB.V
	hasSSD := hasSystemSSD(inv)

	vram := 0.0
	gpuName := "ninguna"
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
		gpuName = gpu.Name.V
	}

	evidence := []model.Evidence{
		{Field: "gpu.dedicated_vram_gb", Value: fmt.Sprintf("%.1f GB", vram), Provenance: model.Inferred, Source: "mejor GPU dedicada"},
		{Field: "gpu.name", Value: gpuName, Provenance: model.Inferred, Source: "mejor GPU dedicada"},
		{Field: "cpu.threads", Value: fmt.Sprintf("%.0f", cpuThreads), Provenance: inv.CPU.Threads.P, Source: inv.CPU.Threads.Src},
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
		{Field: "storage.system_is_ssd", Value: fmt.Sprintf("%v", hasSSD), Provenance: model.Inferred, Source: "análisis"},
	}

	var fit model.Fit
	limiting := "gpu"
	why := ""
	works := []string{}
	impactUpgrade := model.PartGPU
	impactWhy := "GPU dedicada con más VRAM y potencia gráfica"

	// Umbrales por resolución (VRAM mínima, GPU clase)
	switch resolution {
	case "1080p":
		// 1080p: ≥6 GB VRAM + 8+ hilos + 16 GB RAM = bueno; ≥4 GB + 6 hilos + 16 GB = limitado
		if vram >= 6 && cpuThreads >= 8 && ramGB >= 16 && hasSSD {
			fit = model.FitGood
			limiting = "ninguno"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM) + CPU %dh + RAM %.0f GB: 1080p alto/ultra 60+ FPS", gpuName, vram, int(cpuThreads), ramGB)
			works = []string{"1080p alto/ultra 60+ FPS en títulos modernos", "eSports 144+ FPS"}
		} else if vram >= 4 && cpuThreads >= 6 && ramGB >= 16 {
			fit = model.FitLimited
			limiting = "gpu"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM): 1080p medio/alto 60 FPS, títulos exigentes en bajo", gpuName, vram)
			works = []string{"1080p medio/alto 60 FPS", "eSports 100+ FPS"}
		} else if vram > 0 {
			fit = model.FitLimited
			limiting = "gpu"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM): 1080p bajo/medio, posible CPU bottleneck", gpuName, vram)
			works = []string{"1080p bajo/medio 30-60 FPS"}
		} else {
			fit = model.FitInsufficient
			limiting = "gpu"
			why = "Solo gráficos integrados: juegos muy ligeros / eSports en bajo"
			works = []string{"Juegos 2D, eSports muy ligeros (LoL, CS:GO en bajo)"}
			impactUpgrade = model.PartGPU
			impactWhy = "GPU dedicada es esencial para gaming"
		}
	case "1440p":
		if vram >= 10 && cpuThreads >= 12 && ramGB >= 16 && hasSSD {
			fit = model.FitGood
			limiting = "ninguno"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM) + CPU %dh: 1440p alto 60+ FPS", gpuName, vram, int(cpuThreads))
			works = []string{"1440p alto/ultra 60+ FPS", "Ray tracing en títulos compatibles"}
		} else if vram >= 8 && cpuThreads >= 8 && ramGB >= 16 {
			fit = model.FitLimited
			limiting = "gpu"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM): 1440p medio/alto, VRAM límite en texturas ultra", gpuName, vram)
			works = []string{"1440p medio/alto 60 FPS"}
		} else if vram > 0 {
			fit = model.FitLimited
			limiting = "gpu"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM): 1440p bajo/medio, VRAM insuficiente", gpuName, vram)
			works = []string{"1440p bajo/medio 30-60 FPS"}
		} else {
			fit = model.FitInsufficient
			limiting = "gpu"
			why = "Gráficos integrados: no apto para 1440p gaming"
			works = []string{}
		}
	case "4k":
		if vram >= 16 && cpuThreads >= 16 && ramGB >= 32 && hasSSD {
			fit = model.FitGood
			limiting = "ninguno"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM) + CPU %dh + RAM %.0f GB: 4K 60 FPS", gpuName, vram, int(cpuThreads), ramGB)
			works = []string{"4K 60 FPS en títulos optimizados", "4K DLSS/FSR calidad"}
		} else if vram >= 12 && cpuThreads >= 12 && ramGB >= 16 {
			fit = model.FitLimited
			limiting = "gpu"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM): 4K medio con upscaling (DLSS/FSR)", gpuName, vram)
			works = []string{"4K medio con upscaling 40-60 FPS"}
		} else if vram > 0 {
			fit = model.FitLimited
			limiting = "gpu"
			why = fmt.Sprintf("GPU %s (%.1f GB VRAM): 4K no viable nativo, solo con upscaling agresivo", gpuName, vram)
			works = []string{"4K solo con upscaling rendimiento"}
		} else {
			fit = model.FitInsufficient
			limiting = "gpu"
			why = "Gráficos integrados: no apto para 4K gaming"
			works = []string{}
		}
	}

	profileID := model.ProfileID("gaming-" + resolution)
	label := "Gaming " + resolution
	if resolution == "4k" {
		label = "Gaming 4K"
	}

	return model.ProfileResult{
		Profile:       profileID,
		Label:         label,
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why,
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- EDICIÓN AUDIOVISUAL ----------
func evalMedia(inv *model.Inventory) model.ProfileResult {
	gpu := bestDedicatedGPU(inv)
	ramGB := inv.Memory.TotalGB.V
	hasSSD := hasSystemSSD(inv)
	cpuThreads := inv.CPU.Threads.V

	vram := 0.0
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
	}

	evidence := []model.Evidence{
		{Field: "gpu.dedicated_vram_gb", Value: fmt.Sprintf("%.1f GB", vram), Provenance: model.Inferred, Source: "mejor GPU dedicada"},
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
		{Field: "cpu.threads", Value: fmt.Sprintf("%.0f", cpuThreads), Provenance: inv.CPU.Threads.P, Source: inv.CPU.Threads.Src},
		{Field: "storage.system_is_ssd", Value: fmt.Sprintf("%v", hasSSD), Provenance: model.Inferred, Source: "análisis"},
	}

	fit := model.FitInsufficient
	limiting := "ram"
	why := ""
	works := []string{}
	impactUpgrade := model.PartRAM
	impactWhy := "Más RAM para timeline, cachés, previews"

	// ≥32 GB RAM + ≥8 GB VRAM + SSD + 12+ hilos = bueno
	if ramGB >= 32 && vram >= 8 && hasSSD && cpuThreads >= 12 {
		fit = model.FitGood
		limiting = "ninguno"
		why = fmt.Sprintf("RAM %.0f GB + VRAM %.1f GB + %d hilos: 4K editing, After Effects, DaVinci fluido", ramGB, vram, int(cpuThreads))
		works = []string{"Edición 4K fluida", "After Effects / DaVinci Resolve", "Efectos complejos, color grading", "Múltiples capas y previews"}
		impactUpgrade = model.PartGPU
		impactWhy = "Más VRAM para timeline 4K/8K y efectos GPU"
	} else if ramGB >= 16 && vram >= 6 && hasSSD && cpuThreads >= 8 {
		fit = model.FitLimited
		limiting = "ram"
		why = fmt.Sprintf("RAM %.0f GB + VRAM %.1f GB: 1080p/1440p editing fluido, 4K con proxies", ramGB, vram)
		works = []string{"Edición 1080p/1440p fluida", "4K con proxies/optimized media", "Efectos moderados"}
		impactUpgrade = model.PartRAM
		impactWhy = "32+ GB RAM para 4K nativo y cachés grandes"
	} else if ramGB >= 16 && vram > 0 && hasSSD {
		fit = model.FitLimited
		limiting = "vram"
		why = fmt.Sprintf("RAM %.0f GB OK pero VRAM %.1f GB límite para timeline GPU", ramGB, vram)
		works = []string{"Edición 1080p básica", "Cortes simples, pocos efectos"}
		impactUpgrade = model.PartGPU
		impactWhy = "Más VRAM acelera decodificación/efectos GPU"
	} else {
		fit = model.FitInsufficient
		if !hasSSD {
			limiting = "almacenamiento"
			why = "Sin SSD: I/O insuficiente para media assets"
		} else if ramGB < 16 {
			limiting = "ram"
			why = fmt.Sprintf("RAM %.0f GB < 16 GB mínimo", ramGB)
		} else {
			limiting = "vram"
			why = "VRAM 0 o integrada: sin aceleración GPU"
		}
		works = []string{}
	}

	return model.ProfileResult{
		Profile:       model.ProfMedia,
		Label:         "Edición audiovisual",
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why,
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- IA CHAT ----------
func evalAIChat(inv *model.Inventory, req model.Request) model.ProfileResult {
	// Usar AIChatSpec si viene en request, sino default documentado
	spec := req.AIChat
	defaultUsed := false
	if spec == nil {
		defaultUsed = true
		spec = &model.AIChatSpec{
			ModelName: "Llama 3.1 8B (default)",
			ParamsB:   8,
			Quant:     "Q4_K_M",
			ContextK:  8,
			Runtime:   "llama.cpp",
		}
	}

	// Calcular memoria necesaria
	neededGB := estimateAIChatMemory(spec.ParamsB, spec.Quant, spec.ContextK)

	// VRAM dedicada disponible
	gpu := bestDedicatedGPU(inv)
	vram := 0.0
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
	}

	// Se reservan 4 GB de RAM para el sistema y las aplicaciones abiertas (supuesto documentado).
	ramGB := inv.Memory.TotalGB.V - aiRAMReserveGB
	if ramGB < 0 {
		ramGB = 0
	}
	totalVRAMPlusRAM := vram + ramGB

	evidence := []model.Evidence{
		{Field: "ai.model", Value: spec.ModelName, Provenance: model.UserProvided, Source: "request"},
		{Field: "ai.params_b", Value: fmt.Sprintf("%.0fB", spec.ParamsB), Provenance: model.UserProvided, Source: "request"},
		{Field: "ai.quant", Value: spec.Quant, Provenance: model.UserProvided, Source: "request"},
		{Field: "ai.context_k", Value: fmt.Sprintf("%dk", spec.ContextK), Provenance: model.UserProvided, Source: "request"},
		{Field: "ai.needed_gb", Value: fmt.Sprintf("%.2f GB", neededGB), Provenance: model.Inferred, Source: "fórmula documentada"},
		{Field: "gpu.dedicated_vram_gb", Value: fmt.Sprintf("%.1f GB", vram), Provenance: model.Inferred, Source: "mejor GPU dedicada"},
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
	}

	fit := model.AINoFit
	why := ""
	notes := []string{}

	if defaultUsed {
		notes = append(notes, "Usando default documentado: Llama 3.1 8B Q4_K_M contexto 8k (no se proveyó AIChatSpec)")
	}

	// Fit logic
	if vram >= neededGB {
		fit = model.AIFitsVRAM
		why = fmt.Sprintf("Modelo cabe entero en VRAM dedicada (%.1f GB ≥ %.2f GB)", vram, neededGB)
	} else if totalVRAMPlusRAM >= neededGB && vram > 0 {
		fit = model.AIOffload
		why = fmt.Sprintf("Modelo no cabe en VRAM (%.1f GB) pero cabe en VRAM+RAM (%.1f GB); offload parcial", vram, totalVRAMPlusRAM)
	} else if ramGB >= neededGB {
		fit = model.AIFitsRAMOnly
		why = fmt.Sprintf("Sin GPU dedicada o VRAM insuficiente; modelo cabe en RAM del sistema (%.0f GB ≥ %.2f GB)", ramGB, neededGB)
	} else {
		fit = model.AINoFit
		why = fmt.Sprintf("Modelo requiere %.2f GB; VRAM %.1f GB + RAM %.0f GB = %.1f GB insuficiente", neededGB, vram, ramGB, totalVRAMPlusRAM)
	}

	notes = append(notes, fmt.Sprintf("Fórmula: pesos (params × bits/8) + KV cache (2 × layers × head_dim × context × 2 bytes) + overhead ~10%%; cuantización %s ≈ %.1f bits/param", spec.Quant, quantBits(spec.Quant)))

	return model.ProfileResult{
		Profile:       model.ProfAIChat,
		Label:         "IA local - Chat (LLM)",
		Fit:           aiFitToFit(fit),
		WorksToday:    aiWorksToday(fit),
		Limiting:      aiLimiting(fit),
		LimitingWhy:   why,
		ImpactUpgrade: model.PartGPU,
		ImpactWhy:     "Más VRAM permite modelos mayores y/o inferencia más rápida",
		Estimated:     true,
		Evidence:      evidence,
	}
}

// estimateAIChatMemory y quantBits están en ai.go para evitar duplicación

// ---------- IA TRANSCRIPCIÓN ----------
func evalAITranscription(inv *model.Inventory) model.ProfileResult {
	ramGB := inv.Memory.TotalGB.V
	gpu := bestDedicatedGPU(inv)
	vram := 0.0
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
	}

	// Whisper tamaños: tiny(39M) ~1GB, base(74M) ~1.5GB, small(244M) ~2.5GB, medium(769M) ~5.5GB, large(1550M) ~10.5GB
	// Con fp16: params * 2 bytes. Usar CPU si no hay GPU.

	evidence := []model.Evidence{
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
		{Field: "gpu.dedicated_vram_gb", Value: fmt.Sprintf("%.1f GB", vram), Provenance: model.Inferred, Source: "mejor GPU dedicada"},
	}

	fit := model.FitGood
	limiting := "ninguno"
	why := "Whisper tiny/base/small caben en CPU RAM; medium/large requieren GPU con ≥6 GB VRAM para velocidad"
	works := []string{"Whisper tiny/base/small en CPU (rápido)", "Whisper medium/large en GPU dedicada (recomendado)"}
	impactUpgrade := model.PartGPU
	impactWhy := "GPU acelera 10-50x vs CPU para modelos medianos/grandes"

	if ramGB < 4 {
		fit = model.FitLimited
		limiting = "ram"
		why = "RAM < 4 GB: solo Whisper tiny viable"
		works = []string{"Whisper tiny en CPU"}
	}

	return model.ProfileResult{
		Profile:       model.ProfAITranscr,
		Label:         "IA local - Transcripción (Whisper)",
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why,
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- IA IMÁGENES ----------
func evalAIImage(inv *model.Inventory) model.ProfileResult {
	gpu := bestDedicatedGPU(inv)
	vram := 0.0
	gpuName := "ninguna"
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
		gpuName = gpu.Name.V
	}

	ramGB := inv.Memory.TotalGB.V

	// SD 1.5: ~4 GB VRAM mínimo (6+ GB cómodo); SDXL: ~8 GB mínimo (12+ GB cómodo)
	// CPU offload: muy lento, >10 min/imagen

	evidence := []model.Evidence{
		{Field: "gpu.dedicated_vram_gb", Value: fmt.Sprintf("%.1f GB", vram), Provenance: model.Inferred, Source: "mejor GPU dedicada"},
		{Field: "gpu.name", Value: gpuName, Provenance: model.Inferred, Source: "mejor GPU dedicada"},
		{Field: "memory.total_gb", Value: fmt.Sprintf("%.0f GB", ramGB), Provenance: inv.Memory.TotalGB.P, Source: inv.Memory.TotalGB.Src},
	}

	fit := model.FitInsufficient
	limiting := "vram"
	why := ""
	works := []string{}
	impactUpgrade := model.PartGPU
	impactWhy := "VRAM dedicada es crítica: SD 1.5 necesita ≥4 GB, SDXL ≥8 GB"

	if vram >= 12 {
		fit = model.FitGood
		limiting = "ninguno"
		why = fmt.Sprintf("GPU %s (%.1f GB VRAM): SD 1.5 y SDXL fluidos, alta resolución", gpuName, vram)
		works = []string{"SD 1.5 512x512/768x768 <2s", "SDXL 1024x1024 <4s", "ControlNet, LoRAs, inpainting"}
	} else if vram >= 8 {
		fit = model.FitGood
		limiting = "ninguno"
		why = fmt.Sprintf("GPU %s (%.1f GB VRAM): SDXL viable, SD 1.5 muy fluido", gpuName, vram)
		works = []string{"SD 1.5 muy fluido", "SDXL 1024x1024 ~5-8s", "LoRAs básicos"}
	} else if vram >= 6 {
		fit = model.FitLimited
		limiting = "vram"
		why = fmt.Sprintf("GPU %s (%.1f GB VRAM): SD 1.5 fluido, SDXL con offload lento", gpuName, vram)
		works = []string{"SD 1.5 512x512 fluido", "SDXL con offload a RAM (lento)"}
	} else if vram >= 4 {
		fit = model.FitLimited
		limiting = "vram"
		why = fmt.Sprintf("GPU %s (%.1f GB VRAM): SD 1.5 justo, optimizaciones necesarias", gpuName, vram)
		works = []string{"SD 1.5 512x512 con xformers/attention slicing"}
	} else if vram > 0 {
		fit = model.FitLimited
		limiting = "vram"
		why = fmt.Sprintf("GPU %s (%.1f GB VRAM): solo SD 1.5 con offload agresivo, muy lento", gpuName, vram)
		works = []string{"SD 1.5 solo con offload CPU (muy lento)"}
	} else {
		fit = model.FitInsufficient
		limiting = "vram"
		why = "Sin GPU dedicada: generación de imágenes en CPU extremadamente lenta (>10 min/imagen)"
		works = []string{}
	}

	return model.ProfileResult{
		Profile:       model.ProfAIImage,
		Label:         "IA local - Generación de imágenes (Stable Diffusion)",
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why,
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- LABORATORIO ----------
func evalLegacyLab(inv *model.Inventory) model.ProfileResult {
	evidence := []model.Evidence{}
	risks := []string{}
	works := []string{}

	// Verificar deps
	for _, dep := range inv.Deps {
		evidence = append(evidence, model.Evidence{
			Field:      "dependency." + dep.Name,
			Value:      dep.Requirement,
			Provenance: model.UserProvided,
			Source:     "manual",
		})
		risks = append(risks, fmt.Sprintf("Dep: %s → %s", dep.Name, dep.Requirement))
	}

	// Windows version
	osName := inv.OS.Name.V
	osVersion := inv.OS.Version.V
	evidence = append(evidence, model.Evidence{
		Field:      "os.name",
		Value:      osName + " " + osVersion,
		Provenance: inv.OS.Name.P,
		Source:     inv.OS.Name.Src,
	})

	// Evaluar continuidad
	fit := model.FitGood
	limiting := "ninguno"
	why := "Equipo compatible con dependencias declaradas"

	// Windows 10 1809/22H2: fin de soporte 2025, ESU disponible
	if strings.Contains(osName, "Windows 10") {
		if strings.Contains(osVersion, "1809") || strings.Contains(osVersion, "22H2") {
			fit = model.FitLimited
			limiting = "so"
			why = "Windows 10 1809/22H2: fin de soporte mainstream oct-2025; requiere ESU (pago) para actualizaciones de seguridad"
			risks = append(risks, "Windows 10 EOL: migración a Win 11 o LTSC/ESU requerida para continuidad")
		}
	}

	// Verificar hardware legacy: puertos serie, paralelos, etc.
	for _, dep := range inv.Deps {
		if strings.Contains(strings.ToLower(dep.Requirement), "serie") || strings.Contains(strings.ToLower(dep.Requirement), "rs-232") || strings.Contains(strings.ToLower(dep.Requirement), "rs232") {
			risks = append(risks, "Puerto serie nativo requerido: verificar si placa base lo tiene o necesita adaptador USB (latencia)")
		}
		if strings.Contains(strings.ToLower(dep.Kind), "licencia") || strings.Contains(strings.ToLower(dep.Kind), "dongle") {
			risks = append(risks, "Licencia/dongle atada al hardware: migración de equipo requiere transferencia de licencia")
		}
	}

	if len(risks) > 0 {
		if fit == model.FitGood {
			fit = model.FitLimited
		}
		limiting = "continuidad"
	}

	impactUpgrade := model.PartPC
	impactWhy := "Cambio de plataforma puede romper compatibilidad con drivers/puertos/licencias legacy"

	return model.ProfileResult{
		Profile:       model.ProfLegacyLab,
		Label:         "Laboratorio / Software legado",
		Fit:           fit,
		WorksToday:    works,
		Limiting:      limiting,
		LimitingWhy:   why + "; " + strings.Join(risks, "; "),
		ImpactUpgrade: impactUpgrade,
		ImpactWhy:     impactWhy,
		Estimated:     true,
		Evidence:      evidence,
	}
}

// ---------- HELPERS ----------

func hasSystemSSD(inv *model.Inventory) bool {
	for _, d := range inv.Storage {
		if d.System.V && d.MediaType.V == "SSD" {
			return true
		}
	}
	return false
}

func bestDedicatedGPU(inv *model.Inventory) *model.GPU {
	var best *model.GPU
	maxVRAM := 0.0
	for i := range inv.GPUs {
		if inv.GPUs[i].Kind.V == "dedicada" && inv.GPUs[i].DedicatedVRAMGB.V > maxVRAM {
			maxVRAM = inv.GPUs[i].DedicatedVRAMGB.V
			best = &inv.GPUs[i]
		}
	}
	return best
}

// aiRAMReserveGB: RAM que se deja libre para el sistema al estimar IA local.
const aiRAMReserveGB = 4

// aiFitToFit traduce el resultado técnico de IA a la aptitud del perfil.
// Cabe en VRAM => cumple; descarga parcial o sólo CPU => funciona, lento; no cabe => no cumple.
func aiFitToFit(f model.AIFit) model.Fit {
	switch f {
	case model.AIFitsVRAM:
		return model.FitGood
	case model.AIOffload, model.AIFitsRAMOnly:
		return model.FitLimited
	case model.AINoFit:
		return model.FitInsufficient
	}
	return model.FitUnknown
}

func aiWorksToday(f model.AIFit) []string {
	switch f {
	case model.AIFitsVRAM:
		return []string{"El modelo cabe completo en la VRAM dedicada (estimado)"}
	case model.AIOffload:
		return []string{"Funciona repartiendo el modelo entre VRAM y RAM: más lento que en VRAM (estimado)"}
	case model.AIFitsRAMOnly:
		return []string{"Funciona sólo con CPU y RAM: lento, apto para uso ocasional (estimado)"}
	}
	return []string{}
}

func aiLimiting(f model.AIFit) string {
	if f == model.AIFitsVRAM {
		return "ninguno"
	}
	if f == model.AINoFit {
		return "ram"
	}
	return "vram"
}
