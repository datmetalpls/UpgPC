# Fuentes documentales — «Qué le falta a mi PC»

Fecha de consulta base: **2026-12-17** (salvo indicación distinta).
Todas las fuentes son públicas y verificables. Si se cita algo de memoria sin verificar, se indica explícitamente.

---

## Especificaciones técnicas y estándares

| Área | Fuente | Fecha consulta | Notas |
|------|--------|----------------|-------|
| JEDEC DDR3/DDR4/DDR5/LPDDR | JEDEC Standards (jedec.org) | 2026-12 | Especificaciones de voltaje, velocidad, factor de forma |
| PCI-SIG M.2 / PCIe | PCI-SIG Specifications (pcisig.com) | 2026-12 | M.2 form factors, keying, protocolos NVMe/SATA |
| ATX / SFX / TFX PSU | Intel Form Factor Specs | 2026-12 | Dimensiones, conectores, eficiencia 80 PLUS |
| SMBIOS / DMI | DMTF DSP0134 | 2026-12 | Estructura Memory Array, Memory Device, Processor, BaseBoard |

---

## CPU: arquitecturas, generaciones, sockets

| Tema | Fuente | Fecha consulta | Notas |
|------|--------|----------------|-------|
| Intel Core generaciones (8th-14th, Core Ultra) | Intel ARK (ark.intel.com) | 2026-12 | Núcleos, hilos, socket, TDP, gráficos integrados |
| AMD Ryzen 1000-9000, EPYC | AMD Product Specs (amd.com) | 2026-12 | Zen/Zen+/Zen 2/3/4/5, socket AM4/AM5/SP5, TDP |
| Listas CPU soportadas por placa | Manuales ASUS, MSI, Gigabyte, ASRock (sitios oficiales) | 2026-12 | `SupportedCPUs`, `CPUMinBIOS` por modelo de placa |
| Windows 11 CPU lista oficial | Microsoft: "Supported processors for Windows 11" | 2026-12 | Intel 8th gen+ (Coffee Lake), AMD Zen 2+ (Ryzen 3000 desktop / 4000 mobile) |

---

## GPU: VRAM, TDP, conectores, requisitos de fuente

| Tema | Fuente | Fecha consulta | Notas |
|------|--------|----------------|-------|
| NVIDIA GeForce RTX 20/30/40 series | NVIDIA Specs (nvidia.com) | 2026-12 | VRAM, TDP, MinPSUW, conectores (8pin, 12VHPWR), largo, ranuras |
| AMD Radeon RX 5000/6000/7000 | AMD Specs (amd.com) | 2026-12 | VRAM, TDP, MinPSUW, conectores, dimensiones |
| Intel Arc | Intel Arc Specs (intel.com) | 2026-12 | VRAM, TDP, conectores |
| Conector 12VHPWR (ATX 3.0) | PCI-SIG CEM 5.0 / Intel ATX 3.0 | 2026-12 | 12VHPWR = 12+4 pines, hasta 600W |

---

## Almacenamiento: NVMe, SATA, M.2

| Tema | Fuente | Fecha consulta | Notas |
|------|--------|----------------|-------|
| NVMe Spec | NVM Express (nvmexpress.org) | 2026-12 | PCIe Gen 3/4/5, colas, comandos |
| M.2 Keying (M, B, B+M) | PCI-SIG M.2 Spec | 2026-12 | Llave M = NVMe; Llave B = SATA; B+M = ambos |
| SATA 3.0 / 6Gbps | SATA-IO | 2026-12 | Límite práctico ~560 MB/s |

---

## Memoria: factores de forma, soldada, capacidad máxima

| Tema | Fuente | Fecha consulta | Notas |
|------|--------|----------------|-------|
| SO-DIMM vs DIMM | JEDEC | 2026-12 | Dimensiones, notch position |
| LPDDR4X / LPDDR5 | JEDEC | 2026-12 | Soldada (on-package/on-board), no reemplazable |
| SMBIOS MaxCapacity fiabilidad | Varios foros técnicos, experiencia | 2026-12 | **Inferido**: SMBIOS suele reportar límite teórico del controlador, no de la placa; usar manual de placa (BoardMaxRAMGB) |

---

## Perfiles de uso: umbrales prácticos

