# Reglas explicables — «Qué le falta a mi PC»

Versión del catálogo: `2026.12-1` (ver `RubricVersion` en código)
Fecha de generación: 2026-12-17

---

## Principios no negociables

1. **Nunca inventar datos**: watts, ranuras libres, RAM máxima, espacio físico, VRAM. Si un dato no es `Known()`, el check es `info-insuficiente` con una `Question` concreta.
2. **Dato `inferido` no confirma compatibilidad**: a lo sumo `condicional`.
3. **Notebook / All-in-one**: sin `Manual.ModelEvidence` confirmada, ningún reemplazo interno (RAM, SSD, CPU) puede salir `compatible`: a lo sumo `condicional` o `info-insuficiente`, con la pregunta del modelo/SKU exacto.
4. **VRAM dedicada nunca incluye `SharedMemoryGB`**.
5. **Un conector M.2 por sí solo NO confirma NVMe**: si `Manual.M2Slots` no informa protocolos ⇒ `info-insuficiente` con pregunta.
6. **Estado global de compatibilidad**: el peor entre checks (`incompatible` > `info-insuficiente` > `condicional` > `compatible`).
7. **Requires para dependencias**: GPU que supera la fuente → `psu`; CPU de otro socket → `placa` (+ `ram` si cambia DDR) = cambio de plataforma.

---

## Reglas de compatibilidad (evaluateCandidate)

### RAM

| RuleID | Qué verifica | Compatible si | Condicional si | Incompatible si | Info-insuficiente si |
|--------|--------------|---------------|----------------|-----------------|----------------------|
| `ram.form_factor` | Factor de forma (DIMM / SO-DIMM / soldada) | Coincide con actual | Notebook/AIO sin ModelEvidence pero mismo FF | Diferente (DIMM vs SO-DIMM) | FF actual desconocido |
| `ram.generation` | Generación DDR (DDR3/DDR4/DDR5/LPDDR4X/LPDDR5) | Coincide | — | Diferente | Generación actual desconocida |
| `ram.slots` | Ranuras libres (desktop: SlotsTotal-SlotsUsed; notebook: solo con ModelEvidence) | Módulos del kit ≤ ranuras libres | Kit tiene más módulos que ranuras libres → asume reemplazo | 0 ranuras libres y kit > 0 | Slots desconocidos (desktop sin manual; notebook sin ModelEvidence) |
| `ram.soldered` | RAM soldada (LPDDR o FormFactor=Row of chips) | No soldada | Parcialmente soldada + ranuras libres → solo ranuras libres | Totalmente soldada (LPDDR o todos módulos soldados) | — |
| `ram.max_capacity` | Capacidad proyectada vs máximo | ≤ BoardMaxRAMGB (manual confirmado) | ≤ MaxCapacityGB (SMBIOS, inferido) | > BoardMaxRAMGB confirmado | Sin BoardMaxRAMGB ni MaxCapacityGB |

### SSD

