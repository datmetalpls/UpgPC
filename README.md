# Qué le falta a mi PC

Diagnóstico liviano y planificación de upgrades. Responde: **«Con el computador que ya tengo,
mi presupuesto y lo que quiero hacer, ¿me conviene mantenerlo, mejorar una pieza o cambiar de equipo?»**

- Un solo ejecutable en Go (sin Python, Electron, servicios residentes ni instaladores).
- Funciona **sin internet y sin permisos de administrador**. Nunca cambia la BIOS, particiona discos ni instala sistemas.
- Informe **HTML autocontenido** (se abre con doble clic, sin servidor) y **JSON**.
- Los informes omiten por defecto número de serie, nombre del equipo y usuario.

## La forma fácil: doble clic

Haz doble clic en `quelefalta.exe`. Se abre un asistente que:

1. muestra «Leyendo piezas de tu PC…» y luego lista lo encontrado (procesador, RAM, tarjeta gráfica, discos…);
2. pregunta para qué usas el PC, cuál uso es el principal, cuánto quieres gastar, si aceptas usados y tu región;
3. ofrece cargar una cotización CSV (arrastrando el archivo a la ventana) o seguir sin precios;
4. muestra el resultado y abre el informe completo en el navegador. Los informes quedan en `Documentos\QueLeFaltaAMiPC`.

Desde una terminal, el mismo asistente se abre con `quelefalta asistente`.

## Uso por línea de comandos (Windows 10/11)

```powershell
# 1. Escanear este equipo (≈ 8 s) y ver las métricas
.\quelefalta.exe escanear --metricas -o inventario.json

# 2. Caso típico: $150.000, ofimática + programación + IA local ocasional
.\quelefalta.exe evaluar --inventario inventario.json `
    --perfiles ofimatica,programacion,ia-chat --prioridad programacion `
    --presupuesto 150000 --region Metropolitana `
    --ofertas mi-cotizacion.csv --html informe.html --json informe.json

# Sin --inventario ni --fixture, `evaluar` escanea en vivo.
# Demostración con datos de prueba (NO son precios de mercado):
.\quelefalta.exe evaluar --fixture demo-ofimatica-ia --perfiles ofimatica,programacion,ia-chat `
    --prioridad programacion --presupuesto 150000 --ofertas testdata\offers\DEMO-ofertas.csv --html demo.html
```

Otros comandos (`quelefalta ayuda` para la lista completa):

| Comando | Para qué |
|---|---|
| `manual --set psu_watts=550 --set pcie_8pin=1 ...` | Datos que requieren inspección (fuente, conectores, gabinete, disipador, ranuras M.2). Se guardan en `manual.json` como «usuario». |
| `simular --pieza "tipo=gpu,modelo=RTX 3060,vram_gb=12,largo_mm=242,fuente_min_w=550,conector_energia=8pin"` | «Simular antes de comprar»: compatibilidad y perfiles antes→después. |
| `comparar antes.json despues.json [--html cambios.html]` | «Antes y después» entre dos escaneos. |
| `ofertas --ofertas archivo.csv` | Valida y muestra ofertas deduplicadas. |
| `reglas`, `rubrica` | Publica las reglas y la rúbrica de 10 niveles. |

Perfiles: `ofimatica`, `programacion`, `multitarea`, `gaming-1080p`, `gaming-1440p`, `gaming-4k`, `edicion`,
`ia-chat`, `ia-transcripcion`, `ia-imagenes`, `laboratorio`. Opciones útiles: `--condicion nuevo|usado|cualquiera`,
`--continuidad` (equipos de laboratorio), `--mano-obra`, `--migracion`, `--ia-modelo/--ia-params/--ia-cuant/--ia-contexto`,
`--sin-apodos`, `--incluir-privados`.

## Ofertas (mercado chileno)

En esta entrega la vía funcional es **importar una cotización CSV** (formato en [docs/csv-ofertas.md](docs/csv-ofertas.md)):
precio por transferencia y con otros medios por separado, despacho (vacío = desconocido, el costo queda «incompleto»),
stock, fecha de consulta (más de 14 días = antigua). No hay consulta de precios en vivo: el informe declara siempre la
fuente usada, y los archivos de demostración se marcan como tales y nunca se presentan como precios de mercado.

## Compilar y probar

Requiere Go 1.27.

```powershell
go vet ./...
go test ./...
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -trimpath -ldflags "-s -w" -o dist/quelefalta.exe ./cmd/quelefalta
$env:GOOS="linux";   $env:GOARCH="amd64"; go build -trimpath -o dist/quelefalta-linux-amd64 ./cmd/quelefalta
```

## Documentación

- [docs/arquitectura.md](docs/arquitectura.md) — contrato, paquetes, reparto entre agentes y criterios de aceptación.
- [docs/matriz-pruebas.md](docs/matriz-pruebas.md) — escenarios obligatorios, resultados observados y métricas reales.
- [docs/reglas.md](docs/reglas.md), [docs/fuentes.md](docs/fuentes.md), [docs/rubrica.md](docs/rubrica.md) — reglas explicables, fuentes y escala de 10 niveles.
- [docs/ux-reporte.md](docs/ux-reporte.md) — decisiones del informe HTML.
- [docs/backlog.md](docs/backlog.md) — extensiones pendientes.
