# Informe HTML — decisiones de experiencia

Dueño: Agy (`internal/report`). Implementación: `html.go` (vista y formato),
`reporte.gohtml` (plantilla embebida con `embed`), `html_test.go` (pruebas y muestra).

## Principios

- **Un solo archivo, sin red.** CSS y JS inline, fuentes del sistema, iconos como
  caracteres Unicode o SVG inline. Ningún `src`/`href` externo salvo el enlace a la
  URL de cada oferta. Se abre con `file://`.
- **Se lee sin JS.** Todo el contenido se renderiza en Go con `html/template`
  (escapado automático: un `<script>` en el modelo de una oferta se muestra como texto).
  El único JS es el interruptor «Ocultar apodos» y abrir los `<details>` al imprimir.
- **Nunca sólo color.** Cada estado lleva icono + texto: compatibilidad
  (✓ Compatible, ◐ Condicional, ✕ Incompatible, ? Falta información — esta última con
  borde discontinuo), procedencia (● detectado, ≈ inferido con borde discontinuo,
  ✎ usuario, ? desconocido con borde punteado), aptitud (✓ Cumple / ◐ Cumple con límites /
  ✕ No cumple / ? Sin datos, más estados de IA local como ✓ Cabe en VRAM y
  ◐ Descarga parcial a RAM) y presupuesto (✓ cabe / ✕ no cabe).
- **Español de Chile legible (sin identificadores crudos).** Ningún identificador
  interno (`cumple-con-limites`, `info-insuficiente`, `descarga-parcial-a-ram`,
  `ia-chat`, `ram`/`gpu`/`vram`/`psu` como recurso, `ram.form_factor`,
  `memory.form_factor`, `Measured=false`) se muestra crudo al usuario: `html.go`
  los traduce a etiquetas humanas claras (p. ej. «Memoria RAM», «Formato de memoria RAM»,
  «Chat (LLM)», «Computador de escritorio»).
- **Contraste AA** en todas las combinaciones de texto/fondo (tinta #14232e sobre
  #eef2f3; chips con texto oscuro sobre fondo claro del mismo tono; paneles oscuros
  por decisión con contraste ≥ 7:1).

## Identidad visual: carta náutica

- Paleta: papel de carta #eef2f3, azul de sondeo #123a52, fondo hondo #0c2a3d,
  latón #a87a1f (filetes y «recomendado»), y colores de boya para los estados:
  estribor #1d6a44 (compatible/cumple), babor #a3261d (incompatible), ámbar #6a4600
  (condicional), niebla #33475a (falta información / estimado).
- Tipografía sin descargas: títulos en serif del sistema (Iowan, Charter, Sitka,
  Cambria o Georgia, según el equipo) y texto en `system-ui`, con cifras tabulares.
