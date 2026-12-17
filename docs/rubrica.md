# Rúbrica y calibración — Escala de 10 niveles

Versión: **2026.12-1** (ver `RubricVersion` en `internal/rules/api.go`)
Fecha: 2026-12-17

---

## Principio de clasificación

**Regla del eslabón más débil (cuello de botella)**:
```
Nivel final = min(cpuClass, ramClass, storageClass, gpuClass)
```
Donde cada clase es 1-10 según capacidad real (no antigüedad, precio, marca ni suma de specs).

**Datos esenciales faltantes** (CPU nombre/núcleos/hilos, RAM total, almacenamiento sistema) ⇒ **Level 0, Unclassified=true, Missing=[...]**

---

## Catálogo de clases (resumen)

### CPU Class (1-10) — `cpuPerformanceClass()`
Basado en P-cores estimados, hilos, generación aproximada por nombre.
| Clase | Perfil típico | Ejemplo |
|-------|---------------|---------|
| 1 | 1-2 cores, gen antigua | Celeron N3000, Core 2 Duo |
| 2 | 2-4 cores, gen 1 | i3-6100, Ryzen 3 1200 |
| 3 | 4 cores, gen 1-2 | i5-7400, Ryzen 5 2600 |
| 4 | 4-6 cores, gen 2 | i5-10400, Ryzen 5 3600 |
| 5 | 6 cores, gen 2-3 | i5-12400, Ryzen 5 5600 |
| 6 | 8 cores, gen 2-3 | i7-12700, Ryzen 7 5700X |
| 7 | 6-8 P-cores, gen 3-4 | i7-13700K, Ryzen 9 7900 |
| 8 | 8+ P-cores, gen 3-4 | i9-13900K, Ryzen 9 7950X |
| 9 | 12+ P-cores, gen 4 | i9-14900K, Ryzen 9 9950X |
| 10 | 16+ P-cores, gen 4 (HEDT) | Threadripper 7980X, Xeon W-3495X |

### RAM Class (1-10) — `ramClass(GB)`
| Clase | GB |
|-------|-----|
| 1 | <4 |
| 2 | 4-7 |
| 3 | 8-11 |
| 4 | 12-15 |
| 5 | 16-23 |
| 6 | 24-31 |
| 7 | 32-47 |
| 8 | 48-63 |
| 9 | 64-127 |
| 10 | ≥128 |

### Storage Class (1-10) — `storageClass(type)`
| Clase | Tipo |
|-------|------|
| 1 | Desconocido |
| 2 | HDD |
| 3 | — |
| 4 | SATA SSD |
| 5 | — |
| 6 | — |
| 7 | NVMe SSD (base) |
| 8 | NVMe Gen4 |
| 9 | NVMe Gen5 |
| 10 | NVMe Enterprise / RAID |

### GPU Class (1-10) — `gpuPerformanceClass()` → (class, vram)
Basado en VRAM dedicada + arquitectura (bonus/penalización ±1-2).
| Clase | VRAM | Arquitectura típica |
|-------|------|---------------------|
| 1 | <2 GB / iGPU antigua | Intel UHD 630, Vega 3 |
| 2 | 2-3 GB | GTX 1050, RX 560 |
| 3 | 4 GB | GTX 1650, RTX 3050, RX 6400, iGPU moderna (780M) |
| 4 | 6 GB | RTX 3060 6GB, RX 7600, RTX 4060 |
| 5 | 8 GB | RTX 3070, 4060 Ti 8GB, RX 6700 XT |
| 6 | 10 GB | RTX 3080 10GB, RX 6800 |
| 7 | 12 GB | RTX 3060 12GB, 4070, RX 6700 10GB |
| 8 | 16-20 GB | RTX 4080, RX 7900 XT, RTX 3090 20GB |
| 9 | 24 GB | RTX 3090/4090, RX 7900 XTX |
| 10 | 48+ GB | RTX 6000 Ada, H100, A100 |

---

## Calibración con fixtures (testdata/fixtures/)

La siguiente tabla fija el nivel esperado para cada fixture. La prueba automatizada (`TestTierCalibration` en `tier_test.go`) valida que `ClassifyTier` devuelva exactamente estos niveles.

**Regla de clasificación**: Nivel base = min(CPU, RAM, Almacenamiento). GPU actúa como tope (ceiling): solo iGPU → tope 5; GPU dedicada entry (clase 1-2) → tope 5; GPU mid (3-4) → tope 6; GPU mid-high (5-6) → tope 7; GPU high (7-8) → tope 8; GPU top (9-10) → sin tope.