| Perfil | Fuente / Justificación | Fecha consulta |
|--------|------------------------|----------------|
| Ofimática (8/16 GB + SSD) | Requisitos Microsoft 365 / Google Workspace / LibreOffice; experiencia real | 2026-12 |
| Programación (16/32 GB + SSD + hilos) | VS Code, IntelliJ, Docker Desktop, compilación Rust/Go/C++; experiencia | 2026-12 |
| Gaming 1080p/1440p/4K VRAM | Requisitos juegos 2023-2025 (Cyberpunk 2077, Alan Wake 2, CoD, etc.); benchmarks TechPowerUp, GamersNexus, Hardware Unboxed | 2026-12 |
| Edición video (DaVinci, Premiere, After Effects) | Requisitos oficiales Blackmagic/Adobe; benchmarks PugetSystems | 2026-12 |
| IA local LLM (memoria pesos+KV) | llama.cpp docs (github.com/ggerganov/llama.cpp); cuantización k-quants; papers "Quantization and Training of Neural Networks" | 2026-12 |
| Whisper tamaños | OpenAI Whisper model card (github.com/openai/whisper); benchmarks comunitarios | 2026-12 |
| Stable Diffusion / SDXL / Flux VRAM | Automatic1111, ComfyUI docs; requirements VRAM fp16/bf16 | 2026-12 |

---

## Sistema Operativo

| OS | Fuente | Fecha consulta | Notas |
|----|--------|----------------|-------|
| Windows 11 24H2/25H2 requisitos | Microsoft: "Windows 11 requirements" (learn.microsoft.com) | 2026-12 | TPM 2.0, UEFI+SB, CPU lista, 4GB RAM, 64GB |
| Windows 10 22H2 lifecycle | Microsoft: "Windows 10 release information" | 2026-12 | Fin soporte 14-oct-2025; ESU pago |
| Ubuntu 24.04 LTS | Ubuntu 24.04 Release Notes (ubuntu.com) | 2026-12 | 4GB RAM, 25GB disco, x64/ARM64 |
| Linux Mint 22 | Linux Mint 22 Release Notes (linuxmint.com) | 2026-12 | Basado en Ubuntu 24.04 |
| Fedora 41 | Fedora 41 Installation Guide (docs.fedoraproject.org) | 2026-12 | 2GB RAM (4GB rec), 20GB, rpmfusion para NVIDIA |
| Secure Boot Linux shim | Microsoft UEFI CA; Linux Foundation | 2026-12 | Shim firmado por Microsoft para SB |

---

## Calidad de fuente (PSU) — sin mediciones propias

| Tema | Fuente | Fecha consulta | Notas |
|------|--------|----------------|-------|
| 80 PLUS eficiencia | 80 PLUS (80plus.org) | 2026-12 | Bronce/Plata/Oro/Platino/Titanio |
| ATX 3.0 / 12VHPWR | Intel ATX 3.0 Spec | 2026-12 | Transient response, 2x excursion |
| OEM SFF propietarias | Experiencia comunidad (Dell OptiPlex, HP ProDesk, Lenovo ThinkCentre) | 2026-12 | **De memoria**: fuentes flex-ATX o propietarias con conectores limitados; no se verificó cada modelo |

---

## Rúbrica 10 niveles y calibración

| Tema | Fuente | Fecha consulta | Notas |
|------|--------|----------------|-------|
| Niveles 1-10 (apodos, criterios) | **Definición propia del proyecto** (docs/rubrica.md) | 2026-12 | Basada en capacidades reales (CPU clase, RAM, almacenamiento, GPU+VRAM), regla del eslabón más débil |
| Equipos de referencia (calibración) | Fixtures testdata/fixtures/* + conocimiento de mercado | 2026-12 | Ver `docs/rubrica.md` para tabla de calibración |

---

## Notas sobre fuentes «de memoria» (no verificadas en esta sesión)

> Las siguientes afirmaciones se basan en experiencia acumulada y conocimiento general del dominio; **no se verificó la fuente primaria en esta sesión**. Deben tratarse como heurísticas, no como hechos citables.

- "Fuentes OEM SFF (Dell OptiPlex, HP ProDesk/EliteDesk, Lenovo ThinkCentre M/Tiny) suelen ser flex-ATX o propietarias con 1-2 conectores PCIe 6/8 pines como mucho, y rara vez 12VHPWR."
- "SMBIOS `MaxCapacityGB` suele ser el límite del controlador de memoria (ej. 64 GB en plataformas DDR4 de 2 ranuras), no el límite validado por el fabricante de la placa."
- "LPDDR4X/LPDDR5 en notebooks casi siempre van soldadas (on-package u on-board); `FormFactor=Row of chips` en SMBIOS indica soldada."
- "GPU integradas modernas (Intel Xe, AMD RDNA 2/3 iGPU) reportan `DedicatedVRAMGB` ~0.5-1 GB (UMA frame buffer), el resto es `SharedMemoryGB`."
- "Whisper large-v3 ~1.55B params → ~10.5 GB FP16; cuantizado int8 ~3.5 GB pero llama.cpp/whisper.cpp usan FP16 para KV."

---

## Versión del documento

- `docs/fuentes.md` generado: 2026-12-17
- Corresponde a `RubricVersion = "2026.12-1"` en `internal/rules/api.go`