package rules

import (
	"fmt"
	"strings"

	"quelefalta/internal/model"
)

// evaluateAI evalúa las tareas de IA local de los perfiles ia-* pedidos.
func evaluateAI(inv *model.Inventory, req model.Request) []model.AIResult {
	var results []model.AIResult

	for _, pid := range req.Profiles {
		switch pid {
		case model.ProfAIChat:
			results = append(results, evalAIChatDetailed(inv, req))
		case model.ProfAITranscr:
			results = append(results, evalAITranscriptionDetailed(inv))
		case model.ProfAIImage:
			results = append(results, evalAIImageDetailed(inv))
		}
	}
	return results
}

func evalAIChatDetailed(inv *model.Inventory, req model.Request) model.AIResult {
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

	neededGB := estimateAIChatMemory(spec.ParamsB, spec.Quant, spec.ContextK)

	gpu := bestDedicatedGPU(inv)
	vram := 0.0
	gpuVendor := "ninguno"
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
		gpuVendor = gpu.Vendor.V
	}

	ramGB := inv.Memory.TotalGB.V
	totalVRAMPlusRAM := vram + ramGB

	backend := "CPU"
	if gpuVendor == "NVIDIA" {
		backend = "CUDA"
	} else if gpuVendor == "AMD" {
		backend = "ROCm/Vulkan"
	} else if gpuVendor == "Intel" {
		backend = "Vulkan/SYCL"
	}

	var fit model.AIFit
	notes := []string{}

	if defaultUsed {
		notes = append(notes, "Usando default documentado: Llama 3.1 8B Q4_K_M contexto 8k (no se proveyó AIChatSpec en request)")
	}

	if vram >= neededGB {
		fit = model.AIFitsVRAM
		notes = append(notes, fmt.Sprintf("Modelo cabe entero en VRAM dedicada (%.1f GB ≥ %.2f GB)", vram, neededGB))
	} else if totalVRAMPlusRAM >= neededGB && vram > 0 {
		fit = model.AIOffload
		notes = append(notes, fmt.Sprintf("Offload parcial: VRAM %.1f GB + RAM %.0f GB = %.1f GB ≥ %.2f GB", vram, ramGB, totalVRAMPlusRAM, neededGB))
	} else if ramGB >= neededGB {
		fit = model.AIFitsRAMOnly
		notes = append(notes, fmt.Sprintf("Solo CPU+RAM: modelo cabe en RAM sistema (%.0f GB ≥ %.2f GB)", ramGB, neededGB))
	} else {
		fit = model.AINoFit
		notes = append(notes, fmt.Sprintf("No cabe: requiere %.2f GB; disponible VRAM %.1f + RAM %.0f = %.1f GB", neededGB, vram, ramGB, totalVRAMPlusRAM))
	}

	notes = append(notes, fmt.Sprintf("Fórmula memoria: pesos (params_B × bits/8) + KV cache (2 × capas × head_dim × context_tokens × 2 bytes FP16) + 10%% overhead"))
	notes = append(notes, fmt.Sprintf("Cuantización %s ≈ %.1f bits/parámetro", spec.Quant, quantBits(spec.Quant)))
	notes = append(notes, fmt.Sprintf("Backend detectado: %s", backend))
	notes = append(notes, "Measured=false: estimación sin benchmark; no se inventan tokens/s")

	return model.AIResult{
		Task:       "ia-chat",
		Model:      spec.ModelName,
		NeededGB:   neededGB,
		Fit:        fit,
		Backend:    backend,
		Measured:   false,
		TokensPerS: 0,
		Notes:      notes,
	}
}

func evalAITranscriptionDetailed(inv *model.Inventory) model.AIResult {
	ramGB := inv.Memory.TotalGB.V
	gpu := bestDedicatedGPU(inv)
	vram := 0.0
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
	}

	// Whisper model sizes (params) and VRAM/RAM needs approx:
	// tiny: 39M  -> ~0.5 GB (int8) / 1 GB (fp16)
	// base: 74M  -> ~1 GB / 1.5 GB
	// small: 244M -> ~2.5 GB / 3.5 GB
	// medium: 769M -> ~5.5 GB / 8 GB
	// large: 1550M -> ~10.5 GB / 15 GB
	// large-v2/v3 similar

	backend := "CPU"
	if gpu != nil {
		if gpu.Vendor.V == "NVIDIA" {
			backend = "CUDA"
		} else if gpu.Vendor.V == "AMD" {
			backend = "ROCm/Vulkan"
		} else {
			backend = "Vulkan/SYCL"
		}
	}

	fit := model.AIFitsVRAM
	notes := []string{}

	if vram >= 10 {
		fit = model.AIFitsVRAM
		notes = append(notes, "VRAM ≥10 GB: Whisper large/large-v2/v3 en VRAM (rápido)")
	} else if vram >= 6 {
		fit = model.AIFitsVRAM
		notes = append(notes, "VRAM 6-10 GB: Whisper medium en VRAM, large con offload")
	} else if vram >= 3 {
		fit = model.AIFitsVRAM
		notes = append(notes, "VRAM 3-6 GB: Whisper small/medium en VRAM")
	} else if vram > 0 {
		fit = model.AIOffload
		notes = append(notes, "VRAM <3 GB: Whisper tiny/base en VRAM, small+ con offload a RAM")
	} else if ramGB >= 8 {
		fit = model.AIFitsRAMOnly
		notes = append(notes, "Sin GPU dedicada: Whisper tiny/base/small en CPU RAM (rápido), medium+ lento")
	} else if ramGB >= 4 {
		fit = model.AIFitsRAMOnly
		notes = append(notes, "RAM 4-8 GB: solo Whisper tiny/base viables en CPU")
	} else {
		fit = model.AINoFit
		notes = append(notes, "RAM <4 GB: Whisper tiny apenas viable, muy lento")
	}

	notes = append(notes, "Measured=false: estimación por tamaños de modelo Whisper; no se inventan RTF (real-time factor)")
	notes = append(notes, fmt.Sprintf("Backend: %s", backend))

	return model.AIResult{
		Task:       "ia-transcripcion",
		Model:      "Whisper (tiny/base/small/medium/large)",
		NeededGB:   0, // Variable según modelo
		Fit:        fit,
		Backend:    backend,
		Measured:   false,
		TokensPerS: 0,
		Notes:      notes,
	}
}