| RuleID | Qué verifica | Compatible si | Condicional si | Incompatible si | Info-insuficiente si |
|--------|--------------|---------------|----------------|-----------------|----------------------|
| `ssd.form_factor` | Formato y largo (M.2 2280, 2.5", etc.) | Largo ≤ max del manual; 2.5" tiene bahía | 2.5" con puerto SATA libre pero bahía por confirmar | Largo > max manual; 2.5" sin puerto SATA | Largo max desconocido; notebook sin ModelEvidence |
| `ssd.interface` | Protocolo (NVMe vs SATA) vs ranura M.2 | Protocolo en `Manual.M2Slots.Protocols` | Ranura M.2 sin protocolos conocidos + candidato SATA | NVMe en ranura solo SATA; SATA en ranura solo NVMe (llave M) | Ranura M.2 detectada pero `Protocols` vacío |
| `ssd.physical_space` | Espacio físico real | M.2 (no requiere bahía); 2.5" con SATA libre | 2.5" con SATA libre pero bahía por confirmar | — | — |

### GPU

| RuleID | Qué verifica | Compatible si | Condicional si | Incompatible si | Info-insuficiente si |
|--------|--------------|---------------|----------------|-----------------|----------------------|
| `gpu.physical_space` | Largo GPU vs `CaseGPUMaxLengthMM` | Largo ≤ max manual | — | Largo > max manual | Max largo gabinete desconocido |
| `gpu.thickness` | Grosor (ranuras) vs `CaseGPUMaxSlots` | Ranuras ≤ max manual | — | Ranuras > max | Max ranuras desconocido |
| `gpu.low_profile` | Perfil bajo | Gabinete low-profile + GPU low-profile | — | Gabinete low-profile + GPU full-size | — |
| `gpu.psu_watts` | Watts fuente vs `MinPSUW` GPU | PSUWatts ≥ MinPSUW | — | PSUWatts < MinPSUW | PSUWatts desconocido (pregunta: modelo fuente + conector 8 pines) |
| `gpu.power_conn` | Conectores (6pin/8pin/12VHPWR) | Conectores disponibles | — | Fuente OEM propietaria + 12VHPWR/8pin requerido | Conectores desconocidos (pregunta: modelo fuente + 8 pines) |
| `gpu.pcie_slot` | Ranura PCIe x16 | Desktop: asumido sí | — | Notebook/AIO: nunca | — |

### CPU

| RuleID | Qué verifica | Compatible si | Condicional si | Incompatible si | Info-insuficiente si |
|--------|--------------|---------------|----------------|-----------------|----------------------|
| `cpu.socket` | Socket candidato vs actual | Igual | — | Diferente | Socket actual desconocido |
| `cpu.supported` | Candidato en `Manual.SupportedCPUs` | En lista | — | No en lista | Lista no disponible (pregunta: modelo placa exacto) |
| `cpu.bios` | BIOS actual vs `Manual.CPUMinBIOS[modelo]` | Actual ≥ mínima | Actual < mínima → "actualizar BIOS a X antes de instalar, con CPU actual" | — | BIOS actual desconocida o lista minima no disponible |
| `cpu.tdp_cooling` | TDP CPU vs `Manual.CoolerTDPW` / `CoolerMaxHeightMM` | TDP ≤ CoolerTDPW | Solo CoolerMaxHeightMM conocido → pregunta TDP disipador | TDP > CoolerTDPW | Refrigeración desconocida |

---

## Perfiles de uso (evaluateProfiles)

Para cada perfil: **Fit** ∈ {`cumple`, `cumple-con-limites`, `no-cumple`, `sin-datos`}, **WorksToday** (qué funciona hoy), **Limiting** (recurso limitante), **LimitingWhy**, **ImpactUpgrade** (qué pieza mejora más), **ImpactWhy**, **Estimated=true** (salvo benchmark).

### Umbrales documentados

| Perfil | Cumple | Cumple-con-limites | No-cumple | Limitante principal |
|--------|--------|-------------------|-----------|---------------------|
| **ofimatica** | RAM ≥16 GB + SSD sistema | RAM 8-15 GB + SSD | RAM <8 GB o sin SSD | `ram` / `almacenamiento` |
| **programacion** | RAM ≥32 GB + SSD + ≥8 hilos | RAM 16-31 GB + SSD + ≥6 hilos | RAM <16 GB o sin SSD o <6 hilos | `ram` / `cpu` / `almacenamiento` |
| **multitarea** | RAM ≥32 GB + ≥12 hilos + SSD | RAM 16-31 GB + ≥8 hilos + SSD | RAM <16 GB o sin SSD | `ram` / `cpu` / `almacenamiento` |
| **gaming-1080p** | VRAM ≥6 GB + ≥8 hilos + RAM ≥16 GB + SSD | VRAM 4-5 GB + ≥6 hilos + RAM ≥16 GB | VRAM <4 GB o sin GPU dedicada | `gpu` / `vram` / `cpu` |
| **gaming-1440p** | VRAM ≥10 GB + ≥12 hilos + RAM ≥16 GB + SSD | VRAM 8-9 GB + ≥8 hilos + RAM ≥16 GB | VRAM <8 GB | `gpu` / `vram` |
| **gaming-4k** | VRAM ≥16 GB + ≥16 hilos + RAM ≥32 GB + SSD | VRAM 12-15 GB + ≥12 hilos + RAM ≥16 GB (upscaling) | VRAM <12 GB | `gpu` / `vram` |
| **edicion** | RAM ≥32 GB + VRAM ≥8 GB + ≥12 hilos + SSD | RAM 16-31 GB + VRAM 6-7 GB + ≥8 hilos + SSD | RAM <16 GB o VRAM <6 GB | `ram` / `vram` / `cpu` |
| **ia-chat** | VRAM ≥ pesos+KV (cabe-en-vram) | VRAM+RAM ≥ pesos+KV (offload) | RAM ≥ pesos+KV (solo-cpu) | VRAM+RAM < pesos+KV | `vram` / `ram` |
| **ia-transcripcion** | VRAM ≥10 GB (large en VRAM) | VRAM 6-9 GB (medium en VRAM) | VRAM 3-5 GB (small/base en VRAM) | VRAM <3 GB + RAM <4 GB | `vram` / `ram` |
| **ia-imagenes** | VRAM ≥12 GB (SDXL/Flux fluido) | VRAM 8-11 GB (SDXL viable) | VRAM 6-7 GB (SD 1.5 fluido) | VRAM <6 GB | `vram` |
| **laboratorio** | Sin deps críticas / Windows con soporte | Deps en Windows 10 22H2 (ESU) | Deps en Win 10 <22H2 o puertos/licencias no migrables | `so` / `continuidad` / `puerto` / `licencia` |

**Nota**: Una NPU o GPU presente **NO aprueba IA local por sí sola**. La decisión se basa en VRAM dedicada y RAM del sistema vs necesidades del modelo.

---

## Escala de 10 niveles (classifyTier, rubric)

**Regla del eslabón más débil / cuello de botella**: el nivel final = `min(cpuClass, ramClass, storageClass, gpuClass)`. NO por antigüedad, precio, marca ni suma de especificaciones.

**Datos esenciales faltantes** (CPU, RAM total, almacenamiento) ⇒ **Unclassified, Level 0, Missing**.

### Niveles (apodos exactos)

| Nivel | Apodo | Descripción técnica | Criterios clave | Carga de ejemplo | Referencia de calibración |
|-------|-------|---------------------|-----------------|------------------|---------------------------|
| 1 | **Tablón** | Muy básico: 1-2 núcleos, ≤4 GB RAM, HDD, iGPU antigua | CPU clase 1, RAM ≤4 GB, HDD, GPU clase 1 | Navegación 1-2 pestañas, editor texto, video 720p | Netbook 2010 (Atom N450, 2GB, HDD) |
| 2 | **Balsa** | Básico funcional: 2-4 núcleos, 4-8 GB, HDD/SATA SSD, iGPU/entry antigua | CPU 2, RAM 4-8 GB, HDD/SATA SSD, GPU 1-2 | Ofimática básica, web 5-10 pestañas, video 1080p, juegos 2D | Office PC 2014 (i5-4400, 8GB, SATA SSD) |
| 3 | **Bote a remo** | Entrada mainstream: 4 núcleos, 8-12 GB, SATA SSD, iGPU decente/entry 3-4 GB | CPU 3-4, RAM 8-12 GB, SATA SSD, GPU 2-3 | Ofimática fluida, prog. web, gaming 1080p bajo (eSports), IA chat CPU | Laptop 2020 (Ryzen 5 4500U, 8GB, NVMe) |
| 4 | **Lancha** | Mainstream sólido: 4-6 núcleos, 16 GB, NVMe, GPU 4-6 GB | CPU 4-5, RAM 16 GB, NVMe, GPU 4 | Prog. full-stack, Docker ligero, gaming 1080p medio/alto, IA chat 7-8B CPU | Desktop 2021 (Ryzen 5 5600, 16GB, NVMe, RTX 3060 12GB) |
| 5 | **Velero** | Mainstream alto: 6-8 núcleos, 16-24 GB, NVMe gen4, GPU 8 GB | CPU 5-6, RAM 16-24 GB, NVMe gen4, GPU 5 | Gaming 1440p alto, edición 1440p, compilación grande, IA chat 7-13B VRAM | Desktop 2022 (i7-12700K, 32GB, NVMe, RTX 3070) |
| 6 | **Yate** | High-end: 8-12 núcleos, 32 GB, NVMe gen4, GPU 10-12 GB | CPU 6-7, RAM 32 GB, NVMe gen4, GPU 6 | Gaming 4K upscaling, edición 4K, IA 13-30B VRAM, SDXL fluido | Desktop 2023 (i7-13700K, 32GB, NVMe, RTX 4070) |
| 7 | **Crucero** | Entusiasta/Workstation: 12-16 núcleos, 48-64 GB, NVMe gen5, GPU 12-16 GB | CPU 7-8, RAM 48-64 GB, NVMe gen5, GPU 7-8 | Gaming 4K nativo, render 4K/8K, IA 30-70B VRAM, multi-VM | Workstation 2024 (i9-14900K, 64GB, NVMe, RTX 4080) |
| 8 | **Portaaviones** | Workstation/Server extremo: 16-24+ núcleos, 64-128 GB, NVMe RAID, GPU 20-24 GB | CPU 8-9, RAM 64-128 GB, NVMe RAID, GPU 8-9 | IA 70B+ VRAM, fine-tune, simulación, render farm | Dual RTX 3090 24GB + Threadripper, 128GB |
| 9 | **Transbordador espacial** | HPC/IA dedicado: 32-64+ núcleos, 128-256+ GB, storage tiered, multi-GPU 48+ GB | CPU 9-10, RAM 128-256+ GB, storage tiered, GPU 9-10 | Entrenamiento LLM 7-70B, inferencia masiva, CFD/FEA | 4x RTX 4090 + TR Pro 7995WX, 256GB |
| 10 | **PC NASA** | Supercomputadora/clúster: 100+ núcleos, TBs RAM, storage exascale, miles GPUs | CPU 10, RAM 1-10+ TB, storage exascale, GPU 10 | Entrenamiento GPT-4 class, simulación exascale, IA fundacional | Frontier/El Capitan, DGX SuperPOD |

### Catálogo CPU (clase 1-10)

Pequeño y documentado: basado en núcleos de rendimiento (P-cores), hilos, generación aproximada vía nombre.
- Gen 4: Intel 13/14th, Core Ultra; AMD Ryzen 7000/8000/9000, Ryzen AI
- Gen 3: Intel 12th; AMD Ryzen 5000/6000
- Gen 2: Intel 8-10th; AMD Ryzen 3000/4000
- Gen 1: Intel 6-7th; AMD Ryzen 1000/2000

Clase = f(P-cores, hilos, gen). Ver `cpuPerformanceClass()` en `tier.go`.

### Calibración con fixtures (docs/rubrica.md)

Ver `docs/rubrica.md` para tabla de niveles esperados por fixture y prueba automatizada.

---

## Calidad de configuración (assessQuality)

**Score** ∈ {`excelente`, `bueno`, `desequilibrado`, `sin-datos`}

Evalúa:
- **Equilibrio**: CPU vs GPU, RAM vs CPU, almacenamiento vs CPU. Un PC modesto bien armado puede ser «excelente» para ofimática.
- **Margen de expansión**: ranuras RAM libres, capacidad máxima (manual > SMBIOS), ranuras M.2/SATA libres, espacio GPU, vatios fuente.
- **Adecuación al uso**: según perfiles solicitados y prioridad.
- **NotRated** (sin mediciones): temperaturas, estabilidad, calidad de fuente (ondulación/eficiencia), ruido, overclock.

---

## Sistema Operativo (evaluateOS)

Niveles separados: `cumple-requisitos-oficiales` / `drivers-verificados` / `probado-en-este-equipo` / `no-cumple` / `sin-datos`.

### Windows 11 24H2/25H2
- Requisitos oficiales (fuente Microsoft, consultado 2026-12): TPM 2.0, UEFI+Secure Boot, CPU lista oficial (Intel 8th gen+ / AMD Zen 2+), 4 GB RAM, 64 GB disco.
- Niveles: si cumple todo → `cumple-requisitos-oficiales`; drivers/verificación en Live USB → `drivers-verificados`/`probado-en-este-equipo`.

### Windows 10 22H2
- Fin soporte mainstream: **14-oct-2025**. ESU (Extended Security Updates) pago por suscripción anual.
- Nivel: `cumple-requisitos-oficiales` (si es 22H2) pero con advertencia EOL.

### Linux (Ubuntu 24.04 LTS, Linux Mint 22, Fedora 41)
- Requisitos base: x64/ARM64, 2-4 GB RAM, 20-25 GB disco.
- **Verificar en Live USB**: GPU (NVIDIA propietario), Wi-Fi (firmware), audio (PipeWire), suspensión/hibernación, Secure Boot (shim firmado).
- **Nunca recomendar** cambiar BIOS, particionar ni instalar desde el programa.

---

## IA Local (evaluateAI)

### ia-chat (LLM)
- **Memoria estimada** = pesos + KV cache + 10% overhead
  - Pesos = `params_B × bits/8` (GB)
  - KV cache ≈ `2 × capas × head_dim × context_tokens × 2 bytes` (FP16) / 1e9
  - Capas estimadas: 32 (≤8B), 40 (≤14B), 48 (≤34B), 64 (>34B); head_dim=128
  - Cuantización: Q4_K_M≈4.8b, Q5_K_M≈5.7b, Q8_0≈8.5b, FP16=16b
- **Fit**: `cabe-en-vram` (VRAM ≥ memoria), `descarga-parcial-a-ram` (VRAM+RAM ≥ memoria, VRAM>0), `solo-cpu-ram` (RAM ≥ memoria), `no-cabe`
- **Backend**: NVIDIA→CUDA, AMD→ROCm/Vulkan, Intel→Vulkan/SYCL, sin GPU→CPU
- **Default documentado** si no hay `AIChatSpec`: Llama 3.1 8B Q4_K_M contexto 8k
- **Measured=false** siempre; no se inventan tokens/s

### ia-transcripcion (Whisper)
- Tamaños: tiny(39M)~1GB, base(74M)~1.5GB, small(244M)~2.5GB, medium(769M)~5.5GB, large(1550M)~10.5GB (FP16)
- VRAM ≥10 GB: large en VRAM; 6-9 GB: medium; 3-5 GB: small/base; <3 GB + RAM: offload/CPU

### ia-imagenes (Stable Diffusion / Flux)
- SD 1.5: ≥4 GB VRAM (6+ cómodo); SDXL: ≥8 GB (12+ cómodo); Flux: ≥12 GB (24+ recomendado)
- CPU offload: >10 min/imagen (no viable)
- VRAM dedicada **nunca** incluye SharedMemoryGB

---

## Catálogo de reglas (ruleCatalog)

Ver `internal/rules/catalog.go` para lista completa con `ID`, `Applies`, `Description`, `Source` (fuente documental con fecha).

Fuentes documentales consolidadas en `docs/fuentes.md`.