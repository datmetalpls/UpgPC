# Matriz de pruebas y resultados observados

Fecha: 2026-12-17. Comandos: `go vet ./...` (sin avisos) y `go test ./... -count=1` (todo en verde: 6 paquetes con pruebas, 63 pruebas).

## Tipos de verificación (no se mezclan)

| Tipo | Qué cubre | Estado |
|---|---|---|
| **Pruebas con fixtures** | Reglas, asesor, reporte y CLI sobre `testdata/fixtures/*.json` + `testdata/offers/DEMO-ofertas.csv` | `go test ./...` en verde |
| **Ejecución real en Windows** | `dist/quelefalta.exe` en el equipo de prueba (abajo), usuario **sin** permisos de administrador | 3 escaneos + `evaluar` en vivo, OK |
| **Compilación cruzada Linux** | `GOOS=linux go build` → `dist/quelefalta-linux-amd64` | Compila; **no ejecutado en Linux real** |

## Escenarios obligatorios (fixtures, vía `dist/quelefalta.exe evaluar`, ofertas DEMO)

| Escenario | Fixture | Pedido | Resultado observado | Pruebas |
|---|---|---|---|---|
| Notebook con RAM soldada | `notebook-ram-soldada` | programación, $150.000 | Todas las RAM **incompatibles** (LPDDR4X soldada, sin ranuras); GPU de escritorio incompatible → **guarda la plata** | `TestEvaluateCandidate_RAM_Soldada_Notebook`, `TestNotebookSoldadaNoRecomiendaRAM` |
| Desktop OEM con fuente desconocida | `desktop-oem-fuente-desconocida` | gaming 1080p, $400.000 | RTX 3060 **información insuficiente** → **esperar y verificar**; pregunta: «Necesito el modelo de tu fuente y saber si tiene un conector PCIe de 8 pines» + largo máximo del gabinete | `TestEvaluateCandidate_GPU_OEM_Fuente_Desconocida`, `TestOEMSinFuenteEsperaYVerifica` |
| Placa que requiere actualizar BIOS | `placa-requiere-bios` | multitarea | Ryzen 5 5600 **condicional**: actualizar BIOS a 3002 o superior antes de cambiar la CPU (BIOS actual 1820) | `TestEvaluateCandidate_CPU_BIOS_Condicional` |
| SSD M.2 con protocolo incompatible | `ssd-m2-solo-sata` | ofimática | NVMe **incompatible** (ranura M.2 sólo SATA según manual); M.2 sin protocolo conocido → información insuficiente | `TestEvaluateCandidate_SSD_M2_Solo_SATA_Incompatible_NVMe`, `..._Sin_Protocolo_InfoInsuficiente` |
| iGPU con memoria compartida | `igpu-memoria-compartida` | IA chat | VRAM dedicada 0,5 GB (los 7,7 GB compartidos no se suman); IA chat «sólo CPU+RAM» → cumple con límites; GPU de escritorio incompatible en mini PC → **guarda la plata** | `TestProfiles_AIChat_iGPU_Not_Cabe_En_VRAM`, `TestIntegratedGPUAndSoldered`, `TestVRAMSeparada` |
| Oficina que ya cumple | `oficina-cumple` | ofimática, $150.000 | Ofimática **cumple** → **«Guarda la plata: tu PC ya cumple»**; nivel 5 Velero, calidad «excelente» | `TestOficinaQueCumpleGuardaLaPlata`, `TestProfiles_Office_Cumple` |
| Laboratorio con Windows específico | `laboratorio-windows-especifico` | laboratorio, continuidad | **Esperar y verificar** (continuidad prioritaria); pide confirmar con el proveedor software/driver/RS‑232/dongle e imagen del disco; Windows 11 **no cumple** (i5‑4590, TPM 1.2, Legacy) | `TestLaboratorioContinuidad`, `TestProfiles_Laboratorio_Windows_Specific_Risk`, `TestWindows11PorFixture` |

## Demostración de extremo a extremo

«Tengo $150.000 CLP y uso mi PC para ofimática, programación e IA local ocasional.»

| Entrada | Resultado |
|---|---|
| Fixture `demo-ofimatica-ia` (Ryzen 5 3600, 8 GB DDR4 en 1 de 2 ranuras, GTX 1650 4 GB), $150.000, ofertas DEMO | **Mejorar: compra primero RAM DDR4 16 GB (1×16)** — $29.990 por transferencia, Tienda Demo B, en stock, 14‑dic. Programación pasa de «cumple con límites» a «cumple». Costo **incompleto** (despacho desconocido). Antes de pagar: capacidad máxima de RAM en el manual de la placa, costo de despacho, reemplazar los precios de demostración por una cotización real, medio de pago (con otros medios $31.990). Confianza media. |
| Mismo equipo, $15.000 | **Guarda la plata**: ninguna oferta que quepa mejora la tarea prioritaria |
| **Este equipo real** (escaneo en vivo), $150.000 | **Guarda la plata: tu PC ya cumple** (32 GB, RTX 4060 8 GB; nivel 7 Crucero) |