func evalAIImageDetailed(inv *model.Inventory) model.AIResult {
	gpu := bestDedicatedGPU(inv)
	vram := 0.0
	gpuName := "ninguna"
	gpuVendor := "ninguno"
	if gpu != nil {
		vram = gpu.DedicatedVRAMGB.V
		gpuName = gpu.Name.V
		gpuVendor = gpu.Vendor.V
	}

	backend := "CPU"
	if gpuVendor == "NVIDIA" {
		backend = "CUDA"
	} else if gpuVendor == "AMD" {
		backend = "ROCm/Vulkan (DirectML en Windows)"
	} else if gpuVendor == "Intel" {
		backend = "Vulkan/SYCL (OpenVINO)"
	}

	fit := model.AINoFit
	notes := []string{}

	// SD 1.5: ~4 GB VRAM mínimo (fp16), 6+ GB cómodo; xformers/attention slicing reduce ~1-2 GB
	// SDXL: ~8 GB VRAM mínimo (fp16), 12+ GB cómodo; offload a RAM muy lento
	// SD 2.1: similar a SD 1.5
	// Flux: ~12 GB mínimo, 24+ GB recomendado

	if vram >= 24 {
		fit = model.AIFitsVRAM
		notes = append(notes, "VRAM ≥24 GB: SD 1.5, SDXL, Flux, todos fluidos en VRAM")
	} else if vram >= 12 {
		fit = model.AIFitsVRAM
		notes = append(notes, "VRAM 12-24 GB: SDXL fluido, Flux con offload ligero, SD 1.5 muy rápido")
	} else if vram >= 8 {
		fit = model.AIFitsVRAM
		notes = append(notes, "VRAM 8-12 GB: SDXL viable (fp16), SD 1.5 muy fluido, Flux no")
	} else if vram >= 6 {
		fit = model.AIFitsVRAM
		notes = append(notes, "VRAM 6-8 GB: SD 1.5 fluido, SDXL con offload/quantización (lento)")
	} else if vram >= 4 {
		fit = model.AIOffload
		notes = append(notes, "VRAM 4-6 GB: SD 1.5 con optimizaciones (xformers, attention slicing), SDXL solo CPU offload")
	} else if vram > 0 {
		fit = model.AIOffload
		notes = append(notes, fmt.Sprintf("VRAM %.1f GB (%s): solo SD 1.5 con offload agresivo a RAM, muy lento (>30s/imagen)", vram, gpuName))
	} else {
		fit = model.AINoFit
		notes = append(notes, "Sin GPU dedicada: generación en CPU extremadamente lenta (>5-10 min/imagen SD 1.5)")
	}

	notes = append(notes, "Measured=false: estimación por VRAM mínima documentada (SD 1.5 ≥4GB, SDXL ≥8GB, Flux ≥12GB); no se inventan it/s")
	notes = append(notes, fmt.Sprintf("Backend: %s", backend))
	notes = append(notes, "VRAM dedicada NUNCA incluye memoria compartida (SharedMemoryGB)")

	return model.AIResult{
		Task:       "ia-imagenes",
		Model:      "Stable Diffusion 1.5 / SDXL / Flux",
		NeededGB:   0, // Variable
		Fit:        fit,
		Backend:    backend,
		Measured:   false,
		TokensPerS: 0,
		Notes:      notes,
	}
}

// estimateAIChatMemory duplicada de profiles.go para evitar import cycle; mantener sincronizada
func estimateAIChatMemory(paramsB float64, quant string, contextK int) float64 {
	bits := quantBits(quant)
	weightsGB := paramsB * bits / 8.0

	var nLayers int
	headDim := 128
	if paramsB <= 8 {
		nLayers = 32
	} else if paramsB <= 14 {
		nLayers = 40
	} else if paramsB <= 34 {
		nLayers = 48
	} else {
		nLayers = 64
	}

	contextTokens := contextK * 1024
	kvCacheGB := float64(2*nLayers*headDim*contextTokens*2) / 1e9

	total := weightsGB + kvCacheGB
	total *= 1.1
	return total
}

func quantBits(quant string) float64 {
	switch strings.ToUpper(quant) {
	case "Q4_K_M":
		return 4.8
	case "Q5_K_M":
		return 5.7
	case "Q8_0":
		return 8.5
	case "FP16", "F16":
		return 16
	case "Q4_0":
		return 4.0
	case "Q3_K_M":
		return 3.8
	case "Q2_K":
		return 2.8
	default:
		return 4.8
	}
}
