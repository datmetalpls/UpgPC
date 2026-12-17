# Qué le falta a mi PC — arquitectura y reparto

Pregunta del producto: «Con el computador que ya tengo, mi presupuesto y lo que quiero
hacer, ¿me conviene mantenerlo, mejorar una pieza o cambiar de equipo?»

## Stack y límites

- Go 1.27 o superior en el PATH.
- **Ventana (`cmd/quelefalta/gui_*.go`, `gui/app.html`)**: única dependencia externa aprobada,
  `github.com/jchv/go-webview2` (Windows, sin cgo). El HTML va embebido en el `.exe` y habla con Go por
  funciones enlazadas (`qlfScan`, `qlfEvaluate`…): no hay servidor ni puertos. `gui_api.go` es independiente
  de la plataforma y tiene pruebas; el escaneo corre fuera del hilo de la ventana.
- Sin Python, Electron, ni servicios residentes. **Sin dependencias externas de Go**
  salvo acuerdo con el arquitecto (stdlib + `syscall`; excepción: WebView2 para la ventana).
- Diagnóstico básico sin internet, sin admin, sin instalar nada.
- Metas del núcleo: escaneo < 15 s y pico de memoria < 100 MB (proceso principal),
  midiendo aparte los procesos auxiliares.
- El programa NUNCA cambia la BIOS, particiona discos ni instala sistemas operativos.

## Paquetes y dueños (límites estrictos: no edites paquetes ajenos)

| Ruta | Dueño | Contenido |
|---|---|---|
| `internal/model` | Claude | Contrato común (componente, evidencia, regla, oferta, recomendación). Sólo lectura para el resto. |
| `testdata/fixtures`, `testdata/offers` | Claude (+ Nemotron puede AÑADIR fixtures nuevos) | Fixtures compartidos. |
| `internal/rules` | Nemotron | Compatibilidad, perfiles, escala 10 niveles, calidad, SO, IA local, catálogo de clases de rendimiento. `api.go` = firmas fijas. |
| `docs/reglas.md`, `docs/fuentes.md`, `docs/rubrica.md` | Nemotron | Reglas, fuentes fechadas, rúbrica y calibración. |
| `internal/inventory` | Codex | Proveedores por SO (Windows CIM/API; Linux /sys,/proc), datos manuales, redacción de privados, diff antes/después, métricas. |
| `internal/market` | Codex | Adaptadores de ofertas: importación CSV, deduplicación, antigüedad. |
| `cmd/quelefalta` | Codex | CLI. |
| `internal/advisor` | Claude | Escenarios mantener/mejorar/cambiar, ranking por presupuesto, decisión. |
| `internal/report` | Agy | HTML autocontenido (plantilla embebida con `embed`). `api.go` = firma fija. |

## Contrato de datos

Ver `internal/model/model.go`. Puntos clave:

- Cada dato lleva procedencia: `detectado`, `inferido`, `usuario`, `desconocido`.
  Valor cero = desconocido. **Nunca inventar** watts, ranuras libres, RAM máxima,
  espacio físico ni VRAM.
- `GPU.DedicatedVRAMGB` jamás incluye `SharedMemoryGB`.
- Estados de compatibilidad: `compatible`, `condicional`, `incompatible`, `info-insuficiente`;
  con razón, evidencia y, si falta un dato, una pregunta concreta.
- Ofertas: `IsDemo` nunca se presenta como precio de mercado; `ShippingCLP == nil` =
  despacho desconocido; `Stale` = consulta antigua; transferencia vs otros medios separados.

## Formato CSV de ofertas

Ver `docs/csv-ofertas.md`. Ejemplo: `testdata/offers/DEMO-ofertas.csv` (DEMOSTRACIÓN).

## CLI (Codex)

```
quelefalta escanear   [-o inventario.json] [--manual manual.json] [--metricas]
quelefalta manual     --inventario inv.json --set psu_watts=550 --set pcie_8pin=1 ...  (escribe manual.json)
quelefalta evaluar    --inventario inv.json | --fixture nombre  --perfiles ofimatica,programacion,ia-chat
                      --prioridad programacion --presupuesto 150000 [--region ...] [--condicion nuevo|usado|cualquiera]
                      [--ofertas archivo.csv ...] [--continuidad] [--mano-obra N] [--migracion N]
                      [--ia-modelo "Llama 3.1 8B" --ia-params 8 --ia-cuant Q4_K_M --ia-contexto 8]
                      [--html informe.html] [--json informe.json] [--sin-apodos] [--incluir-privados]
quelefalta simular    (igual que evaluar) --pieza tipo=gpu,modelo=...,vram_gb=12,...  compara actual vs propuesto
quelefalta comparar   antes.json despues.json  (antes y después)
quelefalta ofertas    --ofertas archivo.csv   (valida e imprime, deduplicadas)
quelefalta reglas | rubrica                    (publica reglas y rúbrica)
```

Por defecto los informes omiten serie, nombre de equipo y usuario.

## Criterios de aceptación de la primera entrega

1. `go build ./...`, `go vet ./...` y `go test ./...` pasan.
2. `GOOS=windows GOARCH=amd64 go build -o dist/quelefalta.exe ./cmd/quelefalta` produce el ejecutable.
3. Escaneo real en Windows sin admin: < 15 s, pico < 100 MB, métricas reportadas en el JSON.
4. Un proveedor que falla no borra los resultados de los demás (`scanner.providers[].ok=false`).
5. Escenarios obligatorios con pruebas (fixtures en `testdata/fixtures`):
   notebook con RAM soldada; desktop OEM con fuente desconocida; placa que requiere BIOS;
   SSD M.2 con protocolo incompatible; iGPU con memoria compartida; oficina que ya cumple;
   laboratorio con versión de Windows específica.
6. Demo: «Tengo $150.000 CLP; ofimática, programación e IA local ocasional» responde
   qué pieza primero, qué oferta cabe y qué confirmar antes de pagar; y puede concluir
   «guarda la plata».
7. El informe HTML abre con file:// sin red y muestra primero: uso elegido, recomendación,
   costo estimado en CLP y qué verificar antes de comprar.