`TestDemo150k`, `TestDemoSinPresupuestoUtil`, `TestCLIDemo`.

## Métricas reales del escaneo

Equipo de prueba: desktop armado, AMD Ryzen 7 3700X, placa MSI MAG B550 TOMAHAWK, 32 GB DDR4 (4 módulos), NVIDIA RTX 4060 8 GB,
2 SSD NVMe + 1 SSD SATA + 1 HDD, Windows 11 Pro build 26300, **usuario sin administrador**.

| Corrida | Tiempo total | Pico RAM proceso principal | Procesos auxiliares | Pico RAM auxiliar (PowerShell/CIM) | Proveedores fallidos |
|---|---|---|---|---|---|
| 1 | 7.669 ms | 13,8 MB | 1 | 128,5 MB | tpm (acceso denegado), battery_static, battery_full (clase inexistente en desktop) |
| 2 | 7.562 ms | 13,9 MB | 1 | 128,1 MB | ídem |
| 3 | 7.596 ms | 13,9 MB | 1 | 128,4 MB | ídem |

Metas: escaneo < 15 s ✔; pico del proceso principal < 100 MB ✔. El auxiliar es un único `powershell.exe` que agrupa todas
las consultas CIM (no un proceso por componente); su memoria se informa por separado y supera los 100 MB: reemplazarlo por
WMI/COM nativo desde Go es la vía para bajarla (ver backlog). Los fallos de proveedores no borran el resto del inventario
(`TestFailedProvider`).

## Ventana gráfica (WebView2), mismo equipo

Recorrido real en la ventana (escaneo → usos → resultado → simulador), manejada por accesibilidad:

| Medición | Valor |
|---|---|
| Escaneo dentro de la ventana | 7,9–8,6 s, la ventana no se congela (escaneo en otra goroutine) |
| Pico RAM del proceso principal | 31,3 MB |
| Procesos de WebView2 | 8, ≈ 348 MB en total (motor de Edge; se cierran con la ventana) |
| Resultado para ofimática + programación + IA chat, $150.000 | Guarda la plata · Nivel 7 de 10 · Crucero (igual que el informe) |
| Doble clic | se oculta y suelta la consola; si falta WebView2 se usa el asistente de consola |

La ventana cumple la meta del proceso principal (< 100 MB), pero WebView2 suma ≈ 350 MB mientras está abierta.
Quien necesite el mínimo de memoria usa `quelefalta asistente` o la CLI.

## Defectos encontrados en la revisión de punta a punta (y corregidos)

| Defecto | Riesgo de mala compra | Corrección |
|---|---|---|
| VRAM de RTX 4060 informada como 4 GB «detectado» (AdapterRAM truncado) | IA/gaming mal evaluados | Lectura de registro por subclave; AdapterRAM truncado nunca se presenta como detectado |
| Disco NVMe informado como «SCSI», sin tipo de medio | SSD/HDD mal clasificados | MSFT_PhysicalDisk (BusType/MediaType) |
| «AMD Ryzen 5 5600» no coincidía con «Ryzen 5 5600» en la lista de soporte | Rechazo falso de CPU compatible | Normalización de modelos |
| Escala: la iGPU hundía a «Tablón» equipos de oficina correctos | Clasificación engañosa | Núcleo CPU/RAM/disco; GPU sólo como tope de niveles altos |
| Windows 11 «no cumple» en i5‑10500 / Ryzen 3600 | Recomendación de cambio innecesaria | Detección de generación por número de modelo; evaluación aunque no esté instalado |
| Perfil IA chat devolvía un estado fuera del contrato | El asesor no podía valorar mejoras de IA | Mapeo a `cumple / cumple con límites / no cumple` + prueba de contrato |
| Elegía oferta usada, antigua y sin stock por ser más barata | Compra con precio/stock no vigentes | Con igual impacto, prioriza ofertas vigentes y con stock |
| Chipset inferido como «AMD SMBus» | Dato falso en inventario | Desde el nombre de la placa (B550) o un dispositivo que nombre el modelo |
| RAM simulada sin formato marcada «incompatible» («actual DIMM vs candidato ») | Descartar una pieza válida | Sin formato en la oferta ⇒ «falta información» con pregunta (`TestRAMFormFactorSinDatoEnOferta`) |
