# Qué le falta a mi PC

Diagnóstico liviano de tu computador y planificación de mejoras, en español de Chile. Responde una sola pregunta:

> **«Con el computador que ya tengo, mi presupuesto y lo que quiero hacer, ¿me conviene mantenerlo, mejorar una pieza o cambiar de equipo?»**

- **Un solo ejecutable** (≈ 6 MB). No se instala, no necesita internet ni permisos de administrador.
- **Sólo lee.** Nunca cambia la BIOS, particiona discos ni instala sistemas.
- Cada dato dice de dónde viene: **detectado**, **inferido**, **ingresado por ti** o **desconocido**. Lo que no se puede saber sin abrir el equipo (watts de la fuente, ranuras libres, espacio físico) no se inventa: se pregunta.
- Recomendación con costo en pesos chilenos, lo que debes **verificar antes de pagar** y la comparación **mantener / mejorar / cambiar**. A veces la respuesta es «espera y verifica» o «guarda la plata».
- Informe **HTML autocontenido** y **JSON**. Por defecto omiten número de serie, nombre del equipo y usuario, para que puedas compartirlos.

## Descargar y usar (Windows 10/11)

1. Descarga **`quelefalta.exe`** desde la [última versión (Releases)](https://github.com/datmetalpls/UpgPC/releases/latest).
2. Haz **doble clic**. Si Windows SmartScreen avisa «Windows protegió su PC», elige *Más información → Ejecutar de todas formas* (el ejecutable no está firmado).
3. Sigue los tres pasos de la ventana:

| 1 · Leyendo piezas | 2 · Tu uso y presupuesto |
|---|---|
| ![Leyendo piezas](docs/img/1-leyendo-piezas.png) | ![Uso y presupuesto](docs/img/2-uso-presupuesto.png) |
| **3 · Resultado** | **Simular una pieza antes de comprarla** |
| ![Resultado](docs/img/3-resultado.png) | ![Simulador](docs/img/4-simular.png) |

1. **Leyendo piezas:** en unos 8 segundos muestra procesador, RAM, tarjeta gráfica, discos, placa y sistema. Lo que no pudo leer queda marcado con «?».
2. **Tu uso y presupuesto:** eliges para qué usas el PC (ofimática, programación, juegos, edición, IA local…) y marcas con ☆ el uso más importante. Indicas cuánto quieres gastar, si aceptas piezas usadas y tu región. Si tienes una **cotización CSV**, arrástrala a la ventana.
3. **Resultado:** la recomendación, su costo, el nivel de tu PC en la escala de 10 (de *Tablón* a *PC NASA*), lo que debes verificar antes de comprar, y los botones para **simular otra pieza** y **ver el informe completo**.

Los informes se guardan en `Documentos\QueLeFaltaAMiPC`.

La ventana usa **Microsoft Edge WebView2**, que ya viene con Windows 10/11. Si falta, el doble clic abre el mismo asistente en modo consola. WebView2 guarda una caché en `%LOCALAPPDATA%\QueLeFaltaAMiPC\WebView2`, que puedes borrar cuando quieras.

## Precios (mercado chileno)

El programa **no consulta precios en internet**. Usa la cotización que tú le entregas en un CSV ([formato](docs/csv-ofertas.md)):

- precio por transferencia y con otros medios de pago, por separado;
- despacho (si no se indica, el costo queda «incompleto»);
- stock y fecha de consulta (más de 14 días cuenta como antigua).

Sin cotización igual te dice si conviene gastar y en qué pieza. El archivo `testdata/offers/DEMO-ofertas.csv` es sólo una **demostración**: sus precios no son de mercado y el programa lo avisa siempre.

## Línea de comandos

Todo lo que hace la ventana también funciona desde PowerShell o cmd:

```powershell
# Ventana o asistente de consola
.\quelefalta.exe ventana
.\quelefalta.exe asistente

# Escanear este equipo y ver tiempo y memoria
.\quelefalta.exe escanear --metricas -o inventario.json

# Caso típico: $150.000 para ofimática + programación + IA local ocasional
.\quelefalta.exe evaluar --inventario inventario.json `
    --perfiles ofimatica,programacion,ia-chat --prioridad programacion `
    --presupuesto 150000 --region Metropolitana `
    --ofertas mi-cotizacion.csv --html informe.html --json informe.json

# Demostración con un equipo de prueba (precios de demostración, NO de mercado)
.\quelefalta.exe evaluar --fixture demo-ofimatica-ia --perfiles ofimatica,programacion,ia-chat `
    --prioridad programacion --presupuesto 150000 --ofertas testdata\offers\DEMO-ofertas.csv --html demo.html
```

| Comando | Para qué |
|---|---|
| `manual --set psu_watts=550 --set pcie_8pin=1 ...` | Datos que requieren abrir el equipo (fuente, conectores, gabinete, disipador, ranuras M.2). Quedan marcados como «ingresado por ti». |
| `simular --pieza "tipo=gpu,modelo=RTX 3060,vram_gb=12,largo_mm=242,fuente_min_w=550,conector_energia=8pin"` | Simular antes de comprar: compatibilidad y cómo quedaría cada uso. |
| `comparar antes.json despues.json [--html cambios.html]` | Antes y después entre dos escaneos. |
| `ofertas --ofertas archivo.csv` | Validar una cotización y ver las ofertas sin duplicados. |
| `reglas`, `rubrica` | Ver las reglas de compatibilidad y la escala de 10 niveles. |
| `ayuda` | Lista completa de comandos y opciones. |

Usos disponibles: `ofimatica`, `programacion`, `multitarea`, `gaming-1080p`, `gaming-1440p`, `gaming-4k`, `edicion`, `ia-chat`, `ia-transcripcion`, `ia-imagenes` y `laboratorio`.

Opciones útiles:
- `--condicion nuevo|usado|cualquiera`
- `--continuidad`, para equipos de laboratorio
- `--mano-obra` y `--migracion`
- `--ia-modelo`, `--ia-params`, `--ia-cuant` y `--ia-contexto`
- `--sin-apodos`
- `--incluir-privados`

## Rendimiento medido

Medido en un desktop con Ryzen 7 3700X, 32 GB y Windows 11, con un usuario sin administrador:

- **Escaneo:** unos 8 s, bajo la meta de 15 s.
- **Proceso principal:** unos 14 MB en consola y unos 31 MB con la ventana, bajo la meta de 100 MB.
- **Ayudante de PowerShell** que hace las consultas al sistema: unos 128 MB, que superan la meta.
- **WebView2:** unos 350 MB mientras la ventana está abierta.

Si necesitas gastar el mínimo de memoria, usa `asistente` o la CLI. Los detalles están en [docs/matriz-pruebas.md](docs/matriz-pruebas.md).

## Compilar desde el código

Requiere Go 1.27 o superior.

```powershell
go vet ./...
go test ./...
go build -trimpath -ldflags "-s -w" -o dist/quelefalta.exe ./cmd/quelefalta
$env:GOOS="linux"; go build -trimpath -o dist/quelefalta-linux-amd64 ./cmd/quelefalta
```

La única dependencia externa es [`github.com/jchv/go-webview2`](https://github.com/jchv/go-webview2), para la ventana en Windows. Todo lo demás usa la biblioteca estándar de Go.

En Linux por ahora funcionan la CLI y el asistente de consola. Ese binario todavía no se ha probado en un equipo Linux real.

## Documentación

- [docs/arquitectura.md](docs/arquitectura.md): contrato de datos, paquetes y criterios de aceptación.
- [docs/matriz-pruebas.md](docs/matriz-pruebas.md): escenarios obligatorios, resultados observados y métricas reales.
- [docs/reglas.md](docs/reglas.md), [docs/fuentes.md](docs/fuentes.md) y [docs/rubrica.md](docs/rubrica.md): reglas explicables, sus fuentes y la escala de 10 niveles.
- [docs/ux-reporte.md](docs/ux-reporte.md): decisiones de diseño del informe HTML.
- [docs/csv-ofertas.md](docs/csv-ofertas.md): formato de la cotización.
- [docs/backlog.md](docs/backlog.md): próximas mejoras, entre ellas el cruce de cotizaciones con SoloTodo.
