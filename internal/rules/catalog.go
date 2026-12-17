package rules

import "quelefalta/internal/model"

// ruleCatalog devuelve los metadatos de todas las reglas.
func ruleCatalog() []model.Rule {
	return []model.Rule{
		// RAM
		{ID: "ram.form_factor", Applies: model.PartRAM, Description: "Verifica compatibilidad de factor de forma (DIMM vs SO-DIMM vs soldada)", Source: "JEDEC standards; manuales de placa/fabricante (consultado 2026-12)"},
		{ID: "ram.generation", Applies: model.PartRAM, Description: "Verifica generación DDR (DDR3/DDR4/DDR5/LPDDR4X/LPDDR5)", Source: "JEDEC; especificación de placa base (consultado 2026-12)"},
		{ID: "ram.slots", Applies: model.PartRAM, Description: "Verifica ranuras libres (desktop) o pregunta modelo (notebook/AIO)", Source: "SMBIOS Memory Array; manual de servicio notebook (consultado 2026-12)"},
		{ID: "ram.soldered", Applies: model.PartRAM, Description: "Detecta RAM soldada (LPDDR, Row of chips) e informa si hay ranuras libres mixtas", Source: "SMBIOS Memory Device (FormFactor=Row of chips, Type=LPDDR); inferencia (consultado 2026-12)"},
		{ID: "ram.max_capacity", Applies: model.PartRAM, Description: "Compara capacidad proyectada vs máximo confirmado (manual) o inferido (SMBIOS)", Source: "Manual de placa base (BoardMaxRAMGB, confirmado usuario) > SMBIOS MaxCapacity (inferido) (consultado 2026-12)"},

		// SSD
		{ID: "ssd.form_factor", Applies: model.PartSSD, Description: "Verifica factor de forma (M.2 2230/2242/2260/2280/22110, 2.5\") y largo físico", Source: "Especificación M.2 (PCI-SIG); manual de placa/base (consultado 2026-12)"},
		{ID: "ssd.interface", Applies: model.PartSSD, Description: "Verifica interfaz/protocolo (NVMe vs SATA) contra ranuras M.2 del manual", Source: "Manual de placa/base (M2Slots.Protocols); NVMe spec (consultado 2026-12)"},
		{ID: "ssd.physical_space", Applies: model.PartSSD, Description: "Verifica espacio físico: bahía 2.5\" + puerto SATA, o ranura M.2 libre", Source: "Manual de gabinete/placa; SMBIOS (consultado 2026-12)"},

		// GPU
		{ID: "gpu.physical_space", Applies: model.PartGPU, Description: "Verifica largo de GPU vs gabinete, grosor vs ranuras, perfil bajo", Source: "Especificaciones de gabinete (CaseGPUMaxLengthMM, CaseGPUMaxSlots); manual GPU (consultado 2026-12)"},
		{ID: "gpu.thickness", Applies: model.PartGPU, Description: "Verifica grosor de GPU (ranuras) contra máximo del gabinete", Source: "Especificaciones de gabinete (consultado 2026-12)"},
		{ID: "gpu.low_profile", Applies: model.PartGPU, Description: "Verifica compatibilidad perfil bajo", Source: "Especificaciones de gabinete/GPU (consultado 2026-12)"},
		{ID: "gpu.psu_watts", Applies: model.PartGPU, Description: "Verifica vatios de fuente vs mínimo recomendado por GPU", Source: "Especificaciones GPU (MinPSUW); manual fuente (consultado 2026-12)"},
		{ID: "gpu.power_conn", Applies: model.PartGPU, Description: "Verifica conectores de energía (6pin, 8pin, 12VHPWR) y advierte OEM SFF", Source: "Especificaciones GPU (PowerConn); manual fuente; experiencia OEM SFF (consultado 2026-12)"},
		{ID: "gpu.pcie_slot", Applies: model.PartGPU, Description: "Verifica ranura PCIe x16 disponible (asumido en desktop)", Source: "Arquitectura PC estándar (consultado 2026-12)"},

		// CPU
		{ID: "cpu.socket", Applies: model.PartCPU, Description: "Verifica socket CPU candidato vs actual", Source: "Especificaciones CPU/placa (consultado 2026-12)"},
		{ID: "cpu.supported", Applies: model.PartCPU, Description: "Verifica CPU en lista de soportados del fabricante (Manual.SupportedCPUs)", Source: "Lista oficial de CPU soportadas del fabricante de la placa (consultado 2026-12)"},
		{ID: "cpu.bios", Applies: model.PartCPU, Description: "Verifica BIOS actual vs mínima requerida (Manual.CPUMinBIOS); condicional si requiere actualización", Source: "Lista de BIOS mínima por CPU del fabricante (consultado 2026-12)"},
		{ID: "cpu.tdp_cooling", Applies: model.PartCPU, Description: "Verifica TDP CPU vs capacidad disipador (Manual.CoolerTDPW/CoolerMaxHeightMM)", Source: "Especificaciones CPU (TDP); manual disipador/placa (consultado 2026-12)"},

		// Perfiles
		{ID: "profile.ofimatica", Applies: model.PartRAM, Description: "Ofimática: ≥16 GB + SSD = cumple; ≥8 GB + SSD = cumple-con-limites", Source: "Experiencia práctica; requisitos Office/Google Workspace (consultado 2026-12)"},
		{ID: "profile.programacion", Applies: model.PartRAM, Description: "Programación: ≥32 GB + SSD + 8 hilos = cumple; ≥16 GB + SSD + 6 hilos = cumple-con-limites", Source: "Experiencia práctica; requisitos VS Code, IntelliJ, Docker, compilación (consultado 2026-12)"},
		{ID: "profile.multitarea", Applies: model.PartRAM, Description: "Multitarea: ≥32 GB + 12 hilos + SSD = cumple; ≥16 GB + 8 hilos = cumple-con-limites", Source: "Experiencia práctica (consultado 2026-12)"},
		{ID: "profile.gaming-1080p", Applies: model.PartGPU, Description: "Gaming 1080p: ≥6 GB VRAM + 8 hilos + 16 GB = cumple; ≥4 GB + 6 hilos = cumple-con-limites", Source: "Requisitos juegos modernos 2023-2024; benchmarks públicos (consultado 2026-12)"},
		{ID: "profile.gaming-1440p", Applies: model.PartGPU, Description: "Gaming 1440p: ≥10 GB VRAM + 12 hilos + 16 GB = cumple; ≥8 GB + 8 hilos = cumple-con-limites", Source: "Requisitos juegos modernos; VRAM 1440p ultra (consultado 2026-12)"},
		{ID: "profile.gaming-4k", Applies: model.PartGPU, Description: "Gaming 4K: ≥16 GB VRAM + 16 hilos + 32 GB = cumple; ≥12 GB + 12 hilos = cumple-con-limites (upscaling)", Source: "Requisitos 4K nativo; DLSS/FSR (consultado 2026-12)"},
		{ID: "profile.edicion", Applies: model.PartGPU, Description: "Edición: ≥32 GB + ≥8 GB VRAM + 12 hilos + SSD = cumple; ≥16 GB + ≥6 GB VRAM = cumple-con-limites", Source: "Requisitos DaVinci, Premiere, After Effects (consultado 2026-12)"},
		{ID: "profile.ia-chat", Applies: model.PartGPU, Description: "IA Chat: cabe-en-VRAM si VRAM ≥ pesos+KV; offload si VRAM+RAM ≥ pesos+KV; solo-RAM si RAM ≥ pesos+KV", Source: "Fórmula documentada: pesos (params×bits/8) + KV cache + overhead; llama.cpp docs (consultado 2026-12)"},
		{ID: "profile.ia-transcripcion", Applies: model.PartGPU, Description: "Transcripción Whisper: tiny/base/small en CPU RAM; medium/large requieren GPU ≥6 GB VRAM", Source: "Tamaños modelos Whisper OpenAI; benchmarks comunitarios (consultado 2026-12)"},
		{ID: "profile.ia-imagenes", Applies: model.PartGPU, Description: "Imágenes SD: SD 1.5 ≥4 GB VRAM; SDXL ≥8 GB; Flux ≥12 GB; CPU offload muy lento", Source: "Requisitos VRAM Stable Diffusion / Automatic1111 / ComfyUI docs (consultado 2026-12)"},
		{ID: "profile.laboratorio", Applies: model.PartPC, Description: "Laboratorio: evalúa deps (Windows version, puertos, drivers, licencias); marca riesgo continuidad", Source: "Experiencia migración legacy; requisitos drivers instrumentos (consultado 2026-12)"},

		// Tier / Rubrica
		{ID: "tier.classify", Applies: model.PartPC, Description: "Clasificación 10 niveles por eslabón más débil (CPU, RAM, almacenamiento, GPU+VRAM)", Source: "Rúbrica versionada 2026.12-1; catálogo CPU documentado; calibración con fixtures (consultado 2026-12)"},

		// Calidad
		{ID: "quality.assess", Applies: model.PartPC, Description: "Equilibrio CPU-GPU-RAM-almacenamiento, margen expansión, adecuación uso, NotRated sin mediciones", Source: "Experiencia armado PC; mejores prácticas (consultado 2026-12)"},

		// SO
		{ID: "os.windows11", Applies: model.PartPC, Description: "Windows 11 24H2/25H2: TPM 2.0, UEFI+SB, CPU lista oficial (Intel 8th+/AMD Zen2+), 4GB RAM, 64GB", Source: "Microsoft: Windows 11 requirements (consultado 2026-12)"},
		{ID: "os.windows10", Applies: model.PartPC, Description: "Windows 10 22H2: fin soporte 14-oct-2025, ESU pago", Source: "Microsoft: Windows 10 lifecycle (consultado 2026-12)"},
		{ID: "os.ubuntu2404", Applies: model.PartPC, Description: "Ubuntu 24.04 LTS: x64/ARM64, 4GB RAM, 25GB disco; Live USB verify GPU/WiFi/audio/suspend", Source: "Ubuntu 24.04 docs (consultado 2026-12)"},
		{ID: "os.mint22", Applies: model.PartPC, Description: "Linux Mint 22: basado Ubuntu 24.04, mismos requisitos", Source: "Linux Mint 22 release notes (consultado 2026-12)"},
		{ID: "os.fedora41", Applies: model.PartPC, Description: "Fedora 41: x86_64/ARM64, 2GB RAM (4GB rec), 20GB; rpmfusion para NVIDIA", Source: "Fedora 41 docs (consultado 2026-12)"},

		// IA
		{ID: "ai.chat", Applies: model.PartGPU, Description: "IA Chat: memoria = pesos + KV cache + overhead; fit VRAM/offload/RAM/no-cabe; backend por vendor", Source: "llama.cpp memoria; cuantización bits (Q4_K_M=4.8, Q5_K_M=5.7, Q8_0=8.5, FP16=16); consultado 2026-12"},
		{ID: "ai.transcription", Applies: model.PartGPU, Description: "Transcripción Whisper por tamaños; VRAM thresholds", Source: "Whisper model cards OpenAI; benchmarks (consultado 2026-12)"},
		{ID: "ai.image", Applies: model.PartGPU, Description: "Generación imágenes: SD 1.5 ≥4GB VRAM, SDXL ≥8GB, Flux ≥12GB; CPU offload no viable", Source: "Stable Diffusion / ComfyUI / Automatic1111 docs (consultado 2026-12)"},
	}
}