- Un solo elemento protagonista: el panel de la recomendación con curvas de nivel
  batimétricas en SVG inline (`data:`, sin red) y acento cromático propio según la
  decisión: azul hondo (#0c2a3d) con filete latón para «mejorar»/«cambiar», verde
  estribor hondo (#0e3428) para «guarda la plata»/«mantener», y pizarra oscura
  (#232732) con filete ámbar (#e0a82e) para «esperar y verificar». Así «guarda la
  plata» y «esperar y verificar» son tan claros y legibles a primera vista como «mejorar».
- Sin etiquetas en MAYÚSCULAS ni separadores «·»: los títulos de la primera pantalla
  son frases («Para qué lo quieres», «Cuánto costaría»…).
- Jerarquía por radio: 14 px el panel principal, 6 px los bloques y 4 px las tarjetas y tablas.

## Ilustraciones

Dibujos SVG originales (`internal/report/icons.go`), de trazo y monocromos: heredan
`currentColor`, así respetan el contraste y se imprimen bien. Sin imágenes externas ni
licencias de terceros.

- Un dibujo por nivel, alusivo al apodo: 1 tabla a la deriva, 2 balsa de troncos,
  3 bote a remo, 4 lancha, 5 velero, 6 yate, 7 crucero, 8 portaaviones,
  9 transbordador espacial, 10 cohete hacia un planeta con anillo («PC NASA»).
  Aparecen en las barras de la escala, junto al resultado y en la rúbrica. Llevan la
  clase `apodo`: «Ocultar apodos» también los oculta.
- Un dibujo por decisión: ancla (mantener), llave (mejorar), flechas de intercambio
  (cambiar), catalejo (esperar y verificar), cofre (guarda la plata). En el panel de
  la recomendación (latón) y en la tarjeta de cada escenario.
- Se insertan como `template.HTML` porque son constantes del programa, nunca datos
  del usuario. La prueba `TestIlustraciones` verifica que existan los 15 dibujos
  y que no referencien nada externo.

## Maqueta 3D de la escala

La escala de 10 niveles es una maqueta de sondeo hecha sólo con CSS: barras más
altas y más hondas a mayor nivel, inclinadas con `perspective` + `rotateX`, cara
superior (`::before`) y lateral (`.cara`) como prismas. Al cargar, las barras suben
una vez de forma escalonada; con `prefers-reduced-motion` no hay animación. En
móvil se simplifica (sin cara lateral) y al imprimir queda plana.
- **Teclado:** enlace «Saltar al contenido», foco visible naranja, índice de secciones,
  tablas anchas en regiones desplazables con `tabindex="0"`, `<caption>` y `scope`.

## Primera pantalla

Orden fijo, en una grilla de 2 columnas (1 en móvil):

1. **Uso elegido** — perfiles en el orden pedido, el prioritario con «★ prioritario»;
   presupuesto, condición y región.
2. **Recomendación** — la decisión como frase grande en imperativo
   (Mantén tu PC / Mejora una pieza / Cambia de equipo / Espera y verifica /
   Guarda la plata) con aviso corto de orientación («No necesitas comprar ahora»,
   «Alto: confirma antes de gastar», etc.), titular (sin repetir el prefijo de la
   decisión), razón, confianza, «Cambiaría si» y la primera opción con su chip de
   compatibilidad.
3. **Costo estimado** — en CLP con punto de miles (`$150.000`). Si
   `CostComplete=false`, aviso «Costo incompleto: …» con lo que falta (despacho
   desconocido u otros costos del escenario activo, sin duplicar el despacho). Si el
   escenario activo suma más de una pieza (p. ej. GPU + fuente de poder), muestra el
   desglose de ítems. Indica si el precio es por transferencia o por otros medios y
   muestra el otro precio. Para «guarda la plata» ($0) o «esperar y verificar» sin
   compra cotizada explica el estado del presupuesto sin frases engañosas.
4. **Qué falta verificar antes de comprar** — `Pending` como lista numerada de
   preguntas, con «Por qué» y «Evita equivocarse en».

Encima, franja compacta de avisos: datos de demostración a todo el ancho (`role="alert"`),
y rendimiento estimado / inventario de prueba en fila compacta para mantener las cuatro
tarjetas visibles en la primera pantalla de escritorio.

## Secciones

Escenarios (tres tarjetas; el recomendado con borde grueso — incluyendo «Mantén tu PC»
cuando la decisión es «guarda la plata»; escenarios sin ofertas muestran «Sin cotización
disponible» en lugar de `$0` / «no cabe»; ítems con costo parcial muestran su monto
junto a la marca «parcial») → «Tengo $X, ¿qué cambio primero?» (tabla ordenada por
`Rank`, sin duplicar el modelo entre «Pieza» y «Oferta», precio transferencia y otros
medios en líneas separadas, despacho, total, ✓ cabe / ✕ no cabe, chip de compatibilidad,
aptitud antes → después en el uso prioritario) → compatibilidad detallada (checks con
nombre humano de la regla, razón en tinta oscura, condición, pregunta y tabla de
evidencia con etiquetas humanas, procedencia y fuente; piezas arrastradas) → perfiles
→ IA local → escala de 10 niveles → sistemas operativos → inventario → antes y
después → fuentes → pie (versión de app, esquema, rúbrica, fecha).

Ofertas: marcas «Demostración», «Consulta antigua», «Sin stock» / «Stock sin confirmar».

## Escala de 10 niveles

- Temática náutica sutil: degradado de arena (1) a azul profundo (10), como
  profundidad; ancla SVG inline en la cabecera. Sin imágenes.
- Tres resultados separados: nivel general, aptitud por uso, calidad de configuración
  (con «No evaluado (sin evidencia)» para `NotRated`).
- `Unclassified`: la escala se muestra apagada y aparte un recuadro «Sin clasificar —
  fuera de la escala» con los datos faltantes.
- **Ocultar apodos:** los apodos llevan la clase `apodo`; `body.sin-apodos` los oculta
  y deja sólo la descripción técnica. `Options.HideNicknames` (CLI `--sin-apodos`)
  pone esa clase desde el servidor, así funciona sin JS. El interruptor sólo aparece
  con JS y guarda la preferencia en `localStorage` (`qlf-ocultar-apodos`); una
  preferencia guardada prevalece sobre el valor por defecto de la CLI.
- Rúbrica completa en `<details>` (se abre sola al imprimir).

## Inventario

Tarjetas por componente estilo CPU-Z: Dato | Valor | Procedencia (+ fuente concreta).
Valores desconocidos se escriben «desconocido», nunca se rellenan. VRAM dedicada y
«Memoria compartida (RAM del sistema, no es VRAM)» en filas distintas, nunca sumadas.
Números con coma decimal (`3,9 GB`). Si `Redacted`, se avisa que se omitieron serie,
nombre de equipo y usuario; si no, se muestran sólo si se conocen. Proveedores con
✓ correcto / ✕ falló y su error; métricas de escaneo con RAM pico del proceso principal
y de auxiliares en filas separadas.

## Impresión

Fondo blanco, sin índice ni interruptor, tarjetas y filas sin cortarse, `<details>`
abiertos.

## Muestra

`go test ./internal/report/ -run Muestra` escribe `out/muestra-reporte.html` con un
informe de ejemplo (demo, 4 estados de compatibilidad, oferta con `<script>` en el
modelo, VRAM dedicada vs compartida, diff, métricas, proveedor fallido).