| Fixture | CPU | RAM | Almacenamiento | GPU | Nivel base | Tope GPU | Nivel final | Apodo | Limitado por |
|---------|-----|-----|----------------|-----|------------|----------|-------------|-------|--------------|
| `notebook-ram-soldada` | i5-1135G7 (4C/8T, gen 2) → **clase 4** | 8 GB LPDDR4X soldada → **clase 3** | NVMe 256 GB → **clase 7** | Iris Xe (0.125 GB VRAM, iGPU) → **clase 3** | **3** | 5 (iGPU) | **3** | Bote a remo | `ram` |
| `desktop-oem-fuente-desconocida` | i5-9500 (6C/6T, gen 1-2) → **clase 3** | 8 GB DDR4 → **clase 3** | NVMe 256 GB → **clase 7** | UHD 630 (0.125 GB, iGPU) → **clase 1** | **3** | 5 (iGPU) | **3** | Bote a remo | `cpu` |
| `placa-requiere-bios` | Ryzen 5 2600 (6C/12T, gen 1) → **clase 3** | 16 GB DDR4 → **clase 5** | NVMe 500 GB → **clase 7** | RX 580 8 GB (dedicada, clase 4) | **3** | 6 (GPU mid) | **3** | Bote a remo | `cpu` |
| `ssd-m2-solo-sata` | i5-8250U (4C/8T, gen 2) → **clase 4** | 8 GB DDR4 → **clase 3** | SATA SSD M.2 240 GB → **clase 4** | UHD 620 (0.125 GB, iGPU) → **clase 1** | **3** | 5 (iGPU) | **3** | Bote a remo | `ram` |
| `igpu-memoria-compartida` | Ryzen 7 5700U (8C/16T, gen 3-4) → **clase 8** | 16 GB DDR4 → **clase 5** | NVMe 512 GB → **clase 7** | Radeon iGPU (0.5 GB, iGPU) → **clase 1** | **5** | 5 (iGPU) | **5** | Velero | `ram` |
| `oficina-cumple` | i5-10500 (6C/12T, gen 2-3) → **clase 5** | 16 GB DDR4 → **clase 5** | NVMe 512 GB → **clase 7** | UHD 630 (0.125 GB, iGPU) → **clase 1** | **5** | 5 (iGPU) | **5** | Velero | `cpu` |
| `laboratorio-windows-especifico` | i5-4590 (4C/4T, gen 1-2) → **clase 3** | 8 GB DDR3 → **clase 3** | HDD 500 GB → **clase 2** | HD 4600 (0.0 GB, iGPU) → **clase 1** | **2** | 5 (iGPU) | **2** | Balsa | `almacenamiento` |
| `demo-ofimatica-ia` | Ryzen 5 3600 (6C/12T, gen 2-3) → **clase 5** | 8 GB DDR4 → **clase 3** | SATA SSD 480 GB (sistema) → **clase 4** | GTX 1650 4 GB (dedicada, clase 2) | **3** | 5 (GPU entry) | **3** | Bote a remo | `ram` |

> **Nota**: Con la nueva regla, los equipos de oficina con iGPU (oficina-cumple, desktop-oem, igpu-memoria-compartida) **ya no caen en Nivel 1**. El nivel base (CPU/RAM/Storage) determina la capacidad general; la GPU solo pone tope para niveles altos. Para gaming/IA la aptitud va por perfil (`EvaluateProfiles`), no por el tier global.

---

## Prueba de calibración (Go test)

```go
// En internal/rules/tier_test.go
func TestTierCalibration(t *testing.T) {
	tests := []struct {
		fixture string
		level   int
		nick    string
		limited string
	}{
		{"notebook-ram-soldada", 3, "Bote a remo", "ram"},
		{"desktop-oem-fuente-desconocida", 3, "Bote a remo", "cpu"},
		{"placa-requiere-bios", 3, "Bote a remo", "cpu"},
		{"ssd-m2-solo-sata", 3, "Bote a remo", "ram"},
		{"igpu-memoria-compartida", 5, "Velero", "ram"},
		{"oficina-cumple", 5, "Velero", "cpu"},
		{"laboratorio-windows-especifico", 2, "Balsa", "almacenamiento"},
		{"demo-ofimatica-ia", 3, "Bote a remo", "ram"},
	}
	for _, tc := range tests {
		inv := loadFixture(t, tc.fixture)
		res := ClassifyTier(inv)
		if res.Level != tc.level {
			t.Errorf("%s: level=%d want %d", tc.fixture, res.Level, tc.level)
		}
		if res.Nickname != tc.nick {
			t.Errorf("%s: nickname=%q want %q", tc.fixture, res.Nickname, tc.nick)
		}
		if res.LimitedBy != tc.limited {
			t.Errorf("%s: limited_by=%q want %q", tc.fixture, res.LimitedBy, tc.limited)
		}
	}
}
```

---

## Falsos positivos revisados (notebooks / OEM)

Al implementar y probar con los fixtures, se identificaron y corrigieron los siguientes **falsos positivos** que **NO deben ocurrir** en la versión final:

| Fixture | Regla | Falso positivo original | Corrección aplicada |
|---------|-------|-------------------------|---------------------|
| `notebook-ram-soldada` | `ram.form_factor` / `ram.slots` / `ram.soldered` | Devolvía `compatible` para añadir SO-DIMM | Ahora: `incompatible` (RAM soldada LPDDR4X, 0 ranuras libres reales) + `info-insuficiente` si no hay ModelEvidence |
| `notebook-ram-soldada` | `ram.max_capacity` | Usaba SMBIOS MaxCapacity (64 GB) como confirmado | Ahora: `BoardMaxRAMGB` manual confirmado > SMBIOS inferido; sin manual → `info-insuficiente` |
| `desktop-oem-fuente-desconocida` | `gpu.psu_watts` / `gpu.power_conn` | Asumía fuente genérica 500W+ | Ahora: `info-insuficiente` con pregunta concreta "Necesito el modelo de tu fuente y saber si tiene un conector PCIe de 8 pines"; advierte OEM SFF |
| `desktop-oem-fuente-desconocida` | `gpu.power_conn` | No detectaba restricción OEM | Ahora: si `PSUProprietary=true` → `incompatible` para 12VHPWR/8pin alto |
| `placa-requiere-bios` | `cpu.bios` | No pedía actualización BIOS | Ahora: `condicional` con `Condition: "actualizar BIOS a 3002 antes de instalar, con la CPU actual (Ryzen 5 2600)"` |
| `ssd-m2-solo-sata` | `ssd.interface` | Aceptaba NVMe en ranura SATA-only | Ahora: `incompatible` ("Ranura M.2 solo soporta SATA; NVMe incompatible") |
| `ssd-m2-solo-sata` | `ssd.interface` (ranura sin protocolos) | Asumía NVMe compatible | Ahora: `info-insuficiente` con pregunta "¿La ranura M.2 soporta NVMe, SATA o ambos?" |
| `igpu-memoria-compartida` | `ia-chat` (perfil) | Aprobaba "cabe-en-vram" por tener GPU | Ahora: VRAM dedicada 0.5 GB < pesos+KV (8B Q4_K_M ≈ 5.8 GB) → `descarga-parcial-a-ram` o `solo-cpu-ram`; **nunca** `cabe-en-vram` |
| `oficina-cumple` | `profile.ofimatica` | Podía marcar `no-cumple` por GPU integrada | Ahora: ofimática solo mira RAM+SSD; GPU no es limitante → `cumple` |
| `laboratorio-windows-especifico` | `profile.laboratorio` | No detectaba riesgo continuidad | Ahora: detecta Windows 10 1809 (EOL 2025), puerto serie, driver firmado, dongle → `cumple-con-limites` con `limiting=continuidad` |
| **NUEVOS** | | | |
| `placa-requiere-bios` | `cpu.supported` | "AMD Ryzen 5 5600" no coincidía con "Ryzen 5 5600" en lista | Normalización de nombres (minúsculas, sin marcas AMD/Intel/(R)/(TM), espacios) → ahora coincide |
| `todos` | `tier` (escala 10 niveles) | iGPU arrastraba a Nivel 1 a equipos de oficina | Nueva regla: nivel base = min(CPU, RAM, Storage); GPU como tope (iGPU→5, GPU entry→5, GPU mid→6, etc.) |
| `desktop-oem-fuente-desconocida` | `gpu.psu_watts` + `gpu.power_conn` | Dos preguntas duplicadas de fuente | Una sola pregunta estándar en `gpu.psu_watts`; `gpu.power_conn` sin Question, detalle OEM en Reason |
| `ram.slots` | `ram.slots` (condicional) | Question genérica "Confirma: Reemplazar 1 módulo(s) actual(es)" | Question concreta: "Tu kit trae 2 módulos y tienes 1 ranura libre: tendrás que retirar el módulo de 8 GB actual. ¿Te parece bien quedarte con 32 GB en 2 módulos?" |
| `mini` / `all-in-one` | `gpu.physical_space` | GPU escritorio daba `info-insuficiente` | Ahora `incompatible`: "Equipo tipo mini: no tiene ranura PCIe x16 de escritorio accesible" |
| `perfil programacion` | `programacion` umbrales | "cumple" requería 32 GB | Ahora "cumple" con ≥16 GB + SSD + ≥8 hilos; 32 GB recomendado solo para Docker/VMs pesadas (en WorksToday) |

---

## Cómo ejecutar la calibración

```bash
cd C:\Users\cguer\orca\UpgPC
$env:PATH="$env:USERPROFILE\sdk\go\bin;$env:PATH"
go test ./internal/rules/... -v -run TestTierCalibration
```

Debe salir **PASS** con los 8 fixtures verificados.

---

## Versionado de la rúbrica

- `RubricVersion = "2026.12-1"` → Primera versión calibrada con 8 fixtures.
- Cambios en criterios, umbrales o apodos ⇒ bump de versión (ej. `2026.12-2`).
- La versión va en `TierResult.RubricVersion` y en `Rubric()` output para trazabilidad.